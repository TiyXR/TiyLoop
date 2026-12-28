package catalog

import (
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

func readyWindowsRunner(id string, userID int64) nativeRunner {
	return nativeRunner{
		reference: reference{ID: id, Name: "研发机"}, OS: "windows", Status: "online", OwnerID: userID, CanUseInProject: true,
		Runtimes: []nativeRuntime{
			{Provider: "terminal", Status: "online", Capabilities: []string{"windows-direct-v1"}},
			{Provider: "windows-desktop", Status: "online"},
			{Provider: "codex", AuthMode: "local", Status: "online", Capabilities: []string{"non_interactive"}},
		},
	}
}

func readyMachineRecord(now time.Time) *readinessRecord {
	record := &readinessRecord{}
	record.Binding.readinessScope = readinessScope{
		UserID: 11, ProductID: "demo", ProjectID: "development", RunnerID: "unverified",
		BindingRevision: "fixture-revision", Directory: "C:/fixture/work", VolumeID: "fixture-volume", AccountRef: "fixture-account",
	}
	record.Binding.QuotaBytes, record.Binding.BudgetBytes = 1000, 100
	record.Facts.readinessScope = record.Binding.readinessScope
	ready := true
	free, used, reserved := uint64(150), uint64(850), uint64(50)
	record.Facts.RootMatch, record.Facts.DirectoryReady = &ready, &ready
	record.Facts.MeasuredAt, record.Facts.ExpiresAt = now.Add(-time.Minute), now.Add(time.Minute)
	record.Facts.CallerFreeBytes, record.Facts.UsedBytes, record.Facts.ReservedBytes = &free, &used, &reserved
	return record
}

func TestNativeMachineReadinessChecksSingleVolumeAndCurrentCapabilities(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*nativeRunner, *readinessRecord)
		reason string
	}{
		{"both balances exactly cover budget", func(*nativeRunner, *readinessRecord) {}, ""},
		{"missing share", func(r *nativeRunner, _ *readinessRecord) { r.CanUseInProject = false }, "project_not_granted"},
		{"offline runner", func(r *nativeRunner, _ *readinessRecord) { r.Status = "offline" }, "offline"},
		{"unrecognized runner state", func(r *nativeRunner, _ *readinessRecord) { r.Status = "busy" }, "unverified"},
		{"missing Windows Direct", func(r *nativeRunner, _ *readinessRecord) { r.Runtimes[0].Capabilities = nil }, "unverified"},
		{"wrong OS", func(r *nativeRunner, _ *readinessRecord) { r.OS = "linux" }, "unverified"},
		{"offline desktop", func(r *nativeRunner, _ *readinessRecord) { r.Runtimes[1].Status = "offline" }, "desktop_unavailable"},
		{"missing desktop signal", func(r *nativeRunner, _ *readinessRecord) { r.Runtimes[1].Status = "" }, "unverified"},
		{"personal credential mode", func(r *nativeRunner, _ *readinessRecord) { r.Runtimes[2].AuthMode = "personal" }, "unverified"},
		{"local Codex offline", func(r *nativeRunner, _ *readinessRecord) { r.Runtimes[2].Status = "offline" }, "account_unavailable"},
		{"missing non-interactive capability", func(r *nativeRunner, _ *readinessRecord) { r.Runtimes[2].Capabilities = nil }, "unverified"},
		{"wrong runner", func(r *nativeRunner, _ *readinessRecord) { r.ID = "other" }, "unverified"},
		{"wrong owner", func(r *nativeRunner, _ *readinessRecord) { r.OwnerID = 22 }, "unverified"},
		{"wrong revision", func(_ *nativeRunner, r *readinessRecord) { r.Facts.BindingRevision = "previous" }, "unverified"},
		{"wrong directory", func(_ *nativeRunner, r *readinessRecord) { r.Facts.Directory = "D:/fixture/work" }, "unverified"},
		{"wrong volume", func(_ *nativeRunner, r *readinessRecord) { r.Facts.VolumeID = "other-volume" }, "unverified"},
		{"wrong account reference", func(_ *nativeRunner, r *readinessRecord) { r.Facts.AccountRef = "other-account" }, "unverified"},
		{"expired", func(_ *nativeRunner, r *readinessRecord) { r.Facts.ExpiresAt = r.Facts.MeasuredAt }, "unverified"},
		{"future measurement", func(_ *nativeRunner, r *readinessRecord) { r.Facts.MeasuredAt = r.Facts.ExpiresAt }, "unverified"},
		{"unknown current root", func(_ *nativeRunner, r *readinessRecord) { r.Facts.RootMatch = nil }, "unverified"},
		{"different current root", func(_ *nativeRunner, r *readinessRecord) { value := false; r.Facts.RootMatch = &value }, "workspace_unavailable"},
		{"directory access denied", func(_ *nativeRunner, r *readinessRecord) { value := false; r.Facts.DirectoryReady = &value }, "workspace_unavailable"},
		{"missing used", func(_ *nativeRunner, r *readinessRecord) { r.Facts.UsedBytes = nil }, "unverified"},
		{"missing reservations", func(_ *nativeRunner, r *readinessRecord) { r.Facts.ReservedBytes = nil }, "unverified"},
		{"missing budget", func(_ *nativeRunner, r *readinessRecord) { r.Binding.BudgetBytes = 0 }, "unverified"},
		{"quota shortage despite free bytes", func(_ *nativeRunner, r *readinessRecord) { r.Binding.QuotaBytes-- }, "insufficient_space"},
		{"physical shortage despite quota", func(_ *nativeRunner, r *readinessRecord) { *r.Facts.CallerFreeBytes-- }, "insufficient_space"},
		{"reservation larger than either balance", func(_ *nativeRunner, r *readinessRecord) { *r.Facts.ReservedBytes = ^uint64(0) }, "insufficient_space"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runner := readyWindowsRunner("unverified", 11)
			record := readyMachineRecord(time.Now())
			tc.change(&runner, record)
			got := runner.machine(record)
			wantState := "blocked"
			if tc.reason == "" {
				wantState = "selectable"
			}
			if got.State != wantState || got.Reason != tc.reason {
				t.Fatalf("machine = %+v, want %s / %q", got, wantState, tc.reason)
			}
		})
	}
}

func TestStoredLiveReadinessRequiresCurrentScopedSnapshot(t *testing.T) {
	project, repository := "development", "repository"
	store := &memoryCatalog{
		rows: []productRecord{
			{ID: "demo", ProjectID: &project, RepositoryID: &repository},
			{ID: "other-product", ProjectID: &project, RepositoryID: &repository},
		},
		ids:      map[int64][]string{11: {"unverified"}, 22: {"other", "unverified"}},
		defaults: map[int64]string{11: "unverified", 22: "other"},
	}
	path := filepath.Join(t.TempDir(), "readiness.json")
	var revokeOnRunner atomic.Bool
	native := browserNative(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.RequestURI() {
		case currentSessionPath:
			cookie, _ := r.Cookie(authCookieName)
			if cookie.Value == firstSession {
				writeBrowserIdentity(w, 11)
			} else {
				writeBrowserIdentity(w, 22)
			}
		case "/api/runners?projectId=development":
			// Revoke before the native response is sent, within this Catalog request.
			if revokeOnRunner.Swap(false) {
				if err := os.Remove(path); err != nil {
					t.Error(err)
				}
			}
			if err := json.NewEncoder(w).Encode([]nativeRunner{readyWindowsRunner("unverified", 11), readyWindowsRunner("other", 22)}); err != nil {
				t.Error(err)
			}
		default:
			serveFixture(w, r)
		}
	})
	withoutEvidence := &StoredCatalog{store: store, upstream: native}
	enabled := withoutEvidence.WithReadinessFile(path)
	save := func(record *readinessRecord) {
		t.Helper()
		data, err := json.Marshal(record)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	verify := func(handler http.Handler, product, session, machineID, reason string) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, strings.Replace(contextPath, "/demo/", "/"+product+"/", 1), nil)
		req.AddCookie(&http.Cookie{Name: authCookieName, Value: session})
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, req)
		var body developmentContext
		err := json.Unmarshal(resp.Body.Bytes(), &body)
		if resp.Code != http.StatusOK || resp.Header().Get("Cache-Control") != "no-store" || err != nil ||
			body.Source != "live" || !body.CanDevelop || len(body.Machines) != 1 || body.DefaultMachineID == nil ||
			*body.DefaultMachineID != machineID || body.Machines[0].ID != machineID || body.Machines[0].Reason != reason ||
			strings.Contains(resp.Body.String(), "fixture-volume") || strings.Contains(resp.Body.String(), "fixture-account") ||
			strings.Contains(resp.Body.String(), "C:/fixture") {
			t.Fatalf("live response = %d %s (%v)", resp.Code, resp.Body, err)
		}
		if want := (reason == ""); (body.Machines[0].State == "selectable") != want {
			t.Fatalf("live machine = %+v, selectable = %t", body.Machines[0], want)
		}
		return resp.Body.String()
	}

	checkCapacity := func(body string, want *currentMachineCapacity) {
		t.Helper()
		if want == nil {
			if strings.Contains(body, `"capacity":`) {
				t.Fatalf("unexpected capacity projection: %s", body)
			}
			return
		}
		var projection struct {
			Machines []struct {
				Capacity *currentMachineCapacity `json:"capacity"`
			} `json:"machines"`
		}
		err := json.Unmarshal([]byte(body), &projection)
		if err != nil || len(projection.Machines) != 1 || projection.Machines[0].Capacity == nil ||
			*projection.Machines[0].Capacity != *want {
			t.Fatalf("capacity projection = %s, want %+v (%v)", body, *want, err)
		}
	}

	browser := enabled.BrowserHandler()
	internal := enabled.TaskReadHandler()
	verify(browser, "demo", firstSession, "unverified", "unverified")
	record := readyMachineRecord(time.Now())
	save(record)
	verify(withoutEvidence.BrowserHandler(), "demo", firstSession, "unverified", "unverified")
	checkCapacity(verify(internal, "demo", firstSession, "unverified", ""), nil)
	record.Binding.TemplateID = "template-a"
	save(record)
	checkCapacity(verify(browser, "demo", firstSession, "unverified", ""), nil)
	firstCapacity := currentMachineCapacity{TemplateID: "template-a", BindingRevision: "fixture-revision", BudgetBytes: 100}
	checkCapacity(verify(internal, "demo", firstSession, "unverified", ""), &firstCapacity)
	verify(browser, "other-product", firstSession, "unverified", "unverified")
	checkCapacity(verify(internal, "demo", secondSession, "other", "unverified"), nil)

	// The old reservation can still exist and the same runner stays selectable
	// after its approved directory and budget change.
	record.Binding.BudgetBytes, record.Binding.TemplateID = 80, "template-b"
	record.Binding.Directory, record.Binding.BindingRevision = "C:/fixture/new", "revision-new"
	record.Facts.readinessScope = record.Binding.readinessScope
	save(record)
	secondCapacity := currentMachineCapacity{TemplateID: "template-b", BindingRevision: "revision-new", BudgetBytes: 80}
	checkCapacity(verify(internal, "demo", firstSession, "unverified", ""), &secondCapacity)
	checkCapacity(verify(browser, "demo", firstSession, "unverified", ""), nil)

	revokeOnRunner.Store(true)
	verify(browser, "demo", firstSession, "unverified", "unverified")
	save(record)
	verify(browser, "demo", firstSession, "unverified", "")
	revokeOnRunner.Store(true)
	checkCapacity(verify(internal, "demo", firstSession, "unverified", "unverified"), nil)
	save(record)
	checkCapacity(verify(internal, "demo", firstSession, "unverified", ""), &secondCapacity)

	record.Binding.ProjectID, record.Facts.ProjectID = "other-project", "other-project"
	save(record)
	verify(browser, "demo", firstSession, "unverified", "unverified")

	record = readyMachineRecord(time.Now().Add(-time.Hour))
	save(record)
	verify(internal, "demo", firstSession, "unverified", "unverified")

	if err := os.WriteFile(path, []byte(`{"facts":`), 0600); err != nil {
		t.Fatal(err)
	}
	verify(browser, "demo", firstSession, "unverified", "unverified")
}
