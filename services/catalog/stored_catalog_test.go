package catalog

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

type memoryCatalog struct {
	rows         []productRecord
	ids          map[int64][]string
	defaults     map[int64]string
	bindingError error
}

func (s *memoryCatalog) products(context.Context) ([]productRecord, error) { return s.rows, nil }

func (s *memoryCatalog) product(_ context.Context, id string) (productRecord, error) {
	for _, row := range s.rows {
		if row.ID == id {
			return row, nil
		}
	}
	return productRecord{}, ErrProductNotFound
}

func (s *memoryCatalog) bindings(_ context.Context, id int64) ([]string, string, error) {
	return s.ids[id], s.defaults[id], s.bindingError
}

func (s *memoryCatalog) importProduct(_ context.Context, input ProductRegistration) error {
	s.rows = append(s.rows, productRecord{ID: input.ID, Name: input.Name, ProjectID: &input.ProjectID, RepositoryID: &input.RepositoryID})
	return nil
}

func (s *memoryCatalog) saveBinding(_ context.Context, id int64, runner string, setDefault bool) error {
	s.ids[id] = append(s.ids[id], runner)
	if setDefault {
		s.defaults[id] = runner
	}
	return nil
}

func browserProducts(t *testing.T, c *StoredCatalog, status int) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, productsRoute+"?scope=all", nil)
	req.AddCookie(&http.Cookie{Name: authCookieName, Value: firstSession})
	resp := httptest.NewRecorder()
	c.BrowserHandler().ServeHTTP(resp, req)
	if resp.Code != status || resp.Header().Get("Cache-Control") != "no-store" || resp.Header().Get("Set-Cookie") != "" {
		t.Fatalf("public list status %d, body %s", resp.Code, resp.Body)
	}
	return resp.Body.String()
}

func TestStoredProductsRequireCompleteNativeVisibility(t *testing.T) {
	active, hidden, archived := "development", "hidden", "archived"
	store := &memoryCatalog{rows: []productRecord{
		{ID: "archive", Name: "旧产品", ProjectID: &archived},
		{ID: "demo", Name: "验证产品", ProjectID: &active},
		{ID: "hidden", Name: "不可见", ProjectID: &hidden},
		{ID: "unlinked", Name: "草稿"},
	}}
	for _, tc := range []struct {
		name, body string
		status     int
		header     string
		want       string
	}{
		{"complete", `[{"id":"development","name":"原生项目"},{"id":"archived","name":"已归档","archivedAt":"2026-01-01T00:00:00Z"}]`, 200, "", `{"products":[{"id":"demo","name":"验证产品"}],"actorId":"9007199254740993"}`},
		{"empty", "[]", 200, "", `{"products":[],"actorId":"9007199254740993"}`},
		{"null", "null", 503, "", ""},
		{"paginated array", `[{"id":"development","name":"研发"}]`, 503, "Link", ""},
		{"partial HTTP response", "[]", 503, "", ""},
		{"restricted summary", `[{"id":"development","name":"研发","restricted":true}]`, 503, "", ""},
		{"duplicate project", `[{"id":"development","name":"研发"},{"id":"development","name":"研发"}]`, 503, "", ""},
		{"bad record after valid project", `[{"id":"development","name":"研发"},{}]`, 503, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			origin := browserNative(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.RequestURI() {
				case currentSessionPath:
					_, _ = w.Write([]byte(`{"authRequired":true,"user":{"id":9007199254740993,"isGuest":false}}`))
				case "/api/projects":
					if tc.header != "" {
						w.Header().Set(tc.header, `</more>; rel="next"`)
					}
					if tc.name == "partial HTTP response" {
						w.WriteHeader(http.StatusPartialContent)
					}
					_, _ = w.Write([]byte(tc.body))
				default:
					t.Error("list used an unexpected native endpoint")
				}
			})
			want := tc.want
			if tc.status == 503 {
				want = `{"code":"catalog_unavailable"}`
			}
			if got := browserProducts(t, &StoredCatalog{store: store, upstream: origin}, tc.status); got != want {
				t.Fatalf("list = %s, want %s", got, want)
			}
		})
	}
}

func TestStoredCatalogQueriesUseBindingsAndIndependentReadScope(t *testing.T) {
	project, repository, missing := "development", "repository", "missing"
	store := &memoryCatalog{
		rows: []productRecord{
			{ID: "demo", ProjectID: &project, RepositoryID: &repository},
			{ID: "no-repo", ProjectID: &project},
			{ID: "missing", ProjectID: &missing},
		},
		ids: map[int64][]string{
			11: {"unverified", "other", "offline"},
			22: {"unverified", "other"},
		},
		defaults: map[int64]string{11: "unverified", 22: "unverified"},
	}
	var projectReads, resourceReads atomic.Int32
	upstream := browserNative(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case currentSessionPath:
			cookie, _ := r.Cookie(authCookieName)
			if cookie.Value == secondSession {
				writeBrowserIdentity(w, 22)
			} else {
				writeBrowserIdentity(w, 11)
			}
			return
		case "/api/projects/development":
			projectReads.Add(1)
		case "/api/projects/missing":
			w.WriteHeader(http.StatusNotFound)
			return
		default:
			resourceReads.Add(1)
		}
		serveFixture(w, r)
	})
	c := &StoredCatalog{store: store, upstream: upstream}
	for _, tc := range []struct{ session, machines, defaultID string }{
		{firstSession, `[{"id":"offline","name":"离线机","state":"blocked","reason":"offline"},{"id":"unverified","name":"待核验","state":"blocked","reason":"unverified"}]`, `"unverified"`},
		{secondSession, `[{"id":"other","name":"另一人","state":"blocked","reason":"unverified"}]`, "null"},
	} {
		body := browserRequest(t, c.BrowserHandler(), "agentflow_user="+tc.session, 200).Body.String()
		if !strings.Contains(body, `"source":"live"`) || !strings.HasSuffix(body, `"defaultMachineId":`+tc.defaultID+`,"machines":`+tc.machines+"}") {
			t.Fatalf("unexpected machine projection: %s", body)
		}
	}
	if projectReads.Load() != 2 || resourceReads.Load() != 4 {
		t.Fatalf("development queries: project %d resources %d", projectReads.Load(), resourceReads.Load())
	}

	store.bindingError = errors.New("binding storage unavailable")
	resolve := func(*http.Request) (Caller, error) {
		return Caller{UserID: 11, LoopForgeSession: firstSession}, nil
	}
	internal := c.ReadScopeHandler(resolve)
	result := perform(t, internal, strings.Replace(readScopePath, "/demo/", "/no-repo/", 1), 200)
	if result.Body.String() != `{"productId":"no-repo","developmentProjectId":"development"}` || resourceReads.Load() != 4 {
		t.Fatalf("read scope depended on development resources: %s", result.Body)
	}
	expectCode(t, internal, strings.Replace(readScopePath, "/demo/", "/missing/", 1), 404, "product_not_found")
	resp := httptest.NewRecorder()
	c.BrowserHandler().ServeHTTP(resp, httptest.NewRequest(http.MethodGet, readScopePath, nil))
	if resp.Code != http.StatusNotFound {
		t.Fatalf("internal scope mounted on browser ingress: %d", resp.Code)
	}
}

func TestStoredCatalogProvisionRequiresExactApprovalAndNativeOwnership(t *testing.T) {
	var reads atomic.Int32
	upstream := browserNative(t, func(w http.ResponseWriter, r *http.Request) {
		reads.Add(1)
		switch r.URL.RequestURI() {
		case "/api/runners?mine=1":
			_, _ = w.Write([]byte(runnersJSON))
		case "/api/repositories/foreign":
			_, _ = w.Write([]byte(`{"id":"foreign","name":"其他仓库","projectId":"other"}`))
		default:
			serveFixture(w, r)
		}
	})
	store := &memoryCatalog{ids: make(map[int64][]string), defaults: make(map[int64]string)}
	c := &StoredCatalog{store: store, upstream: upstream}
	user := Caller{UserID: 11, LoopForgeSession: firstSession}
	ctx := t.Context()
	input := ProductRegistration{ID: "demo", Name: "验证产品", ProjectID: "development", RepositoryID: "repository"}
	if err := c.ImportProduct(ctx, user, input, nil); !errors.Is(err, ErrApprovalRequired) {
		t.Fatalf("import without trusted authorization: %v", err)
	}
	deny := func(context.Context, int64, string) error { return ErrApprovalRequired }
	if err := c.SavePersonalBinding(ctx, user, "site", true, deny); !errors.Is(err, ErrApprovalRequired) || reads.Load() != 0 {
		t.Fatalf("development bound without enrollment proof: %v, reads %d", err, reads.Load())
	}
	approve := func(_ context.Context, id int64, approved ProductRegistration) error {
		if id != user.UserID || approved != input {
			t.Fatal("proof was not checked for the exact product and actor")
		}
		return nil
	}
	if err := c.ImportProduct(ctx, user, input, approve); err != nil {
		t.Fatal(err)
	}
	foreign := input
	foreign.RepositoryID = "foreign"
	if err := c.ImportProduct(ctx, user, foreign, func(context.Context, int64, ProductRegistration) error { return nil }); !errors.Is(err, errInvalidBinding) {
		t.Fatalf("cross-project repo imported: %v", err)
	}
	verify := func(_ context.Context, id int64, runner string) error {
		if id != user.UserID || (runner != "other" && runner != "offline") {
			t.Fatal("proof was not checked for the exact Runner and actor")
		}
		return nil
	}
	if err := c.SavePersonalBinding(ctx, user, "other", true, verify); !errors.Is(err, ErrApprovalRequired) {
		t.Fatalf("binding saved for another owner's machine: %v", err)
	}
	if err := c.SavePersonalBinding(ctx, user, "offline", true, verify); err != nil {
		t.Fatal(err)
	}
	if len(store.rows) != 1 || !slices.Equal(store.ids[11], []string{"offline"}) || store.defaults[11] != "offline" {
		t.Fatal("unexpected stored product, bindings or default")
	}
}
