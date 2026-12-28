package task

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadScopeSurvivesDevelopmentContextFailure(t *testing.T) {
	for _, scenario := range []struct {
		name string
		code int
	}{
		{"repository_unbound", http.StatusConflict},
		{"runner_query_failed", http.StatusServiceUnavailable},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			f := newFixture(t)
			original := readView(t, perform(f.api, "alice", "POST", submission, "key", sample), http.StatusCreated)
			f.mu.Lock()
			f.contextCode = scenario.code
			f.mu.Unlock()
			f.aliceReadOnly.Store(true)

			got := readView(t, perform(f.api, "alice", "GET", original.URL, "", ""), http.StatusOK)
			recovered := readView(t, perform(f.api, "alice", "POST", submission, "key", recoverBody), http.StatusOK)
			for _, item := range []view{got, recovered} {
				if item.ID != original.ID || item.Status != "running" || item.LastCheckedAt == nil {
					t.Fatalf("original execution was not read back: %+v", item)
				}
			}
			if f.contextReads.Load() != 1 || f.readScopeReads.Load() != 2 || f.nativeReads.Load() != 1 {
				t.Fatal("read-back did not use just read-scope and the original execution")
			}

			for _, request := range []struct{ key, body string }{
				{"new-key", sample},
				{"key", continueBody},
			} {
				resp := perform(f.api, "alice", "POST", submission, request.key, request.body)
				if resp.Code != scenario.code {
					t.Fatalf("write request bypassed development context: HTTP %d %s", resp.Code, resp.Body)
				}
			}
			if len(f.store.rows) != 1 || f.creates.Load() != 1 || f.preflights.Load() != 1 || f.dispatches.Load() != 1 {
				t.Fatal("read-back or a blocked write created another task or execution")
			}
		})
	}
}

func TestReadScopeRequiresCurrentProductAndProjectPermission(t *testing.T) {
	f := newFixture(t)
	original := readView(t, perform(f.api, "alice", "POST", submission, "key", sample), http.StatusCreated)

	reader := readView(t, perform(f.api, "bob", "GET", original.URL, "", ""), http.StatusOK)
	if reader.ID != original.ID || reader.Status != "queued" || f.nativeReads.Load() != 0 {
		t.Fatalf("other product reader did not receive just the saved task: %+v", reader)
	}
	denied := perform(f.api, "bob", "POST", submission, "key", recoverBody)
	if denied.Code != 404 {
		t.Fatalf("other reader recovered another actor's key: HTTP %d %s", denied.Code, denied.Body)
	}

	for _, scenario := range []struct {
		status   int
		code     string
		product  string
		project  string
		expected int
	}{
		{401, "authentication_required", "product-a", "native-project", 401},
		{404, "task_not_found", "product-a", "native-project", 404},
		{409, "development_context_blocked", "product-a", "native-project", 409},
		{503, "catalog_unavailable", "product-a", "native-project", 503},
		{200, "catalog_unavailable", "other-product", "native-project", 503},
		{200, "catalog_unavailable", "product-a", "", 503},
	} {
		f.mu.Lock()
		f.readScopeCode, f.readScopeProduct, f.readScopeProject = scenario.status, scenario.product, scenario.project
		f.mu.Unlock()
		for _, resp := range []*httptest.ResponseRecorder{
			perform(f.api, "alice", "GET", original.URL, "", ""),
			perform(f.api, "alice", "POST", submission, "key", recoverBody),
		} {
			if resp.Code != scenario.expected || strings.TrimSpace(resp.Body.String()) != fmt.Sprintf(`{"code":%q}`, scenario.code) {
				t.Fatalf("read-scope denial was not preserved: %+v, HTTP %d %s", scenario, resp.Code, resp.Body)
			}
		}
	}
	if f.nativeReads.Load() != 0 || len(f.store.rows) != 1 || f.dispatches.Load() != 1 {
		t.Fatal("denied or foreign read refreshed or created an execution")
	}
}

func TestReadScopeDoesNotRetargetOriginalExecution(t *testing.T) {
	f := newFixture(t)
	original := readView(t, perform(f.api, "alice", "POST", submission, "key", sample), http.StatusCreated)
	checked := readView(t, perform(f.api, "alice", "GET", original.URL, "", ""), http.StatusOK)
	if checked.Status != "running" || checked.LastCheckedAt == nil {
		t.Fatalf("missing original observation: %+v", checked)
	}
	f.clock.Add(31)
	f.mu.Lock()
	f.readScopeProject = "rebound-project"
	f.mu.Unlock()
	nativeReads := f.nativeReads.Load()
	reopened := readView(t, perform(f.api, "alice", "GET", original.URL, "", ""), http.StatusOK)
	recovered := readView(t, perform(f.api, "alice", "POST", submission, "key", recoverBody), http.StatusOK)
	for _, item := range []view{reopened, recovered} {
		if item.ID != original.ID || item.Status != checked.Status || item.Blocker != "execution_unconfirmed" ||
			item.LastCheckedAt == nil || !item.LastCheckedAt.Equal(*checked.LastCheckedAt) {
			t.Fatalf("changed project replaced the original observation: %+v", item)
		}
	}
	if f.nativeReads.Load() != nativeReads {
		t.Fatal("project rebound triggered a native lookup")
	}

	f.mu.Lock()
	f.readScopeProject = "native-project"
	f.mu.Unlock()
	settings := f.settings
	settings.Authenticate = func(req *http.Request) (Identity, error) {
		who, err := f.settings.Authenticate(req)
		who.LoopForge = nil
		return who, err
	}
	withoutDelegation := newHandler(f.store, settings, f.now)
	got := readView(t, perform(withoutDelegation, "alice", "GET", original.URL, "", ""), http.StatusOK)
	if got.ID != original.ID || got.Blocker != "execution_unconfirmed" || f.nativeReads.Load() != nativeReads {
		t.Fatalf("read without native delegation did not use the saved task: %+v", got)
	}

	f.mu.Lock()
	f.nativeReadCode = http.StatusNotFound
	f.mu.Unlock()
	got = readView(t, perform(f.api, "alice", "GET", original.URL, "", ""), http.StatusOK)
	row, err := f.store.find(context.Background(), original.ID)
	if err != nil || got.Status != checked.Status || got.Blocker != "execution_unconfirmed" ||
		got.LastCheckedAt == nil || !got.LastCheckedAt.Equal(*checked.LastCheckedAt) ||
		row.Data.Scope.ProjectID != "native-project" || row.Data.RunID != "run-1" ||
		f.nativeReads.Load() != nativeReads+1 || f.dispatches.Load() != 1 {
		t.Fatalf("failed original lookup changed the saved execution: %+v, %v", got, err)
	}
}
