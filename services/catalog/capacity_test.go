package catalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type capacityFixture struct {
	memoryCatalog
	rows          map[string]capacityReservation
	beforeReserve func()
}

func (s *capacityFixture) capacity(_ context.Context, id string) (capacityReservation, error) {
	row, ok := s.rows[id]
	if !ok {
		return row, errCapacityNotFound
	}
	return row, nil
}

func (s *capacityFixture) reserveCapacity(_ context.Context, row capacityReservation, _ string, refresh func() (capacityUsage, error)) (capacityReservation, bool, error) {
	if s.beforeReserve != nil {
		s.beforeReserve()
	}
	if _, err := refresh(); err != nil {
		return row, false, err
	}
	row.State, row.ReservedAt = "held", time.Now().Add(-time.Second).UnixMicro()
	s.rows[row.OperationID] = row
	return row, true, nil
}

func (s *capacityFixture) finishCapacity(_ context.Context, row capacityReservation, input capacityFinishRequest, reconcile func(capacityReservation) (capacityUsage, error)) (capacityReservation, error) {
	if err := row.checkFinish(input); err != nil {
		return row, err
	}
	if row.State == "finished" || row.State == "finishing" && input.Phase == "confirm" {
		return row, nil
	}
	if input.Phase == "confirm" {
		row.State, row.Outcome = "finishing", input.Outcome
		row.FinishConfirmationID, row.FinishConfirmedAt = "confirmation-a", row.ReservedAt+2
	} else {
		usage, err := reconcile(row)
		if err != nil {
			return row, err
		}
		if usage.measuredAt <= row.FinishConfirmedAt {
			return row, errCapacityFinish
		}
		row.State = "finished"
	}
	s.rows[row.OperationID] = row
	return row, nil
}

func TestTaskCapacityRoutesVerifyOwnerBindingAndSettlement(t *testing.T) {
	project, repo := "development", "repository"
	store := &capacityFixture{
		memoryCatalog: memoryCatalog{
			rows: []productRecord{{ID: "demo", ProjectID: &project, RepositoryID: &repo}},
			ids:  map[int64][]string{11: {"unverified"}, 22: {"other"}},
		},
		rows: make(map[string]capacityReservation),
	}
	var runnerReads atomic.Int32
	upstream := browserNative(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.RequestURI() {
		case currentSessionPath:
			cookie, _ := r.Cookie(authCookieName)
			if cookie.Value == firstSession {
				writeBrowserIdentity(w, 11)
			} else {
				writeBrowserIdentity(w, 22)
			}
		case "/api/runners?projectId=development":
			runnerReads.Add(1)
			if err := json.NewEncoder(w).Encode([]nativeRunner{readyWindowsRunner("unverified", 11), readyWindowsRunner("other", 22)}); err != nil {
				t.Error(err)
			}
		default:
			serveFixture(w, r)
		}
	})
	path := filepath.Join(t.TempDir(), "readiness.json")
	unconfigured := (&StoredCatalog{store: store, upstream: upstream}).WithReadinessFile(path)
	catalog, err := unconfigured.WithTaskCapacity("demo")
	if err != nil {
		t.Fatal(err)
	}
	handler := catalog.TaskReadHandler()

	const route = "/internal/catalog/v1/products/demo/capacity-reservations/operation-a"
	const reserve = `{"runnerId":"unverified","templateId":"approved-template"}`
	const confirm = `{"phase":"confirm","outcome":"stopped"}`
	const stop = `{"phase":"settle","outcome":"stopped","confirmationId":"confirmation-a"}`
	request := func(h http.Handler, method, path, session, body string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-User-Id", "11")
		if session != "" {
			req.AddCookie(&http.Cookie{Name: authCookieName, Value: session})
		}
		resp := httptest.NewRecorder()
		h.ServeHTTP(resp, req)
		if resp.Code != status || status != http.StatusNotFound && resp.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s %s returned %d %s, want %d", method, path, resp.Code, resp.Body, status)
		}
		return resp.Body.String()
	}
	expect := func(method, path, session, body string, status int, want string) {
		t.Helper()
		if response := request(handler, method, path, session, body, status); response != want {
			t.Fatalf("%s %s returned %s, want %s", method, path, response, want)
		}
	}
	save := func(record *readinessRecord) {
		t.Helper()
		bytes, err := json.Marshal(record)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, bytes, 0600); err != nil {
			t.Fatal(err)
		}
	}
	remove := func() {
		t.Helper()
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	for _, h := range []http.Handler{catalog.BrowserHandler(), unconfigured.TaskReadHandler()} {
		request(h, http.MethodPut, route, firstSession, reserve, 404)
		request(h, http.MethodGet, route, firstSession, "", 404)
		request(h, http.MethodPost, route+"/finish", firstSession, stop, 404)
	}
	expect(http.MethodPut, route, "", reserve, 401, `{"code":"authentication_required"}`)
	expect(http.MethodPut, strings.Replace(route, "/demo/", "/other/", 1), firstSession, reserve, 404, `{"code":"product_not_found"}`)
	expect(http.MethodPut, route, firstSession, `{"runnerId":"unverified","templateId":"approved-template","budgetBytes":1}`, 400, `{"code":"invalid_capacity_request"}`)
	expect(http.MethodPut, route, secondSession, reserve, 409, `{"code":"capacity_not_ready"}`)

	record := readyMachineRecord(time.Now())
	record.Binding.TemplateID = "approved-template"
	*record.Facts.ReservedBytes = 0
	save(record)
	expect(http.MethodPut, route, firstSession, strings.Replace(reserve, "approved-template", "other-template", 1), 409, `{"code":"capacity_not_ready"}`)
	store.beforeReserve = remove
	expect(http.MethodPut, route, firstSession, reserve, 409, `{"code":"capacity_not_ready"}`)
	store.beforeReserve = nil
	save(record)

	const held = `{"operationId":"operation-a","productId":"demo","runnerId":"unverified","bindingRevision":"fixture-revision","budgetBytes":100,"state":"held"}`
	expect(http.MethodPut, route, firstSession, reserve, 201, held)
	remove()
	nativeReads := runnerReads.Load()
	expect(http.MethodGet, route, firstSession, "", 200, held)
	expect(http.MethodPut, route, firstSession, reserve, 200, held)
	expect(http.MethodPut, route, firstSession, strings.Replace(reserve, "approved-template", "other-template", 1), 409, `{"code":"capacity_operation_conflict"}`)
	expect(http.MethodGet, route, secondSession, "", 404, `{"code":"capacity_reservation_not_found"}`)
	expect(http.MethodPost, route+"/finish", firstSession, `{"outcome":"stopped"}`, 400, `{"code":"invalid_capacity_request"}`)
	expect(http.MethodPost, route+"/finish", firstSession, stop, 409, `{"code":"capacity_finish_unverified"}`)
	if runnerReads.Load() != nativeReads {
		t.Fatal("recovery or finish depended on current machine visibility")
	}

	confirmed := request(handler, http.MethodPost, route+"/finish", firstSession, confirm, 202)
	if !strings.Contains(confirmed, `"state":"finishing","finishConfirmation":{"id":"confirmation-a","outcome":"stopped","confirmedAt":`) {
		t.Fatalf("confirmation did not block further dispatch: %s", confirmed)
	}
	expect(http.MethodGet, route, firstSession, "", 200, confirmed)
	expect(http.MethodPut, route, firstSession, reserve, 200, confirmed)
	expect(http.MethodPost, route+"/finish", firstSession, confirm, 202, confirmed)
	expect(http.MethodPost, route+"/finish", firstSession, strings.Replace(confirm, "stopped", "not_started", 1), 409, `{"code":"capacity_operation_conflict"}`)
	expect(http.MethodPost, route+"/finish", firstSession, stop, 409, `{"code":"capacity_finish_unverified"}`)
	expect(http.MethodPost, route+"/finish", firstSession, strings.Replace(stop, "confirmation-a", "old-confirmation", 1), 409, `{"code":"capacity_operation_conflict"}`)

	original := store.rows["operation-a"]
	record.Facts.SettledOperationID = original.OperationID
	record.Facts.SettlementConfirmationID = original.FinishConfirmationID
	for _, before := range []int64{original.ReservedAt - 1, original.ReservedAt + 1, original.FinishConfirmedAt} {
		record.Facts.MeasuredAt = time.UnixMicro(before)
		save(record)
		expect(http.MethodPost, route+"/finish", firstSession, stop, 409, `{"code":"capacity_finish_unverified"}`)
		expect(http.MethodGet, route, firstSession, "", 200, confirmed)
	}
	record.Facts.MeasuredAt = time.UnixMicro(original.FinishConfirmedAt + 1)
	for _, marker := range []string{"", "old-confirmation"} {
		record.Facts.SettlementConfirmationID = marker
		save(record)
		expect(http.MethodPost, route+"/finish", firstSession, stop, 409, `{"code":"capacity_finish_unverified"}`)
	}
	record.Facts.SettlementConfirmationID = original.FinishConfirmationID
	*record.Facts.UsedBytes += 50
	save(record)
	finished := request(handler, http.MethodPost, route+"/finish", firstSession, stop, 200)
	if !strings.Contains(finished, `"state":"finished","outcome":"stopped","finishConfirmation":{"id":"confirmation-a"`) {
		t.Fatalf("settlement did not finish original operation: %s", finished)
	}
	remove()
	expect(http.MethodPost, route+"/finish", firstSession, stop, 200, finished)
	expect(http.MethodGet, route, firstSession, "", 200, finished)
}
