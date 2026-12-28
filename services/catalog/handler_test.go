package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const (
	contextPath = "/api/catalog/v1/products/demo/development-context"
	projectJSON = `{"id":"development","name":"研发空间","ownerId":11,
		"members":[{"userId":22,"role":"maintainer"},{"userId":33,"role":"viewer"}]}`
	repositoryJSON = `{"id":"repository","name":"示例仓库","projectId":"development","cloneUrl":"https://example.invalid/internal"}`
	runnersJSON    = `[
		{"id":"unverified","name":"待核验","ownerUserId":11,"canUseInProject":true,"status":"online","loginModels":{"internal":[]}},
		{"id":"other","name":"另一人","ownerUserId":22,"canUseInProject":true,"status":"online"},
		{"id":"site","name":"现场机","ownerUserId":11,"canUseInProject":true,"status":"online"},
		{"id":"offline","name":"离线机","ownerUserId":11,"canUseInProject":true,"status":"offline"},
		{"id":"pool","name":"平台池","canUseInProject":true,"status":"online"},
		{"id":"not-shared","name":"未共享","ownerUserId":11,"status":"offline"}
	]`
)

func setup(t *testing.T, userID int64, native http.HandlerFunc) (*LoopForge, ResolveCaller) {
	t.Helper()
	const fixtureSession = "fixture-session"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("agentflow_user")
		if r.Method != http.MethodGet || err != nil || cookie.Value != fixtureSession ||
			len(r.Cookies()) != 1 || r.Header.Get("Authorization") != "" || r.Header.Get("X-User-Id") != "" {
			t.Errorf("unexpected upstream method, credential or headers")
		}
		w.Header().Set("Content-Type", "application/json")
		native(w, r)
	}))
	t.Cleanup(server.Close)
	upstream, err := NewLoopForge(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(upstream.http.CloseIdleConnections)
	resolve := func(*http.Request) (Caller, error) {
		return Caller{UserID: userID, LoopForgeSession: fixtureSession}, nil
	}
	return upstream, resolve
}

func projectScope(ctx context.Context, userID int64, productID string) (ProductScope, error) {
	if productID != "demo" {
		return ProductScope{}, ErrProductNotFound
	}
	scope := ProductScope{ProjectID: "development", RepositoryID: "repository"}
	switch userID {
	case 11:
		scope.LocalRunnerIDs = []string{"offline", "not-shared", "unverified", "other", "pool"}
		scope.DefaultMachineID = "offline"
	case 22:
		scope.LocalRunnerIDs = []string{"other"}
		scope.DefaultMachineID = "removed"
	case 33:
		scope.LocalRunnerIDs = []string{"unverified"}
	default:
		return ProductScope{}, ErrProductNotFound
	}
	return scope, nil
}

func serveFixture(w http.ResponseWriter, r *http.Request) {
	switch r.URL.RequestURI() {
	case "/api/projects/development":
		_, _ = w.Write([]byte(projectJSON))
	case "/api/repositories/repository":
		_, _ = w.Write([]byte(repositoryJSON))
	case "/api/runners?projectId=development":
		_, _ = w.Write([]byte(runnersJSON))
	default:
		http.Error(w, "unexpected native path", http.StatusBadRequest)
	}
}

func perform(t *testing.T, handler http.Handler, path string, status int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("X-User-Id", "22")
	req.Header.Set("Authorization", "Bearer ignored")
	req.AddCookie(&http.Cookie{Name: "agentflow_user", Value: "unverified-browser-value"})
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	if resp.Code != status || resp.Header().Get("Cache-Control") != "no-store" ||
		!strings.HasPrefix(resp.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("unexpected response %d headers %v body %s", resp.Code, resp.Header(), resp.Body)
	}
	return resp
}

func TestDevelopmentContextUsesCallerAndProduct(t *testing.T) {
	cases := []struct {
		name string
		user int64
		want string
	}{
		{"owner", 11, `{"source":"live","productId":"demo","developmentProject":{"id":"development","name":"研发空间"},"repository":{"id":"repository","name":"示例仓库"},"canDevelop":true,"defaultMachineId":"offline","machines":[{"id":"not-shared","name":"未共享","state":"blocked","reason":"project_not_granted"},{"id":"offline","name":"离线机","state":"blocked","reason":"offline"},{"id":"unverified","name":"待核验","state":"blocked","reason":"unverified"}]}`},
		{"different developer", 22, `{"source":"live","productId":"demo","developmentProject":{"id":"development","name":"研发空间"},"repository":{"id":"repository","name":"示例仓库"},"canDevelop":true,"defaultMachineId":null,"machines":[{"id":"other","name":"另一人","state":"blocked","reason":"unverified"}]}`},
		{"viewer", 33, `{"source":"live","productId":"demo","developmentProject":{"id":"development","name":"研发空间"},"repository":{"id":"repository","name":"示例仓库"},"canDevelop":false,"defaultMachineId":null,"machines":[]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			upstream, resolve := setup(t, tc.user, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				serveFixture(w, r)
			})
			handler := NewHandler(resolve, projectScope, upstream)
			for range 2 {
				resp := perform(t, handler, contextPath+"?projectId=other&userId=22&repositoryId=invalid&source=demo", http.StatusOK)
				if resp.Body.String() != tc.want {
					t.Fatalf("unexpected public projection: %s", resp.Body)
				}
			}
			wantCalls := int32(6)
			if tc.user == 33 {
				wantCalls = 4
			}
			if got := calls.Load(); got != wantCalls {
				t.Fatalf("native reads = %d, want %d", got, wantCalls)
			}
		})
	}
}

func TestDevelopmentContextStopsBeforeNativeReads(t *testing.T) {
	upstream, resolve := setup(t, 11, func(w http.ResponseWriter, r *http.Request) {
		t.Error("unexpected native read")
		w.WriteHeader(http.StatusInternalServerError)
	})
	noIdentity := func(*http.Request) (Caller, error) { return Caller{}, nil }
	noNativeSession := func(*http.Request) (Caller, error) { return Caller{UserID: 11}, nil }
	expired := func(*http.Request) (Caller, error) { return Caller{}, ErrAuthenticationRequired }
	failed := func(*http.Request) (Caller, error) { return Caller{}, errors.New("private auth failure") }
	unconfigured := func(context.Context, int64, string) (ProductScope, error) { return ProductScope{}, nil }
	badReference := func(context.Context, int64, string) (ProductScope, error) {
		return ProductScope{ProjectID: ".."}, nil
	}
	cases := []struct {
		name    string
		resolve ResolveCaller
		scope   LookupProduct
		path    string
		status  int
		code    string
	}{
		{"unwired", nil, projectScope, contextPath, 503, "catalog_unavailable"},
		{"guest or caller headers only", noIdentity, projectScope, contextPath, 401, "authentication_required"},
		{"known user without native session", noNativeSession, projectScope, contextPath, 401, "authentication_required"},
		{"expired session or invalid Task delegation", expired, projectScope, contextPath, 401, "authentication_required"},
		{"auth dependency error", failed, projectScope, contextPath, 503, "catalog_unavailable"},
		{"hidden product", resolve, projectScope, "/api/catalog/v1/products/hidden/development-context", 404, "product_not_found"},
		{"missing project link", resolve, unconfigured, contextPath, 409, "development_project_unconfigured"},
		{"invalid project path", resolve, badReference, contextPath, 409, "development_binding_invalid"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expectCode(t, NewHandler(tc.resolve, tc.scope, upstream), tc.path, tc.status, tc.code)
		})
	}
}

func TestDevelopmentContextHandlesNativeFailures(t *testing.T) {
	cases := []struct {
		name       string
		nativePath string
		nativeCode int
		body       string
		status     int
		code       string
	}{
		{"expired upstream", "/api/projects/development", 401, "private token error", 401, "authentication_required"},
		{"denied upstream", "/api/projects/development", 403, "private project error", 404, "product_not_found"},
		{"removed project", "/api/projects/development", 404, "", 409, "development_binding_invalid"},
		{"archived project", "/api/projects/development", 200, `{"id":"development","name":"old","archivedAt":"2026-01-01T00:00:00Z"}`, 409, "development_binding_invalid"},
		{"denied repo after visible project", "/api/repositories/repository", 403, "private repo name", 409, "development_binding_invalid"},
		{"expired upstream repo", "/api/repositories/repository", 401, "", 401, "authentication_required"},
		{"removed repo", "/api/repositories/repository", 404, "private repo URL", 409, "development_binding_invalid"},
		{"cross-project repo", "/api/repositories/repository", 200, `{"id":"repository","name":"another","projectId":"another"}`, 409, "development_binding_invalid"},
		{"bad repo response", "/api/repositories/repository", 200, `{"id":"unexpected","name":"another","projectId":"development"}`, 503, "catalog_unavailable"},
		{"runner route absent", "/api/runners", 404, "", 503, "catalog_unavailable"},
		{"redirect refused", "/api/runners", 302, "", 503, "catalog_unavailable"},
		{"bad runner list", "/api/runners", 200, "null", 503, "catalog_unavailable"},
		{"duplicate runner record", "/api/runners", 200, `[{"id":"same","name":"one"},{"id":"same","name":"two"}]`, 503, "catalog_unavailable"},
		{"upstream unavailable", "/api/runners", 500, "private native details", 503, "catalog_unavailable"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			upstream, resolve := setup(t, 11, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/runners" && tc.nativePath != "/api/runners" {
					t.Error("read runners after a development reference failed")
				}
				if r.URL.Path == "/redirect-target" {
					t.Error("unexpected redirect follow")
				}
				if r.URL.Path != tc.nativePath {
					serveFixture(w, r)
					return
				}
				if tc.nativeCode == http.StatusFound {
					w.Header().Set("Location", "/redirect-target")
				}
				w.WriteHeader(tc.nativeCode)
				_, _ = w.Write([]byte(tc.body))
			})
			expectCode(t, NewHandler(resolve, projectScope, upstream), contextPath, tc.status, tc.code)
		})
	}
}

func TestDevelopmentContextDistinguishesEmptyListAndMissingRepo(t *testing.T) {
	upstream, resolve := setup(t, 11, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/runners" {
			_, _ = w.Write([]byte("[]"))
			return
		}
		serveFixture(w, r)
	})
	resp := perform(t, NewHandler(resolve, projectScope, upstream), contextPath, 200)
	var data developmentContext
	if err := json.Unmarshal(resp.Body.Bytes(), &data); err != nil ||
		data.Machines == nil || len(data.Machines) > 0 || data.DefaultMachineID != nil {
		t.Fatalf("wanted empty array and null default: %s", resp.Body)
	}

	missingRepo := func(context.Context, int64, string) (ProductScope, error) {
		return ProductScope{ProjectID: "development"}, nil
	}
	expectCode(t, NewHandler(resolve, missingRepo, upstream), contextPath, 409, "repository_unconfigured")
}

func TestDevelopmentContextBoundsUpstreamWait(t *testing.T) {
	upstream, resolve := setup(t, 11, func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	})
	upstream.timeout = 20 * time.Millisecond
	expectCode(t, NewHandler(resolve, projectScope, upstream), contextPath, 503, "catalog_unavailable")
}

func expectCode(t *testing.T, handler http.Handler, path string, status int, code string) {
	t.Helper()
	resp := perform(t, handler, path, status)
	if want := `{"code":"` + code + `"}`; resp.Body.String() != want {
		t.Fatalf("response %s, wanted %s", resp.Body, want)
	}
}
