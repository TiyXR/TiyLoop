package task

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type testStore struct {
	mu   sync.Mutex
	rows map[string]record
}

func (s *testStore) find(_ context.Context, id string) (record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if row, ok := s.rows[id]; ok {
		return row, nil
	}
	return record{}, errMissing
}
func (s *testStore) create(_ context.Context, row record) (record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, previous := range s.rows {
		if previous.Actor == row.Actor && previous.ProductID == row.ProductID && previous.Key == row.Key {
			return previous, nil
		}
	}
	s.rows[row.ID] = row
	return row, nil
}
func (s *testStore) replace(_ context.Context, row record) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rows[row.ID].Revision != row.Revision {
		return false, nil
	}
	row.Revision++
	s.rows[row.ID] = row
	return true, nil
}

const sample = `{"description":"核对样例文件","acceptanceCriteria":["检查甲","检查乙"],"maintenanceLine":"0.1.0"}`
const submission = "/api/task/v1/products/product-a/requirements"
const startCommit = "abababababababababababababababababababab"

type fixture struct {
	api                             http.Handler
	settings                        Settings
	store                           *testStore
	now                             func() time.Time
	issue                           nativeIssue
	lost, runStatus                 string
	source                          string
	revision                        int
	runCount                        int
	artifactExit                    int
	staleArtifact                   bool
	approved                        bool
	clock                           atomic.Int64
	mu                              sync.Mutex
	creates, dispatches, preflights atomic.Int32
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{runStatus: "running", source: "live", runCount: 1, approved: true, revision: 1,
		store: &testStore{rows: map[string]record{}},
	}
	f.now = func() time.Time { return time.Unix(f.clock.Load(), 0).UTC() }
	catalog := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/catalog/v1/products/product-a/development-context" {
			t.Errorf("unexpected catalog request: %s %s", r.Method, r.URL.Path)
		}
		actor := r.Header.Get("Authorization")
		if actor != "authorized-alice" && actor != "authorized-bob" {
			w.WriteHeader(404)
			return
		}
		fmt.Fprintf(w, `{"source":%q,"productId":"product-a","developmentProject":{"id":"native-project"},"repository":{"id":"native-repo"},"canDevelop":%t,"defaultMachineId":"dev","machines":[{"id":"dev","state":"selectable"},{"id":"offline","state":"blocked","reason":"offline"}]}`, f.source, actor == "authorized-alice")
	}))
	loop := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.Header.Get("Authorization") != "native-alice" {
			t.Error("incorrect native delegation")
			w.WriteHeader(401)
			return
		}
		switch {
		case r.Method == "POST" && r.URL.Path == "/api/issues":
			f.creates.Add(1)
			if err := json.NewDecoder(r.Body).Decode(&f.issue); err != nil {
				t.Error(err)
				return
			}
			if f.issue.ProjectID != "native-project" || f.issue.RepositoryID != "native-repo" ||
				f.issue.ExecutionRunnerID != "dev" || f.issue.AutoDispatch || f.issue.Source != "" ||
				!strings.Contains(f.issue.Description, "1. 检查甲\n2. 检查乙") {
				t.Errorf("incorrect Issue mapping: %+v", f.issue)
			}
			f.issue.Source = "local"
			if f.lost == "issue" {
				w.WriteHeader(502)
				return
			}
			json.NewEncoder(w).Encode(f.issue)
		case r.Method == "POST" && r.URL.Path == issuePath(f.issue.ID)+"/dispatch-preflight":
			f.preflights.Add(1)
			fmt.Fprint(w, `{"workflowId":"fixture"}`)
		case r.Method == "POST" && r.URL.Path == issuePath(f.issue.ID)+"/dispatch":
			f.dispatches.Add(1)
			var body struct {
				Rerun      bool
				WorkflowID string
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Rerun || body.WorkflowID != "fixture" {
				t.Errorf("incorrect dispatch request: %+v %v", body, err)
			}
			if f.lost == "dispatch" {
				w.WriteHeader(502)
				return
			}
			w.WriteHeader(201)
			fmt.Fprintf(w, `{"id":"native-task","issueId":%q,"workflowId":"fixture","runId":"run-1"}`, f.issue.ID)
		case r.Method == "GET" && r.URL.Path == issuePath(f.issue.ID):
			json.NewEncoder(w).Encode(map[string]nativeIssue{"issue": f.issue})
		case r.Method == "GET" && r.URL.Path == issuePath(f.issue.ID)+"/runs":
			fmt.Fprint(w, "[")
			for i := 1; i <= f.runCount; i++ {
				if i > 1 {
					fmt.Fprint(w, ",")
				}
				f.writeRun(t, w, fmt.Sprintf("run-%d", i))
			}
			fmt.Fprint(w, "]")
		case r.Method == "GET" && r.URL.Path == "/api/runs/run-1":
			f.writeRun(t, w, "run-1")
		case r.Method == "GET" && r.URL.Path == "/api/runs/run-1/artifacts/check-1":
			fmt.Fprintf(w, `{"startCommit":%q,"summary":"样例结果已核对","exitCode":%d}`, startCommit, f.artifactExit)
		default:
			t.Errorf("unexpected native request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(catalog.Close)
	t.Cleanup(loop.Close)
	f.settings.Catalog, _ = NewClient(catalog.URL, catalog.Client())
	f.settings.LoopForge, _ = NewClient(loop.URL, loop.Client())
	f.settings.Authenticate = func(req *http.Request) (Identity, error) {
		actor, ok := req.Context().Value(testActor{}).(string)
		if !ok {
			return Identity{}, errors.New("missing verified session")
		}
		return Identity{Actor: actor,
			Catalog:   func(r *http.Request) error { r.Header.Set("Authorization", "authorized-"+actor); return nil },
			LoopForge: func(r *http.Request) error { r.Header.Set("Authorization", "native-"+actor); return nil },
		}, nil
	}
	f.settings.VerifyReadOnly = func(_ context.Context, _ Identity, selection Selection) (ReadOnlyPlan, bool) {
		if selection.MachineID != "dev" || selection.MaintenanceLine != "0.1.0" {
			t.Errorf("unexpected selection: %+v", selection)
		}
		return ReadOnlyPlan{StartVersion: "0.1.0.0", StartCommit: startCommit, WorkflowID: "fixture",
			WorkflowVersion: 2, NativeUserID: 7, ResultNode: "verify", ArtifactName: "result.json"}, f.approved
	}
	f.api = newHandler(f.store, f.settings, f.now)
	return f
}
func (f *fixture) writeRun(t *testing.T, w http.ResponseWriter, id string) {
	t.Helper()
	fmt.Fprintf(w, `{"id":%q,"workflowId":"fixture","workflowSnapshot":{"version":2},"status":%q,"revision":%d,"repository":{"repositoryId":"native-repo"},"executionContext":{"projectId":"native-project","issueId":%q,"taskId":"native-task","issueRunnerId":"dev","executionRunnerId":"dev","responsibleUserId":7},"nodes":{"verify":{"status":"succeeded","attempt":2}},"artifacts":[{"id":"check-1","runId":%q,"nodeId":"verify","attempt":2,"name":"result.json","stale":%t}]}`,
		id, f.runStatus, f.revision, f.issue.ID, id, f.staleArtifact)
}

type testActor struct{}

func perform(api http.Handler, actor, method, path, key, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Idempotency-Key", key)
	request.Header.Set("X-User-ID", "alice")
	if actor != "" {
		request = request.WithContext(context.WithValue(request.Context(), testActor{}, actor))
	}
	response := httptest.NewRecorder()
	api.ServeHTTP(response, request)
	return response
}
func readView(t *testing.T, res *httptest.ResponseRecorder, code int) view {
	t.Helper()
	var item view
	if res.Code != code || json.Unmarshal(res.Body.Bytes(), &item) != nil {
		t.Fatalf("HTTP %d: %s", res.Code, res.Body)
	}
	return item
}

func TestConcurrentSubmissionAndOriginalResult(t *testing.T) {
	f := newFixture(t)
	var calls sync.WaitGroup
	responses := make([]*httptest.ResponseRecorder, 6)
	for i := range responses {
		calls.Go(func() { responses[i] = perform(f.api, "alice", "POST", submission, "key", sample) })
	}
	calls.Wait()
	var id string
	insertions := 0
	for _, res := range responses {
		switch res.Code {
		case 201:
			insertions++
		case 200:
		default:
			t.Fatalf("HTTP %d: %s", res.Code, res.Body)
		}
		item := readView(t, res, res.Code)
		if id == "" {
			id = item.ID
		}
		if item.ID != id || item.URL != taskURL(id) {
			t.Fatalf("different task: %+v", item)
		}
	}
	if insertions != 1 || f.creates.Load() != 1 || f.preflights.Load() != 1 || f.dispatches.Load() != 1 {
		t.Fatal("expected one native dispatch")
	}
	conflict := perform(f.api, "alice", "POST", submission, "key", strings.Replace(sample, "检查乙", "另一条件", 1))
	if conflict.Code != 409 {
		t.Fatalf("expected conflicting key, got %d", conflict.Code)
	}
	if got := readView(t, perform(f.api, "alice", "GET", taskURL(id), "", ""), 200); got.Status != "running" {
		t.Fatalf("got %+v", got)
	}
	reopened := newHandler(f.store, f.settings, f.now)
	f.mu.Lock()
	f.runStatus = "failed"
	f.revision = 0
	f.mu.Unlock()
	f.clock.Add(31)
	if got := readView(t, perform(reopened, "alice", "GET", taskURL(id), "", ""), 200); got.Status != "running" {
		t.Fatalf("stale revision overwrote result: %+v", got)
	}
	f.mu.Lock()
	f.runStatus = "succeeded"
	f.revision = 2
	f.mu.Unlock()
	f.clock.Add(31)
	got := readView(t, perform(reopened, "alice", "GET", taskURL(id), "", ""), 200)
	if got.ID != id || got.Status != "passed" || got.Result == nil || got.StartVersion != "0.1.0.0" {
		t.Fatalf("got %+v", got)
	}
	if res := perform(reopened, "denied", "GET", taskURL(id), "", ""); res.Code != 404 {
		t.Fatalf("unexpected status %d", res.Code)
	}
	if got := readView(t, perform(reopened, "bob", "GET", taskURL(id), "", ""), 200); got.Status != "passed" {
		t.Fatalf("authorized reader: %+v", got)
	}
}

func TestUnknownNeverReplaysNativeWrites(t *testing.T) {
	for _, mode := range []string{"issue", "dispatch"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			f.lost = mode
			item := readView(t, perform(f.api, "alice", "POST", submission, "key", sample), 201)
			if item.Status != "unknown" {
				t.Fatalf("got %+v", item)
			}
			reopened := newHandler(f.store, f.settings, f.now)
			if mode == "dispatch" {
				for _, count := range []int{0, 2} {
					f.mu.Lock()
					f.runCount = count
					f.mu.Unlock()
					f.clock.Add(31)
					got := readView(t, perform(reopened, "alice", "GET", item.URL, "", ""), 200)
					if got.Status != "unknown" {
						t.Fatalf("ambiguous result: %+v", got)
					}
				}
				f.mu.Lock()
				f.runCount = 1
				f.mu.Unlock()
			}
			f.clock.Add(31)
			got := readView(t, perform(reopened, "alice", "GET", item.URL, "", ""), 200)
			duplicate := readView(t, perform(reopened, "alice", "POST", submission, "key", sample), 200)
			if got.ID != item.ID || duplicate.ID != item.ID || f.creates.Load() != 1 {
				t.Fatal("lost original task or repeated create")
			}
			if mode == "issue" && (got.Blocker != "issue_confirmed_dispatch_not_started" || f.dispatches.Load() != 0) {
				t.Fatalf("unsafe issue recovery: %+v", got)
			}
			if mode == "dispatch" && (got.Status != "running" || f.dispatches.Load() != 1) {
				t.Fatalf("unsafe dispatch recovery: %+v", got)
			}
		})
	}
}

func TestNoDispatchWithoutVerifiedScope(t *testing.T) {
	for _, code := range []string{"upstream_unavailable", "release_lock_required", "execution_machine_unavailable"} {
		t.Run(code, func(t *testing.T) {
			f := newFixture(t)
			input := sample
			switch code {
			case "upstream_unavailable":
				f.source = "demo"
			case "release_lock_required":
				f.approved = false
			case "execution_machine_unavailable":
				input = strings.TrimSuffix(sample, "}") + `,"executionBindingId":"offline"}`
			}
			if res := perform(f.api, "", "POST", submission, "key", input); res.Code != 401 {
				t.Fatalf("spoofed user accepted: %d", res.Code)
			}
			if res := perform(f.api, "bob", "POST", submission, "key", input); res.Code != 403 {
				t.Fatalf("read-only actor accepted: %d", res.Code)
			}
			if res := perform(f.api, "alice", "POST", submission, "key", strings.TrimSuffix(input, "}")+`,"readOnly":true}`); res.Code != 400 {
				t.Fatalf("client set execution mode: %d", res.Code)
			}
			got := readView(t, perform(f.api, "alice", "POST", submission, "key", input), 201)
			if got.Status != "blocked" || got.Blocker != code || f.creates.Load() != 0 || f.dispatches.Load() != 0 {
				t.Fatalf("unexpected execution: %+v", got)
			}
		})
	}
}

func TestResultRequiresCurrentEvidence(t *testing.T) {
	f := newFixture(t)
	f.runStatus = "succeeded"
	f.staleArtifact = true
	item := readView(t, perform(f.api, "alice", "POST", submission, "key", sample), 201)
	got := readView(t, perform(f.api, "alice", "GET", item.URL, "", ""), 200)
	if got.Status != "unknown" || got.Blocker != "result_unverified" || got.Result != nil {
		t.Fatalf("unexpected result: %+v", got)
	}
	f.clock.Add(31)
	f.mu.Lock()
	f.staleArtifact = false
	f.artifactExit = 2
	f.mu.Unlock()
	got = readView(t, perform(f.api, "alice", "GET", item.URL, "", ""), 200)
	if got.Status != "failed" || got.Result == nil || got.Blocker != "execution_failed" {
		t.Fatalf("nonzero exit: %+v", got)
	}
}
