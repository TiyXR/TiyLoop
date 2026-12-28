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
func (s *testStore) findSubmission(_ context.Context, actor, product, key string) (record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, row := range s.rows {
		if row.Actor == actor && row.ProductID == product && row.Key == key {
			return row, nil
		}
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
const recoverBody = `{"mode":"recover"}`
const continueBody = `{"mode":"recover","continueIfUnsent":true}`

type fixture struct {
	api                                http.Handler
	settings                           Settings
	store                              *testStore
	now                                func() time.Time
	issue                              nativeIssue
	lost, runStatus                    string
	source                             string
	machineState, machineReason        string
	revision                           int
	runCount                           int
	onlyRerun                          bool
	artifactExit                       int
	staleArtifact                      bool
	approved                           bool
	clock                              atomic.Int64
	mu                                 sync.Mutex
	creates, dispatches, preflights    atomic.Int32
	nativeTaskReads                    atomic.Int32
	aliceReadOnly, bobCanDevelop       atomic.Bool
	contextReads, readScopeReads       atomic.Int32
	nativeReads                        atomic.Int32
	contextCode, readScopeCode         int
	readScopeProduct, readScopeProject string
	nativeReadCode                     int
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{runStatus: "running", source: "live", machineState: "selectable", runCount: 1, approved: true, revision: 1,
		store:            &testStore{rows: map[string]record{}},
		readScopeProduct: "product-a", readScopeProject: "native-project",
	}
	f.now = func() time.Time { return time.Unix(f.clock.Load(), 0).UTC() }
	catalog := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.Method != "GET" {
			t.Errorf("unexpected catalog request: %s %s", r.Method, r.URL.Path)
		}
		actor := r.Header.Get("Authorization")
		if actor != "authorized-alice" && actor != "authorized-bob" {
			w.WriteHeader(404)
			return
		}
		switch r.URL.Path {
		case "/internal/catalog/v1/products/product-a/read-scope":
			f.readScopeReads.Add(1)
			switch f.readScopeCode {
			case 401:
				w.WriteHeader(401)
				fmt.Fprint(w, `{"code":"authentication_required"}`)
			case 404:
				w.WriteHeader(404)
				fmt.Fprint(w, `{"code":"product_not_found"}`)
			case 409:
				w.WriteHeader(409)
				fmt.Fprint(w, `{"code":"development_binding_invalid"}`)
			case 503:
				w.WriteHeader(503)
				fmt.Fprint(w, `{"code":"catalog_unavailable"}`)
			default:
				fmt.Fprintf(w, `{"productId":%q,"developmentProjectId":%q}`, f.readScopeProduct, f.readScopeProject)
			}
			return
		case "/api/catalog/v1/products/product-a/development-context":
			f.contextReads.Add(1)
			switch f.contextCode {
			case 409:
				w.WriteHeader(409)
				fmt.Fprint(w, `{"code":"repository_unconfigured"}`)
				return
			case 503:
				w.WriteHeader(503)
				fmt.Fprint(w, `{"code":"catalog_unavailable"}`)
				return
			}
		default:
			t.Errorf("unexpected catalog request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
			return
		}
		canDevelop := actor == "authorized-alice" && !f.aliceReadOnly.Load() ||
			actor == "authorized-bob" && f.bobCanDevelop.Load()
		fmt.Fprintf(w, `{"source":%q,"productId":"product-a","developmentProject":{"id":"native-project"},"repository":{"id":"native-repo"},"canDevelop":%t,"defaultMachineId":"dev","machines":[{"id":"dev","state":%q,"reason":%q},{"id":"offline","state":"blocked","reason":"offline"}]}`,
			f.source, canDevelop, f.machineState, f.machineReason)
	}))
	loop := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.Header.Get("Authorization") != "native-alice" {
			t.Error("incorrect native delegation")
			w.WriteHeader(401)
			return
		}
		if r.Method == http.MethodGet {
			f.nativeReads.Add(1)
			if f.nativeReadCode != 0 {
				w.WriteHeader(f.nativeReadCode)
				return
			}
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
			fmt.Fprintf(w, `{"id":"task-run-1","issueId":%q,"workflowId":"fixture","runId":"run-1","dispatchMode":"primary","triggerOrigin":"manual"}`, f.issue.ID)
		case r.Method == "GET" && r.URL.Path == issuePath(f.issue.ID):
			json.NewEncoder(w).Encode(map[string]nativeIssue{"issue": f.issue})
		case r.Method == "GET" && r.URL.Path == issuePath(f.issue.ID)+"/runs":
			fmt.Fprint(w, "[")
			if f.onlyRerun {
				f.writeRun(t, w, "rerun-2")
			} else {
				for i := 1; i <= f.runCount; i++ {
					if i > 1 {
						fmt.Fprint(w, ",")
					}
					f.writeRun(t, w, fmt.Sprintf("run-%d", i))
				}
			}
			fmt.Fprint(w, "]")
		case r.Method == "GET" && strings.HasPrefix(r.URL.Path, "/api/tasks/task-"):
			f.nativeTaskReads.Add(1)
			runID := strings.TrimPrefix(r.URL.Path, "/api/tasks/task-")
			mode := "primary"
			if runID == "rerun-2" {
				mode = "rerun"
			}
			fmt.Fprintf(w, `{"id":%q,"issueId":%q,"workflowId":"fixture","runId":%q,"dispatchMode":%q,"triggerOrigin":"manual"}`, "task-"+runID, f.issue.ID, runID, mode)
		case r.Method == "GET" && r.URL.Path == "/api/runs/run-1":
			f.writeRun(t, w, "run-1")
		case r.Method == "GET" && r.URL.Path == "/api/runs/run-1/artifacts/check-1":
			fmt.Fprintf(w, `{"startCommit":%q,"summary":"样例结果已核对","exitCode":%d}`, startCommit, f.artifactExit)
		case r.Method == "GET" && r.URL.Path == "/api/runs/rerun-2":
			f.writeRun(t, w, "rerun-2")
		case r.Method == "GET" && r.URL.Path == "/api/runs/rerun-2/artifacts/check-1":
			fmt.Fprintf(w, `{"startCommit":%q,"summary":"后续重跑结果","exitCode":0}`, startCommit)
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
	fmt.Fprintf(w, `{"id":%q,"workflowId":"fixture","workflowSnapshot":{"version":2},"status":%q,"revision":%d,"repository":{"repositoryId":"native-repo"},"executionContext":{"projectId":"native-project","issueId":%q,"taskId":%q,"issueRunnerId":"dev","executionRunnerId":"dev","responsibleUserId":7},"nodes":{"verify":{"status":"succeeded","attempt":2}},"artifacts":[{"id":"check-1","runId":%q,"nodeId":"verify","attempt":2,"name":"result.json","stale":%t}]}`,
		id, f.runStatus, f.revision, f.issue.ID, "task-"+id, id, f.staleArtifact)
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
			got := readView(t, perform(reopened, "alice", "POST", submission, "key", continueBody), 200)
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

func TestLostDispatchDoesNotAdoptOnlyLaterRerun(t *testing.T) {
	f := newFixture(t)
	f.lost = "dispatch"
	item := readView(t, perform(f.api, "alice", "POST", submission, "key", sample), 201)
	f.mu.Lock()
	// The original primary Task failed before it acquired a Run.
	f.onlyRerun, f.runStatus = true, "succeeded"
	f.mu.Unlock()
	got := readView(t, perform(f.api, "alice", "GET", item.URL, "", ""), 200)
	row, err := f.store.find(context.Background(), item.ID)
	if err != nil || got.Status != "unknown" || got.Result != nil || row.Data.RunID != "" || row.Data.NativeTaskID != "" {
		t.Fatalf("later rerun was adopted: %+v, %+v, %v", got, row.Data, err)
	}
	readView(t, perform(f.api, "alice", "POST", submission, "key", sample), 200)
	if f.nativeTaskReads.Load() != 1 || f.dispatches.Load() != 1 || f.creates.Load() != 1 {
		t.Fatal("expected a read-only native Task check without replay")
	}
}

type interruptedCreate struct {
	*testStore
	cancel context.CancelFunc
}

func (s interruptedCreate) create(ctx context.Context, row record) (record, error) {
	saved, err := s.testStore.create(ctx, row)
	s.cancel()
	return saved, err
}

func TestInterruptedBeforeNativeWriteCanRetryOriginalSubmission(t *testing.T) {
	f := newFixture(t)
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), testActor{}, "alice"))
	defer cancel()
	request := httptest.NewRequest("POST", submission, strings.NewReader(sample)).WithContext(ctx)
	request.Header.Set("Idempotency-Key", "key")
	interrupted := newHandler(interruptedCreate{f.store, cancel}, f.settings, f.now)
	interrupted.ServeHTTP(httptest.NewRecorder(), request)
	reopened := newHandler(f.store, f.settings, f.now)
	saved := readView(t, perform(reopened, "alice", "POST", submission, "key", continueBody), 200)
	if saved.Status != "accepted" || f.creates.Load() != 0 {
		t.Fatalf("continued before the acceptance window elapsed: %+v", saved)
	}
	f.clock.Add(31)
	pending := readView(t, perform(reopened, "alice", "GET", saved.URL, "", ""), 200)
	if pending.Status != "blocked" || pending.Blocker != "submission_not_dispatched" ||
		f.creates.Load() != 0 || f.dispatches.Load() != 0 {
		t.Fatalf("interrupted task was shown as queued or GET triggered a write: %+v", pending)
	}
	for _, body := range []string{sample, recoverBody, `{"mode":"recover","continueIfUnsent":false}`} {
		got := readView(t, perform(reopened, "alice", "POST", submission, "key", body), 200)
		if got.ID != saved.ID || got.Blocker != "submission_not_dispatched" || f.creates.Load() != 0 {
			t.Fatalf("original POST or lookup started execution: %+v", got)
		}
	}
	f.aliceReadOnly.Store(true)
	if res := perform(reopened, "alice", "POST", submission, "key", continueBody); res.Code != 403 {
		t.Fatalf("read-only original actor resumed submission: HTTP %d", res.Code)
	}
	f.aliceReadOnly.Store(false)
	var calls sync.WaitGroup
	replies := make([]*httptest.ResponseRecorder, 4)
	for i := range replies {
		calls.Go(func() { replies[i] = perform(reopened, "alice", "POST", submission, "key", continueBody) })
	}
	calls.Wait()
	for _, res := range replies {
		if got := readView(t, res, 200); got.ID != saved.ID {
			t.Fatalf("retry changed task ID: %+v", got)
		}
	}
	after := readView(t, perform(reopened, "alice", "GET", saved.URL, "", ""), 200)
	if after.Status != "running" || f.creates.Load() != 1 || f.preflights.Load() != 1 || f.dispatches.Load() != 1 {
		t.Fatalf("expected exactly one execution on the original task: %+v", after)
	}
}

func TestRecoveryAfterAccountChangeNeverCreatesAnotherTask(t *testing.T) {
	f := newFixture(t)
	f.bobCanDevelop.Store(true)
	// Submit as Alice, then discard the response as a browser would on disconnect.
	perform(f.api, "alice", "POST", submission, "original-key", sample)
	ctx := context.Background()
	original, err := f.store.findSubmission(ctx, "alice", "product-a", "original-key")
	if err != nil {
		t.Fatal(err)
	}
	for _, scenario := range []struct{ actor, path, key, body string }{
		{"bob", submission, "original-key", recoverBody},
		{"bob", submission, "original-key", continueBody},
		{"alice", strings.Replace(submission, "product-a", "product-b", 1), "original-key", recoverBody},
		{"alice", submission, "missing-key", continueBody},
	} {
		res := perform(f.api, scenario.actor, "POST", scenario.path, scenario.key, scenario.body)
		if res.Code != 404 || strings.TrimSpace(res.Body.String()) != `{"code":"task_not_found"}` {
			t.Fatalf("unexpected recovery response for %+v: %d %s", scenario, res.Code, res.Body)
		}
	}
	for _, body := range []string{
		`{"mode":"recover","actor":"alice"}`,
		`{"mode":"recover","description":"替换原正文"}`,
		`{"mode":"recover","continueIfUnsent":null}`,
		`{"mode":"unknown","description":"尝试走新建","maintenanceLine":"0.1.0"}`,
	} {
		res := perform(f.api, "bob", "POST", submission, "original-key", body)
		if res.Code != 400 {
			t.Fatalf("invalid recovery body was accepted: %d %s", res.Code, res.Body)
		}
	}
	for _, body := range []string{recoverBody, continueBody} {
		got := readView(t, perform(f.api, "alice", "POST", submission, "original-key", body), 200)
		if got.ID != original.ID || got.URL != taskURL(original.ID) || got.Status != "running" || got.Description != original.Data.Request.Description {
			t.Fatalf("original task was not recovered: %+v", got)
		}
	}
	if len(f.store.rows) != 1 || f.creates.Load() != 1 || f.preflights.Load() != 1 || f.dispatches.Load() != 1 {
		t.Fatal("recovery created or replayed a task")
	}
}

func TestUnverifiedCatalogBindingCannotDispatch(t *testing.T) {
	f := newFixture(t)
	f.machineState, f.machineReason = "blocked", "unverified"
	for i, body := range []string{sample, strings.TrimSuffix(sample, "}") + `,"executionBindingId":"dev"}`} {
		got := readView(t, perform(f.api, "alice", "POST", submission, fmt.Sprintf("key-%d", i), body), 201)
		if got.Status != "blocked" || got.Blocker != "execution_machine_unavailable" {
			t.Fatalf("unverified binding allowed: %+v", got)
		}
	}
	if f.creates.Load() != 0 || f.dispatches.Load() != 0 {
		t.Fatal("unverified binding triggered native write")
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
