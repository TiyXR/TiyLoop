package task

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var capOp = CapacityOperation{"product", "original-op", "11", "runner", "template"}
var capBinding = CapacityBinding{"revision-1", 123}

const capPath = "/internal/catalog/v1/products/product/capacity-reservations/original-op"
const capRequest = `{"runnerId":"runner","templateId":"template"}`
const capConfirm = `{"phase":"confirm","outcome":"stopped"}`
const capSettle = `{"phase":"settle","outcome":"stopped","confirmationId":"confirm-1"}`

func capacityRow() CapacityReservation {
	return CapacityReservation{ProductID: "product", OperationID: "original-op", RunnerID: "runner", CapacityBinding: capBinding, State: "held"}
}

func capacityConfirmation(outcome string) CapacityFinishConfirmation {
	return CapacityFinishConfirmation{"confirm-1", outcome, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
}

func TestCapacityClientOriginalOperation(t *testing.T) {
	held := capacityRow()
	confirmed := capacityConfirmation("stopped")
	finishing := held
	finishing.State, finishing.FinishConfirmation = "finishing", &confirmed
	ended := finishing
	ended.State, ended.Outcome = "finished", "stopped"
	drift := held
	drift.BindingRevision = "new-revision"
	otherConfirmation := confirmed
	otherConfirmation.ID = "confirm-other"
	otherFinishing := finishing
	otherFinishing.FinishConfirmation = &otherConfirmation
	client, who := capacityFixture(t, []releaseStep{
		{"PUT", capPath, capRequest, 201, held},
		{"GET", capPath, "", 200, held},
		{"PUT", capPath, capRequest, 409, CapacityProblem{Code: "capacity_volume_busy"}},
		{"PUT", capPath, capRequest, 0, nil},
		{"GET", capPath, "", 200, held},
		{"GET", capPath, "", 200, drift}, // No finish POST when the binding differs.
		{"GET", capPath, "", 200, held},
		{"POST", capPath + "/finish", capConfirm, 0, nil},
		{"GET", capPath, "", 200, finishing},      // Confirm response lost, recover with readback.
		{"GET", capPath, "", 200, finishing},      // Historical matching confirmation.
		{"GET", capPath, "", 200, otherFinishing}, // No settle POST against a different confirmation.
		{"GET", capPath, "", 200, finishing},
		{"POST", capPath + "/finish", capSettle, 409, CapacityProblem{Code: "capacity_finish_unverified"}},
		{"GET", capPath, "", 200, finishing},
		{"POST", capPath + "/finish", capSettle, 503, CapacityProblem{Code: "catalog_unavailable"}},
		{"GET", capPath, "", 200, ended},
		{"GET", capPath, "", 200, ended}, // Identical finish returns history via GET.
		{"GET", capPath, "", 200, ended}, // Different outcome sends no POST.
	})
	ctx := t.Context()
	check := func(got CapacityReservation, err error, want CapacityReservation) {
		t.Helper()
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("capacity got %+v (%v), want %+v", got, err, want)
		}
	}
	expect := func(err, want error) {
		t.Helper()
		if !errors.Is(err, want) {
			t.Fatalf("got %v, want %v", err, want)
		}
	}
	wrong := who
	wrong.Actor = "22"
	_, err := client.Reserve(ctx, wrong, capOp)
	expect(err, ErrCapacityInvalidInput)
	_, err = client.ConfirmFinish(ctx, who, capOp, capBinding, CapacityReceipt{"old-op", "stopped", true})
	expect(err, ErrCapacityInvalidInput)
	_, err = client.ConfirmFinish(ctx, who, capOp, capBinding, CapacityReceipt{"original-op", "stopped", false})
	expect(err, ErrCapacityInvalidInput)
	reserve := func() (CapacityReservation, error) { return client.Reserve(ctx, who, capOp) }
	lookup := func() (CapacityReservation, error) { return client.Lookup(ctx, who, capOp, capBinding) }
	confirm := func() (CapacityReservation, error) {
		return client.ConfirmFinish(ctx, who, capOp, capBinding, CapacityReceipt{"original-op", "stopped", true})
	}
	got, err := reserve()
	check(got, err, held)
	got, err = lookup()
	check(got, err, held)
	_, err = reserve()
	var conflict *CapacityProblem
	if !errors.As(err, &conflict) || conflict.Status != 409 || conflict.Code != "capacity_volume_busy" {
		t.Fatalf("capacity busy: %v", err)
	}
	_, err = reserve()
	expect(err, ErrCapacityUnconfirmed)
	got, err = client.Lookup(ctx, who, capOp, CapacityBinding{})
	check(got, err, held)
	_, err = confirm()
	expect(err, ErrCapacityUnconfirmed)
	_, err = confirm()
	expect(err, ErrCapacityUnconfirmed)
	got, err = lookup()
	check(got, err, finishing)
	got, err = confirm()
	check(got, err, finishing)
	recovered := *got.FinishConfirmation
	for _, invalid := range []CapacityMeasurement{
		{"original-op", "confirm-1", "revision-1", confirmed.ConfirmedAt.Add(-time.Second)},
		{"original-op", "confirm-1", "revision-1", confirmed.ConfirmedAt},
		{"original-op", "", "revision-1", confirmed.ConfirmedAt.Add(time.Second)},
		{"old-op", "confirm-1", "revision-1", confirmed.ConfirmedAt.Add(time.Second)},
		{"original-op", "confirm-1", "other-revision", confirmed.ConfirmedAt.Add(time.Second)},
	} {
		_, err = client.Settle(ctx, who, capOp, capBinding, recovered, invalid)
		expect(err, ErrCapacityInvalidInput)
	}
	measurement := CapacityMeasurement{"original-op", "confirm-1", "revision-1", confirmed.ConfirmedAt.Add(time.Second)}
	settle := func() (CapacityReservation, error) {
		return client.Settle(ctx, who, capOp, capBinding, recovered, measurement)
	}
	_, err = settle()
	expect(err, ErrCapacityUnconfirmed)
	_, err = settle()
	if !errors.As(err, &conflict) || conflict.Code != "capacity_finish_unverified" {
		t.Fatalf("settlement missing: %v", err)
	}
	_, err = settle()
	expect(err, ErrCapacityUnconfirmed)
	got, err = lookup()
	check(got, err, ended)
	got, err = settle()
	check(got, err, ended)
	_, err = client.ConfirmFinish(ctx, who, capOp, capBinding, CapacityReceipt{"original-op", "not_started", true})
	expect(err, ErrCapacityUnconfirmed)
}

func TestCapacityClientCommittedConfirmation(t *testing.T) {
	held := capacityRow()
	confirmed := capacityConfirmation("stopped")
	finishing := held
	finishing.State, finishing.FinishConfirmation = "finishing", &confirmed
	finished := finishing
	finished.State, finished.Outcome = "finished", "stopped"
	client, who := capacityFixture(t, []releaseStep{
		{"GET", capPath, "", 200, held},
		{"POST", capPath + "/finish", capConfirm, 202, finishing},
		{"GET", capPath, "", 200, finishing},
		{"POST", capPath + "/finish", capSettle, 200, finished},
	})
	got, err := client.ConfirmFinish(t.Context(), who, capOp, capBinding, CapacityReceipt{"original-op", "stopped", true})
	if err != nil || !reflect.DeepEqual(got, finishing) {
		t.Fatalf("expected committed confirmation, got %+v (%v)", got, err)
	}
	measurement := CapacityMeasurement{"original-op", confirmed.ID, capBinding.BindingRevision, confirmed.ConfirmedAt.Add(time.Second)}
	got, err = client.Settle(t.Context(), who, capOp, capBinding, *got.FinishConfirmation, measurement)
	if err != nil || !reflect.DeepEqual(got, finished) {
		t.Fatalf("expected verified settlement, got %+v (%v)", got, err)
	}
}

func TestVerifyWritePrerequisites(t *testing.T) {
	op := ReleaseOperation{"product", "1.2.3", "original-op", "task", "11", "repo"}
	selection := Selection{"product", "project", "repo", "runner", "1.2.3"}
	baseline := ReleaseBaseline{"1.2.2.0", strings.Repeat("a", 40), "main"}
	pre := WritePrerequisites{selection, op, baseline, capOp, capBinding}
	plan := CurrentCapacityPlan{capOp.RunnerID, capOp.TemplateID, capBinding}
	line := ReleaseWrite{op, baseline, "develop", "held", nil}
	closedLine := line
	closedLine.Status = "finished"
	closedLine.Finish = &ReleaseReceipt{OperationID: "original-op", TaskID: "task", Outcome: "not_dispatched", WritesStopped: true}
	space := capacityRow()
	confirmation := capacityConfirmation("not_started")
	finishingSpace := space
	finishingSpace.State, finishingSpace.FinishConfirmation = "finishing", &confirmation
	closedSpace := finishingSpace
	closedSpace.State, closedSpace.Outcome = "finished", "not_started"
	heldWithConfirmation := space
	heldWithConfirmation.FinishConfirmation = &confirmation
	legacyFinished := closedSpace
	legacyFinished.FinishConfirmation = nil
	wrongRunner := space
	wrongRunner.RunnerID = "other-runner"
	changedBudget := space
	changedBudget.BudgetBytes++
	wrongOp := space
	wrongOp.OperationID = "old-op"
	const liveCapacity = `,"capacity":{"templateId":"template","bindingRevision":"revision-1","budgetBytes":123}`
	live := `{"source":"live","productId":"product","developmentProject":{"id":"project"},"repository":{"id":"repo"},"canDevelop":true,"defaultMachineId":"another","machines":[{"id":"runner","state":"selectable"` + liveCapacity + `}]}`
	catalogPath := "/api/catalog/v1/products/product/development-context"
	releasePath := "/internal/release/v1/products/product/lines/1.2.3/writes/original-op"
	tests := []struct {
		name        string
		change      func(*WritePrerequisites)
		changePlan  func(*CurrentCapacityPlan)
		line        any
		space       any
		spaceStatus int
		live        string
		want        error
	}{
		{name: "both held on original selection", line: line, space: space, live: live},
		{name: "missing binding", change: func(p *WritePrerequisites) { p.CapacityBinding = CapacityBinding{} }, want: ErrWriteContextUnconfirmed},
		{name: "current binding revision changed", changePlan: func(p *CurrentCapacityPlan) { p.BindingRevision = "new-revision" }, want: ErrWriteContextUnconfirmed},
		{name: "current template changed", changePlan: func(p *CurrentCapacityPlan) { p.TemplateID = "new-template" }, want: ErrWriteContextUnconfirmed},
		{name: "different operation IDs", change: func(p *WritePrerequisites) { p.CapacityOperation.OperationID = "old" }, want: ErrWriteContextUnconfirmed},
		{name: "wrong selected maintenance line", change: func(p *WritePrerequisites) { p.Selection.MaintenanceLine = "1.2.4" }, want: ErrWriteContextUnconfirmed},
		{name: "already finished on Release", line: closedLine, want: ErrWriteReleaseNotHeld},
		{name: "already finished on Catalog", line: line, space: closedSpace, want: ErrWriteCapacityNotHeld},
		{name: "confirmed stopped and still occupies capacity", line: line, space: finishingSpace, want: ErrWriteCapacityNotHeld},
		{name: "held with contradictory confirmation", line: line, space: heldWithConfirmation, want: ErrCapacityUnconfirmed},
		{name: "finished without confirmation", line: line, space: legacyFinished, want: ErrCapacityUnconfirmed},
		{name: "different reserved runner", line: line, space: wrongRunner, want: ErrCapacityUnconfirmed},
		{name: "different reserved budget", line: line, space: changedBudget, want: ErrCapacityUnconfirmed},
		{name: "different original ID", line: line, space: wrongOp, want: ErrCapacityUnconfirmed},
		{name: "unknown reservation", line: line, space: CapacityProblem{Code: "catalog_unavailable"}, spaceStatus: 503, want: ErrCapacityUnconfirmed},
		{name: "missing reservation", line: line, space: CapacityProblem{Code: "capacity_reservation_not_found"}, spaceStatus: 404, want: &CapacityProblem{Status: 404, Code: "capacity_reservation_not_found"}},
		{name: "current runner blocked", line: line, space: space, live: strings.Replace(live, "selectable", "blocked", 1), want: ErrWriteContextUnconfirmed},
		{name: "selectable runner moved since plan", line: line, space: space, live: strings.Replace(live, "revision-1", "revision-2", 1), want: ErrWriteContextUnconfirmed},
		{name: "selectable runner template changed since plan", line: line, space: space, live: strings.Replace(live, `"templateId":"template"`, `"templateId":"other"`, 1), want: ErrWriteContextUnconfirmed},
		{name: "selectable runner budget changed since plan", line: line, space: space, live: strings.Replace(live, `"budgetBytes":123`, `"budgetBytes":124`, 1), want: ErrWriteContextUnconfirmed},
		{name: "selectable runner omits live capacity", line: line, space: space, live: strings.Replace(live, liveCapacity, "", 1), want: ErrWriteContextUnconfirmed},
		{name: "selectable runner omits budget", line: line, space: space, live: strings.Replace(live, `,"budgetBytes":123`, "", 1), want: ErrWriteContextUnconfirmed},
		{name: "product rebound", line: line, space: space, live: strings.Replace(live, `"id":"project"`, `"id":"other-project"`, 1), want: ErrWriteContextUnconfirmed},
		{name: "repository changed", line: line, space: space, live: strings.Replace(live, `"id":"repo"`, `"id":"other-repo"`, 1), want: ErrWriteContextUnconfirmed},
		{name: "current developer right withdrawn", line: line, space: space, live: strings.Replace(live, `"canDevelop":true`, `"canDevelop":false`, 1), want: ErrWriteContextUnconfirmed},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			saved := pre
			currentPlan := plan
			if test.change != nil {
				test.change(&saved)
			}
			if test.changePlan != nil {
				test.changePlan(&currentPlan)
			}
			var lineSteps, catalogSteps []releaseStep
			if test.line != nil {
				lineSteps = append(lineSteps, releaseStep{"GET", releasePath, "", 200, test.line})
			}
			if test.space != nil {
				status := test.spaceStatus
				if status == 0 {
					status = 200
				}
				catalogSteps = append(catalogSteps, releaseStep{"GET", capPath, "", status, test.space})
			}
			if test.live != "" {
				catalogSteps = append(catalogSteps, releaseStep{"GET", catalogPath, "", 200, json.RawMessage(test.live)})
			}
			release := releaseFixture(t, lineSteps)
			capacity, who := capacityFixture(t, catalogSteps)
			err := VerifyWritePrerequisites(t.Context(), who, release, capacity, saved, currentPlan)
			if want, ok := test.want.(*CapacityProblem); ok {
				var got *CapacityProblem
				if !errors.As(err, &got) || *got != *want {
					t.Fatalf("got %v, want %v", err, want)
				}
			} else if !errors.Is(err, test.want) {
				t.Fatalf("got %v, want %v", err, test.want)
			}
		})
	}
}

func capacityFixture(t *testing.T, steps []releaseStep) (*CapacityClient, Identity) {
	t.Helper()
	var calls atomic.Int32
	catalog := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := int(calls.Add(1)) - 1
		if i >= len(steps) {
			t.Errorf("unexpected Catalog call %s %s", r.Method, r.URL.Path)
			w.WriteHeader(400)
			return
		}
		step := steps[i]
		if r.Method != step.method || r.URL.Path != step.path || r.URL.RawQuery != "" || r.TLS == nil || len(r.TLS.VerifiedChains) == 0 {
			t.Errorf("unexpected Catalog call %s %s", r.Method, r.URL.Path)
		}
		cookies := r.Cookies()
		if len(cookies) != 1 || cookies[0].Name != nativeSessionCookie || cookies[0].Value != "verified-user" ||
			r.Header.Get("Authorization") != "" || r.Header.Get(expectedActorHeader) != "" || r.Header.Get("Idempotency-Key") != "" {
			t.Error("Catalog did not receive only the original native session")
		}
		body, err := io.ReadAll(r.Body)
		if err != nil || string(body) != step.request {
			t.Errorf("body %q (%v), want %q", body, err, step.request)
		}
		if step.status == 0 {
			conn, _, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Error(err)
				return
			}
			_ = conn.Close()
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(step.status)
		_ = json.NewEncoder(w).Encode(step.response)
	}))
	cert, roots := fixtureClientCertificate(t)
	catalog.TLS = &tls.Config{ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: roots}
	catalog.Config.ErrorLog = log.New(io.Discard, "", 0)
	catalog.StartTLS()
	t.Cleanup(catalog.Close)
	t.Cleanup(func() {
		if int(calls.Load()) != len(steps) {
			t.Errorf("Catalog calls = %d, want %d", calls.Load(), len(steps))
		}
	})
	transport := catalog.Client().Transport.(*http.Transport).Clone()
	transport.TLSClientConfig.Certificates = []tls.Certificate{cert}
	client, err := NewCapacityClient(catalog.URL, transport)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(client.client.http.CloseIdleConnections)
	native := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(nativeSessionCookie)
		if r.Method != "GET" || r.URL.Path != "/api/auth/current" || err != nil || cookie.Value != "verified-user" {
			t.Errorf("unexpected native call %s %s", r.Method, r.URL.Path)
			w.WriteHeader(400)
			return
		}
		_, _ = io.WriteString(w, `{"authRequired":true,"user":{"id":11,"isGuest":false}}`)
	}))
	t.Cleanup(native.Close)
	origin, err := url.Parse(native.URL)
	if err != nil {
		t.Fatal(err)
	}
	verifier := browserSessionVerifier{catalog: client.client.base, native: origin, client: native.Client()}
	r := httptest.NewRequest("POST", "/api/task/v1/products/product/requirements", nil)
	r.AddCookie(&http.Cookie{Name: nativeSessionCookie, Value: "verified-user"})
	who, err := verifier.verify(r)
	if err != nil || who.Actor != "11" {
		t.Fatalf("could not verify fixture user: %v", err)
	}
	return client, who
}
