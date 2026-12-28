package catalog

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

const readScopePath = "/internal/catalog/v1/products/demo/read-scope"

func TestReadScopeDoesNotRequireDevelopmentResources(t *testing.T) {
	for _, tc := range []struct {
		name       string
		user       int64
		unbindRepo bool
		fullStatus int
		fullCode   string
	}{
		{"viewer with unbound repository", 33, true, 409, "repository_unconfigured"},
		{"writer with unavailable runners", 11, false, 503, "catalog_unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var projectReads, otherReads atomic.Int32
			upstream, resolve := setup(t, tc.user, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.RequestURI() == "/api/projects/development" {
					projectReads.Add(1)
				} else {
					otherReads.Add(1)
				}
				if r.URL.Path == "/api/runners" {
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				}
				serveFixture(w, r)
			})
			lookup := func(ctx context.Context, id int64, productID string) (ProductScope, error) {
				if id != tc.user || productID != "demo" {
					t.Fatalf("lookup got user %d and product %q", id, productID)
				}
				scope, err := projectScope(ctx, id, productID)
				if tc.unbindRepo {
					scope.RepositoryID = ""
				}
				return scope, err
			}

			handler := NewReadScopeHandler(resolve, lookup, upstream)
			resp := perform(t, handler, readScopePath+"?productId=other&projectId=other&userId=22", 200)
			if got, want := resp.Body.String(), `{"productId":"demo","developmentProjectId":"development"}`; got != want {
				t.Fatalf("read-scope body = %s, want %s", got, want)
			}
			if projectReads.Load() != 1 || otherReads.Load() != 0 {
				t.Fatalf("read-scope native calls: project %d, other %d", projectReads.Load(), otherReads.Load())
			}

			expectCode(t, NewHandler(resolve, lookup, upstream), contextPath, tc.fullStatus, tc.fullCode)
		})
	}
}

func TestReadScopeRequiresProductAndNativeProjectReadAccess(t *testing.T) {
	for _, tc := range []struct {
		name         string
		delegation   error
		lookupError  error
		unbound      bool
		nativeStatus int
		nativeBody   string
		status       int
		code         string
	}{
		{name: "delegation rejected", delegation: ErrAuthenticationRequired, status: 401, code: "authentication_required"},
		{name: "native session expired", nativeStatus: 401, status: 401, code: "authentication_required"},
		{name: "product invisible", lookupError: ErrProductNotFound, status: 404, code: "product_not_found"},
		{name: "project read access revoked", nativeStatus: 403, status: 404, code: "product_not_found"},
		{name: "no development project configured", unbound: true, status: 409, code: "development_project_unconfigured"},
		{name: "native project missing", nativeStatus: 404, status: 409, code: "development_binding_invalid"},
		{name: "native project archived", nativeStatus: 200, nativeBody: `{"id":"development","name":"研发","archivedAt":"2026-01-01T00:00:00Z"}`, status: 409, code: "development_binding_invalid"},
		{name: "lookup unavailable", lookupError: errors.New("unavailable"), status: 503, code: "catalog_unavailable"},
		{name: "project service unavailable", nativeStatus: 500, status: 503, code: "catalog_unavailable"},
		{name: "project ID not verified", nativeStatus: 200, nativeBody: `{"id":"different","name":"研发"}`, status: 503, code: "catalog_unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var reads atomic.Int32
			upstream, resolve := setup(t, 11, func(w http.ResponseWriter, r *http.Request) {
				reads.Add(1)
				if tc.nativeStatus == 0 || r.URL.RequestURI() != "/api/projects/development" {
					t.Error("unexpected native read")
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				w.WriteHeader(tc.nativeStatus)
				fmt.Fprint(w, tc.nativeBody)
			})
			if tc.delegation != nil {
				resolve = func(*http.Request) (Caller, error) { return Caller{}, tc.delegation }
			}
			lookup := func(ctx context.Context, userID int64, productID string) (ProductScope, error) {
				if tc.delegation != nil {
					t.Error("lookup after rejected delegation")
				}
				if tc.lookupError != nil {
					return ProductScope{}, tc.lookupError
				}
				if tc.unbound {
					return ProductScope{}, nil
				}
				return projectScope(ctx, userID, productID)
			}
			expectCode(t, NewReadScopeHandler(resolve, lookup, upstream), readScopePath, tc.status, tc.code)
			var wantReads int32
			if tc.nativeStatus != 0 {
				wantReads = 1
			}
			if reads.Load() != wantReads {
				t.Errorf("native project reads = %d, want %d", reads.Load(), wantReads)
			}
		})
	}
}

func TestReadScopeHasSeparateInternalMount(t *testing.T) {
	upstream, resolve := setup(t, 11, func(w http.ResponseWriter, r *http.Request) {
		t.Error("unmounted route reached the native origin")
		w.WriteHeader(http.StatusInternalServerError)
	})
	demo, err := NewDemoHandler(resolve, projectScope, DemoFixture{
		ProductID: "demo", ProjectID: "development", ProjectName: "研发",
		RepositoryID: "repository", RepositoryName: "仓库",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		handler http.Handler
		path    string
	}{
		{NewHandler(resolve, projectScope, upstream), readScopePath},
		{NewBrowserHandler(projectScope, upstream), readScopePath},
		{demo, readScopePath},
		{NewReadScopeHandler(resolve, projectScope, upstream), contextPath},
	} {
		resp := httptest.NewRecorder()
		tc.handler.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if resp.Code != http.StatusNotFound {
			t.Errorf("unexpected response for unmounted route %s: %d", tc.path, resp.Code)
		}
	}
}
