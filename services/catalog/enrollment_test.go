package catalog

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

const (
	enrollmentPath       = "/api/catalog/v1/products/demo/enrollment"
	enrollmentOrigin     = "https://workbench.example.test"
	approvedConfirmation = `{"confirmed":true,"projectId":"development","repositoryId":"repository","runnerId":"unverified"}`
)

type enrollmentFixtureStore struct {
	memoryCatalog
	writes     int
	writeError error
}

func (s *enrollmentFixtureStore) enroll(ctx context.Context, userID int64, input ProductRegistration, runnerID string) error {
	s.writes++
	if s.writeError != nil {
		return s.writeError
	}
	row, err := s.product(ctx, input.ID)
	switch {
	case errors.Is(err, ErrProductNotFound):
		if err := s.importProduct(ctx, input); err != nil {
			return err
		}
	case err != nil:
		return err
	case !row.matches(input):
		return ErrProductImportConflict
	}
	if !slices.Contains(s.ids[userID], runnerID) {
		return s.saveBinding(ctx, userID, runnerID, true)
	}
	s.defaults[userID] = runnerID
	return nil
}

func newEnrollmentFixture(t *testing.T, override func(http.ResponseWriter, *http.Request) bool) (*StoredCatalog, *enrollmentFixtureStore, EnrollmentApproval, *atomic.Int32) {
	t.Helper()
	var nativeReads atomic.Int32
	origin := browserNative(t, func(w http.ResponseWriter, r *http.Request) {
		nativeReads.Add(1)
		if override != nil && override(w, r) {
			return
		}
		switch r.URL.RequestURI() {
		case currentSessionPath:
			cookie, _ := r.Cookie(authCookieName)
			if cookie.Value == firstSession {
				writeBrowserIdentity(w, 11)
			} else {
				writeBrowserIdentity(w, 22)
			}
		case "/api/runners?mine=1":
			fmt.Fprint(w, runnersJSON)
		default:
			serveFixture(w, r)
		}
	})
	store := &enrollmentFixtureStore{memoryCatalog: memoryCatalog{
		ids: make(map[int64][]string), defaults: make(map[int64]string),
	}}
	approval := EnrollmentApproval{
		UserID: 11, Product: ProductRegistration{ID: "demo", Name: "试验产品", ProjectID: "development", RepositoryID: "repository"},
		RunnerID: "unverified", Origin: enrollmentOrigin,
	}
	return &StoredCatalog{store: store, upstream: origin}, store, approval, &nativeReads
}

func mountEnrollment(t *testing.T, c *StoredCatalog, approval EnrollmentApproval) http.Handler {
	t.Helper()
	h, err := c.EnrollmentHandler(approval)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func enrollRequest(t *testing.T, h http.Handler, method, path, origin, session, text, fetchSite string, status int) string {
	t.Helper()
	req := httptest.NewRequest(method, enrollmentOrigin+path, strings.NewReader(text))
	req.Header.Set("X-User-Id", "11")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if fetchSite != "" {
		req.Header.Set("Sec-Fetch-Site", fetchSite)
	}
	if session != "" {
		req.AddCookie(&http.Cookie{Name: authCookieName, Value: session})
	}
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != status || res.Header().Get("Cache-Control") != "no-store" ||
		res.Header().Get("Set-Cookie") != "" || res.Header().Get("Location") != "" ||
		strings.Contains(res.Body.String(), privateMarker) {
		t.Fatalf("enrollment returned %d with headers %v and body %s", res.Code, res.Header(), res.Body)
	}
	return res.Body.String()
}

func TestEnrollmentPreviewThenRepeatedConfirmation(t *testing.T) {
	c, store, approval, _ := newEnrollmentFixture(t, nil)
	h := mountEnrollment(t, c, approval)

	body := enrollRequest(t, h, http.MethodGet, enrollmentPath, "", firstSession, "", "", 200)
	if body != `{"product":{"id":"demo","name":"试验产品"},"developmentProject":{"id":"development","name":"研发空间"},"repository":{"id":"repository","name":"示例仓库"},"machine":{"id":"unverified","name":"待核验"}}` {
		t.Fatalf("unexpected preview: %s", body)
	}
	if store.writes != 0 {
		t.Fatal("preview wrote enrollment data")
	}

	for range 2 {
		body = enrollRequest(t, h, http.MethodPost, enrollmentPath, enrollmentOrigin, firstSession, approvedConfirmation, "same-origin", 200)
		if body != `{"productId":"demo","defaultMachineId":"unverified"}` {
			t.Fatalf("unexpected confirmation: %s", body)
		}
	}
	if len(store.rows) != 1 || !slices.Equal(store.ids[11], []string{"unverified"}) || store.defaults[11] != "unverified" {
		t.Fatal("repeated confirmation did not retain a single product, binding and default")
	}

	scope := browserRequest(t, c.BrowserHandler(), "agentflow_user="+firstSession, 200)
	if !strings.Contains(scope.Body.String(), `"defaultMachineId":"unverified"`) ||
		!strings.Contains(scope.Body.String(), `"state":"blocked","reason":"unverified"`) {
		t.Fatalf("enrollment changed readiness or failed to set the default: %s", scope.Body)
	}
}

func TestEnrollmentRejectsUnconfirmedOrUntrustedRequests(t *testing.T) {
	for _, tc := range []struct {
		name, origin, session, body, site, code string
		status, nativeReads                     int
	}{
		{"missing origin", "", firstSession, approvedConfirmation, "", "origin_forbidden", 403, 0},
		{"foreign origin", "https://other.example.test", firstSession, approvedConfirmation, "", "origin_forbidden", 403, 0},
		{"cross-site metadata", enrollmentOrigin, firstSession, approvedConfirmation, "cross-site", "origin_forbidden", 403, 0},
		{"missing session", enrollmentOrigin, "", approvedConfirmation, "", "authentication_required", 401, 0},
		{"wrong user despite self-reported ID", enrollmentOrigin, secondSession, approvedConfirmation, "", "enrollment_forbidden", 403, 1},
		{"not confirmed", enrollmentOrigin, firstSession, `{"confirmed":false}`, "", "invalid_enrollment_confirmation", 400, 1},
		{"unexpected identity field", enrollmentOrigin, firstSession, `{"confirmed":true,"userId":11}`, "", "invalid_enrollment_confirmation", 400, 1},
		{"stale machine confirmation", enrollmentOrigin, firstSession, strings.ReplaceAll(approvedConfirmation, "unverified", "offline"), "", "enrollment_conflict", 409, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, store, approval, reads := newEnrollmentFixture(t, nil)
			body := enrollRequest(t, mountEnrollment(t, c, approval), http.MethodPost, enrollmentPath,
				tc.origin, tc.session, tc.body, tc.site, tc.status)
			if body != `{"code":"`+tc.code+`"}` || store.writes != 0 || reads.Load() != int32(tc.nativeReads) {
				t.Fatalf("rejection = %s, writes %d, upstream reads %d", body, store.writes, reads.Load())
			}
		})
	}
}

func TestEnrollmentRevalidatesResourcesBeforeAnyWrite(t *testing.T) {
	for _, tc := range []struct {
		name, path, body, code string
		nativeStatus, status   int
	}{
		{"project read revoked", "/api/projects/development", "", "product_not_found", 403, 404},
		{"read-only membership", "/api/projects/development", `{"id":"development","name":"研发","ownerId":22,"members":[{"userId":11,"role":"viewer"}]}`, "enrollment_forbidden", 200, 403},
		{"repository belongs elsewhere", "/api/repositories/repository", `{"id":"repository","name":"仓库","projectId":"old-project"}`, "development_binding_invalid", 200, 409},
		{"runner no longer owned by actor", "/api/runners?mine=1", `[{"id":"unverified","name":"待核验","ownerUserId":22,"status":"online"}]`, "enrollment_forbidden", 200, 403},
		{"ownership source unavailable", "/api/runners?mine=1", "native error", "catalog_unavailable", 503, 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var changed atomic.Bool
			c, store, approval, _ := newEnrollmentFixture(t, func(w http.ResponseWriter, r *http.Request) bool {
				if !changed.Load() || r.URL.RequestURI() != tc.path {
					return false
				}
				w.WriteHeader(tc.nativeStatus)
				fmt.Fprint(w, tc.body)
				return true
			})
			h := mountEnrollment(t, c, approval)
			enrollRequest(t, h, http.MethodGet, enrollmentPath, "", firstSession, "", "", 200)
			changed.Store(true)
			body := enrollRequest(t, h, http.MethodPost, enrollmentPath, enrollmentOrigin, firstSession, approvedConfirmation, "", tc.status)
			if body != `{"code":"`+tc.code+`"}` || store.writes != 0 {
				t.Fatalf("post-revalidation response = %s, writes %d", body, store.writes)
			}
		})
	}
}

func TestEnrollmentReportsFailedWriteWithoutSuccess(t *testing.T) {
	c, store, approval, _ := newEnrollmentFixture(t, nil)
	store.writeError = errors.New("database transaction failed")
	body := enrollRequest(t, mountEnrollment(t, c, approval), http.MethodPost, enrollmentPath,
		enrollmentOrigin, firstSession, approvedConfirmation, "", 503)
	if body != `{"code":"catalog_unavailable"}` || store.writes != 1 || len(store.rows) != 0 || len(store.defaults) != 0 {
		t.Fatalf("failed transaction response = %s, writes %d", body, store.writes)
	}
}

func TestEnrollmentDoesNotReplaceExistingProductOrMountOnReadHost(t *testing.T) {
	c, store, approval, _ := newEnrollmentFixture(t, nil)
	store.rows = []productRecord{{ID: "demo", Name: "既有产品草稿"}}
	body := enrollRequest(t, mountEnrollment(t, c, approval), http.MethodPost, enrollmentPath,
		enrollmentOrigin, firstSession, approvedConfirmation, "", 409)
	if body != `{"code":"enrollment_conflict"}` || store.writes != 0 || store.rows[0].Name != "既有产品草稿" {
		t.Fatalf("existing product conflict = %s, writes %d", body, store.writes)
	}
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		response := httptest.NewRecorder()
		c.BrowserHandler().ServeHTTP(response, httptest.NewRequest(method, enrollmentPath, nil))
		if response.Code != 404 {
			t.Fatalf("read-only host exposed enrollment: %s %d", method, response.Code)
		}
	}

	approval.UserID = 0
	if _, err := c.EnrollmentHandler(approval); !errors.Is(err, ErrApprovalRequired) {
		t.Fatal("handler mounted without exact approved actor")
	}
}
