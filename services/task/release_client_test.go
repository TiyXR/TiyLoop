package task

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func TestReleaseClientContract(t *testing.T) {
	op := ReleaseOperation{"product", "1.8.2", "operation", "task", "19", "repo"}
	base := ReleaseBaseline{"1.8.1.0", strings.Repeat("a", 40), "main"}
	path := "/internal/release/v1/products/product/lines/1.8.2/writes/operation"
	claim := `{"taskId":"task","actorId":"19","repositoryId":"repo","action":"develop","expectedStartCommit":"` + base.StartCommit + `"}`
	receipt := ReleaseReceipt{"operation", "task", "succeeded", true, "issue", "native-task", "run"}
	receiptJSON, err := json.Marshal(receipt)
	if err != nil {
		t.Fatal(err)
	}
	held := ReleaseWrite{op, base, "develop", "held", nil}
	finished := ReleaseWrite{op, base, "develop", "finished", &receipt}
	steps := []releaseStep{
		{"PUT", path, claim, 201, held},
		{"GET", path, "", 200, held},
		{"GET", path, "", 200, held},
		{"POST", path + "/finish", string(receiptJSON), 200, finished},
		{"PUT", path, claim, 200, finished},
		{"GET", path, "", 200, finished},
		{"GET", path, "", 200, finished},
		{"PUT", path, claim, 409, ReleaseProblem{Code: "line_busy", ActorID: "25", Action: "develop"}},
		{"GET", path, "", 404, ReleaseProblem{Code: "operation_not_found"}},
	}
	client := releaseFixture(t, steps)
	ctx := t.Context()
	check := func(want ReleaseWrite, call func() (ReleaseWrite, error)) {
		t.Helper()
		got, err := call()
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("got %+v (%v), want %+v", got, err, want)
		}
	}
	claimLine := func() (ReleaseWrite, error) { return client.Claim(ctx, op, base.StartCommit) }
	check(held, claimLine)
	check(held, func() (ReleaseWrite, error) { return client.Lookup(ctx, op, base) })
	check(finished, func() (ReleaseWrite, error) { return client.Finish(ctx, op, base, receipt) })
	check(finished, claimLine)
	check(finished, func() (ReleaseWrite, error) { return client.Lookup(ctx, op, base) })
	check(finished, func() (ReleaseWrite, error) { return client.Finish(ctx, op, base, receipt) })
	_, err = claimLine()
	var rejected *ReleaseProblem
	if !errors.As(err, &rejected) || rejected.Status != 409 || rejected.Code != "line_busy" || rejected.ActorID != "25" || rejected.Action != "develop" {
		t.Fatalf("want occupant conflict: %v", err)
	}
	_, err = client.Lookup(ctx, op, base)
	if !errors.As(err, &rejected) || rejected.Status != 404 || rejected.Code != "operation_not_found" {
		t.Fatalf("want original-operation lookup miss: %v", err)
	}
}

func TestReleaseClientUnconfirmed(t *testing.T) {
	op := ReleaseOperation{"p", "1.2.3", "op", "task", "19", "repo"}
	base := ReleaseBaseline{"1.2.3.0", strings.Repeat("a", 40), "main"}
	path := "/internal/release/v1/products/p/lines/1.2.3/writes/op"
	claim := `{"taskId":"task","actorId":"19","repositoryId":"repo","action":"develop"}`
	receipt := ReleaseReceipt{"op", "task", "failed", true, "issue", "native", "run"}
	receiptJSON, err := json.Marshal(receipt)
	if err != nil {
		t.Fatal(err)
	}
	held := ReleaseWrite{op, base, "develop", "held", nil}
	finished := ReleaseWrite{op, base, "develop", "finished", &receipt}
	wrongCommit := held
	wrongCommit.StartCommit = strings.Repeat("b", 40)
	wrongReceipt := receipt
	wrongReceipt.RunID = "other-run"
	wrongFinish := finished
	wrongFinish.Finish = &wrongReceipt
	steps := []releaseStep{
		{"GET", path, "", 404, ReleaseProblem{Code: "operation_not_found"}},
		{"PUT", path, claim, 0, nil}, // Connection lost after receiving the write.
		{"GET", path, "", 200, held},
		{"GET", path, "", 200, held},
		{"POST", path + "/finish", string(receiptJSON), 503, ReleaseProblem{Code: "release_unavailable"}},
		{"GET", path, "", 200, finished},
		{"PUT", path, claim, 307, nil},
		{"GET", path, "", 200, wrongCommit},
		{"GET", path, "", 200, wrongCommit},
		{"GET", path, "", 200, wrongFinish},
		{"GET", path, "", 200, held},
		{"POST", path + "/finish", string(receiptJSON), 200, wrongFinish},
		{"GET", path, "", 200, held},
		{"POST", path + "/finish", string(receiptJSON), 200, held},
	}
	firstDrift := len(steps)
	for _, mutate := range []func(*ReleaseWrite){
		func(row *ReleaseWrite) { row.ProductID = "other" },
		func(row *ReleaseWrite) { row.MaintenanceLine = "1.2.4" },
		func(row *ReleaseWrite) { row.OperationID = "old" },
		func(row *ReleaseWrite) { row.TaskID = "other-task" },
		func(row *ReleaseWrite) { row.ActorID = "20" },
		func(row *ReleaseWrite) { row.RepositoryID = "other-repo" },
		func(row *ReleaseWrite) { row.Action = "publish" },
		func(row *ReleaseWrite) { row.BaseBranch = "other-branch" },
		func(row *ReleaseWrite) { row.StartVersion = "1.2.2.0" },
		func(row *ReleaseWrite) { row.Status = "unknown" },
		func(row *ReleaseWrite) { row.Status = "finished" },
		func(row *ReleaseWrite) { row.Finish = &receipt },
	} {
		wrong := held
		mutate(&wrong)
		steps = append(steps, releaseStep{"GET", path, "", 200, wrong})
	}
	client := releaseFixture(t, steps)
	ctx := t.Context()
	expect := func(err, want error) {
		t.Helper()
		if !errors.Is(err, want) {
			t.Fatalf("got %v, want %v", err, want)
		}
	}
	badOp := op
	badOp.OperationID = "../another"
	_, err = client.Claim(ctx, badOp, "")
	expect(err, ErrReleaseInvalidInput)
	badOp = op
	badOp.MaintenanceLine = "01.2.3"
	_, err = client.Claim(ctx, badOp, "")
	expect(err, ErrReleaseInvalidInput)
	oldReceipt := receipt
	oldReceipt.OperationID = "old"
	_, err = client.Finish(ctx, op, base, oldReceipt)
	expect(err, ErrReleaseInvalidInput)
	incomplete := receipt
	incomplete.WritesStopped = false
	_, err = client.Finish(ctx, op, base, incomplete)
	expect(err, ErrReleaseInvalidInput)
	_, err = client.Finish(ctx, op, ReleaseBaseline{StartCommit: base.StartCommit}, receipt)
	expect(err, ErrReleaseInvalidInput)

	_, err = client.Lookup(ctx, op, base)
	var missing *ReleaseProblem
	if !errors.As(err, &missing) || missing.Code != "operation_not_found" {
		t.Fatalf("expected the original operation to be absent before claiming: %v", err)
	}
	_, err = client.Claim(ctx, op, "")
	expect(err, ErrReleaseUnconfirmed)
	if got, err := client.Lookup(ctx, op, ReleaseBaseline{StartCommit: base.StartCommit}); err != nil || got.Status != "held" {
		t.Fatalf("could not read back the same claim: %v", err)
	}
	_, err = client.Finish(ctx, op, base, receipt)
	expect(err, ErrReleaseUnconfirmed)
	if got, err := client.Lookup(ctx, op, base); err != nil || !reflect.DeepEqual(got.Finish, &receipt) {
		t.Fatalf("could not read back the same finish: %v", err)
	}
	_, err = client.Claim(ctx, op, "")
	expect(err, ErrReleaseUnconfirmed)
	_, err = client.Lookup(ctx, op, base)
	expect(err, ErrReleaseUnconfirmed)
	_, err = client.Finish(ctx, op, base, receipt)
	expect(err, ErrReleaseUnconfirmed)
	_, err = client.Finish(ctx, op, base, receipt)
	expect(err, ErrReleaseUnconfirmed)
	_, err = client.Finish(ctx, op, base, receipt)
	expect(err, ErrReleaseUnconfirmed)
	_, err = client.Finish(ctx, op, base, receipt)
	expect(err, ErrReleaseUnconfirmed)
	for range steps[firstDrift:] {
		_, err = client.Lookup(ctx, op, base)
		expect(err, ErrReleaseUnconfirmed)
	}
}

type releaseStep struct {
	method, path, request string
	status                int
	response              any
}

func releaseFixture(t *testing.T, steps []releaseStep) *ReleaseClient {
	t.Helper()
	var calls atomic.Int32
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := int(calls.Add(1)) - 1
		if i >= len(steps) {
			t.Errorf("unexpected Release request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		step := steps[i]
		if r.Method != step.method || r.URL.Path != step.path || r.URL.RawQuery != "" ||
			r.TLS == nil || len(r.TLS.VerifiedChains) == 0 {
			t.Errorf("unexpected Release request %s %s", r.Method, r.URL.Path)
		}
		for _, name := range []string{"Cookie", "Authorization", "X-TiyLoop-Expected-Actor", "Idempotency-Key"} {
			if len(r.Header.Values(name)) != 0 {
				t.Errorf("unexpected %s at Release", name)
			}
		}
		body, err := io.ReadAll(r.Body)
		if err != nil || string(body) != step.request {
			t.Errorf("unexpected body on %s %s: %s (%v)", r.Method, r.URL.Path, body, err)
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
		if step.status == http.StatusTemporaryRedirect {
			w.Header().Set("Location", "/wrong-target")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(step.status)
		_ = json.NewEncoder(w).Encode(step.response)
	}))
	cert, roots := fixtureClientCertificate(t)
	s.TLS = &tls.Config{ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: roots}
	s.Config.ErrorLog = log.New(io.Discard, "", 0)
	s.StartTLS()
	t.Cleanup(s.Close)
	t.Cleanup(func() {
		if int(calls.Load()) != len(steps) {
			t.Errorf("Release got %d requests, want %d", calls.Load(), len(steps))
		}
	})
	transport := s.Client().Transport.(*http.Transport).Clone()
	if _, err := NewReleaseClient(s.URL, transport); err == nil {
		t.Fatal("accepted absent Task certificate")
	}
	transport.TLSClientConfig.Certificates = []tls.Certificate{cert}
	if _, err := NewReleaseClient(strings.Replace(s.URL, "https:", "http:", 1), transport); err == nil {
		t.Fatal("accepted plaintext Release origin")
	}
	c, err := NewReleaseClient(s.URL, transport)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.client.http.CloseIdleConnections)
	return c
}
