package task

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestBrowserHostUsesOriginalUserAndTrustedCatalogTransport(t *testing.T) {
	var nativeReads atomic.Int32
	var catalogReads atomic.Int32
	native := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie := fixtureDelegation(t, r)
		switch r.URL.Path {
		case "/api/auth/current":
			id := map[string]int{"alice-cookie": 11, "bob-cookie": 22, "denied-cookie": 33}[cookie]
			fmt.Fprintf(w, `{"authRequired":true,"user":{"id":%d,"isGuest":false}}`, id)
		case "/api/runs/original-run":
			nativeReads.Add(1)
			if cookie != "alice-cookie" {
				t.Error("original run read with another user's delegation")
			}
			fmt.Fprint(w, `{"id":"original-run","workflowId":"fixture","workflowSnapshot":{"version":2},"status":"waiting","revision":1,"repository":{"repositoryId":"repo"},"executionContext":{"projectId":"project","issueId":"issue","taskId":"original-native-task","issueRunnerId":"dev","executionRunnerId":"dev","responsibleUserId":11}}`)
		default:
			t.Errorf("unexpected LoopForge call: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(native.Close)

	catalog := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		catalogReads.Add(1)
		if r.TLS == nil || len(r.TLS.VerifiedChains) == 0 || r.TLS.PeerCertificates[0].SerialNumber.Int64() != 11 {
			t.Error("Catalog received request outside the verified Task transport")
		}
		if fixtureDelegation(t, r) == "denied-cookie" {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"code":"product_not_found"}`)
			return
		}
		switch r.URL.Path {
		case "/internal/catalog/v1/products/product-a/read-scope":
			fmt.Fprint(w, `{"productId":"product-a","developmentProjectId":"project"}`)
		case "/api/catalog/v1/products/product-a/development-context":
			fmt.Fprint(w, `{"source":"live","productId":"product-a","developmentProject":{"id":"project"},"repository":{"id":"repo"},"canDevelop":true,"defaultMachineId":"dev","machines":[{"id":"dev","state":"selectable"}]}`)
		default:
			t.Errorf("unexpected Catalog path: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	clientCert, clientRoots := fixtureClientCertificate(t)
	catalog.TLS = &tls.Config{ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: clientRoots}
	catalog.Config.ErrorLog = log.New(io.Discard, "", 0)
	catalog.StartTLS()
	t.Cleanup(catalog.Close)

	store := &testStore{rows: map[string]record{"old": {
		ID: "old", Actor: "11", ProductID: "product-a", Key: "existing-key", Revision: 1,
		Data: data{
			Request: Input{Description: "既有需求", MaintenanceLine: "0.1.0"},
			Status:  "running", Phase: "run_linked",
			Scope:   Selection{ProjectID: "project", RepositoryID: "repo", MachineID: "dev"},
			Plan:    ReadOnlyPlan{WorkflowID: "fixture", WorkflowVersion: 2, NativeUserID: 11},
			IssueID: "issue", NativeTaskID: "original-native-task", RunID: "original-run",
		},
	}}}
	trusted := catalog.Client().Transport.(*http.Transport).Clone()
	t.Cleanup(trusted.CloseIdleConnections)
	trusted.TLSClientConfig.Certificates = []tls.Certificate{clientCert}
	cfg := BrowserHostConfig{CatalogOrigin: catalog.URL, LoopForgeOrigin: native.URL, CatalogTransport: trusted}
	app := startBrowserFixture(t, store, cfg)

	res := browserFixtureRequest(t, app, "GET", taskURL("old"), "alice-cookie", "", "", "")
	original := readView(t, res, http.StatusOK)
	if original.ID != "old" || original.Status != "waiting" || original.LastCheckedAt == nil || nativeReads.Load() != 1 {
		t.Fatalf("did not refresh the original execution: %+v", original)
	}
	res = browserFixtureRequest(t, app, "POST", submission, "alice-cookie", "existing-key", recoverBody, app.URL)
	if recovered := readView(t, res, http.StatusOK); recovered.ID != original.ID {
		t.Fatalf("recovery returned a different task: %+v", recovered)
	}
	before := catalogReads.Load()
	for _, body := range []string{recoverBody, continueBody} {
		res = browserFixtureRequest(t, app, "POST", submission, "bob-cookie", "existing-key", body, app.URL)
		requireBrowserError(t, res, http.StatusNotFound, "task_not_found")
	}
	if catalogReads.Load() != before {
		t.Fatal("foreign recovery reached Catalog")
	}
	res = browserFixtureRequest(t, app, "GET", taskURL("old"), "denied-cookie", "", "", "")
	requireBrowserError(t, res, http.StatusNotFound, "task_not_found")

	res = browserFixtureRequest(t, app, "POST", submission, "alice-cookie", "new-key", sample, app.URL)
	created := readView(t, res, http.StatusCreated)
	if created.Status != "blocked" || created.Blocker != "release_lock_required" || created.ID == "" {
		t.Fatalf("unverified execution was not left blocked: %+v", created)
	}
	res = browserFixtureRequest(t, app, "POST", submission, "alice-cookie", "new-key", sample, app.URL)
	if repeat := readView(t, res, http.StatusOK); repeat.ID != created.ID {
		t.Fatalf("duplicate submission changed identity: %+v", repeat)
	}

	// The otherwise identical client without a service certificate cannot
	// reach the Catalog handler or read the already stored task.
	cfg.CatalogTransport = catalog.Client().Transport
	untrustedApp := startBrowserFixture(t, store, cfg)
	before = catalogReads.Load()
	res = browserFixtureRequest(t, untrustedApp, "GET", taskURL("old"), "alice-cookie", "", "", "")
	requireBrowserError(t, res, http.StatusServiceUnavailable, "catalog_unavailable")
	if catalogReads.Load() != before || nativeReads.Load() != 1 {
		t.Fatal("untrusted call reached Catalog or attempted a native refresh")
	}
	if saved, err := store.findSubmission(context.Background(), "11", "product-a", "new-key"); err != nil ||
		saved.ID != created.ID || saved.Data.Phase != "" || len(store.rows) != 2 {
		t.Fatalf("unexpected task count or persisted execution: %v, %+v", err, saved)
	}
}

func TestBrowserHostStopsInvalidSessionsAndUnexposedRoutes(t *testing.T) {
	var calls atomic.Int32
	native := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/api/auth/current" {
			t.Errorf("unexpected dependency request: %s", r.URL.Path)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		switch fixtureDelegation(t, r) {
		case "guest":
			fmt.Fprint(w, `{"authRequired":true,"user":{"id":0,"isGuest":true}}`)
		case "disabled":
			fmt.Fprint(w, `{"authRequired":true,"accountDisabled":true,"user":{"id":11,"isGuest":false}}`)
		case "expired":
			w.WriteHeader(http.StatusUnauthorized)
		case "auth-off":
			fmt.Fprint(w, `{"authRequired":false,"user":{"id":11,"isGuest":false}}`)
		case "malformed":
			fmt.Fprint(w, `{"authRequired":true,"user":{"id":11}}`)
		case "redirect":
			http.Redirect(w, r, "/do-not-follow", http.StatusFound)
		default:
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	t.Cleanup(native.Close)
	store := &testStore{rows: map[string]record{}}
	app := startBrowserFixture(t, store, BrowserHostConfig{CatalogOrigin: native.URL, LoopForgeOrigin: native.URL})

	for _, tc := range []struct{ method, path string }{
		{"GET", "/api/auth/current"}, {"POST", "/api/auth/password"},
		{"GET", "/internal/catalog/v1/products/product-a/read-scope"},
		{"GET", "/api/catalog/v1/products"}, {"HEAD", taskURL("old")},
	} {
		if res := browserFixtureRequest(t, app, tc.method, tc.path, "guest", "", "", ""); res.Code != http.StatusNotFound {
			t.Fatalf("unexposed route %s %s returned %d", tc.method, tc.path, res.Code)
		}
	}
	res := browserFixtureRequest(t, app, "POST", submission, "guest", "key", sample, "https://untrusted.invalid")
	requireBrowserError(t, res, http.StatusForbidden, "cross_origin_forbidden")
	for _, session := range []string{"", "duplicate; agentflow_user=second"} {
		res := browserFixtureRequest(t, app, "GET", taskURL("old"), session, "", "", "")
		requireBrowserError(t, res, http.StatusUnauthorized, "authentication_required")
	}
	if calls.Load() != 0 {
		t.Fatal("rejected request reached the native origin")
	}

	for _, tc := range []struct {
		cookie string
		status int
		code   string
	}{
		{"guest", 401, "authentication_required"},
		{"disabled", 401, "authentication_required"},
		{"expired", 401, "authentication_required"},
		{"auth-off", 503, "authentication_unavailable"},
		{"malformed", 503, "authentication_unavailable"},
		{"redirect", 503, "authentication_unavailable"},
		{"outage", 503, "authentication_unavailable"},
	} {
		res := browserFixtureRequest(t, app, "GET", taskURL("old"), tc.cookie, "", "", "")
		requireBrowserError(t, res, tc.status, tc.code)
	}
	if calls.Load() != 7 || len(store.rows) != 0 {
		t.Fatal("authentication failure wrote data or followed a redirect")
	}
}

func startBrowserFixture(t *testing.T, store storage, cfg BrowserHostConfig) *httptest.Server {
	t.Helper()
	handler, err := newBrowserHost(store, cfg)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func fixtureDelegation(t *testing.T, r *http.Request) string {
	t.Helper()
	cookies := r.Cookies()
	if r.Method != http.MethodGet || len(cookies) != 1 || cookies[0].Name != nativeSessionCookie ||
		r.Header.Get("Authorization") != "" || r.Header.Get("X-User-ID") != "" ||
		len(r.Header.Values(expectedActorHeader)) != 0 {
		t.Error("unexpected upstream method, cookie or caller headers")
		return ""
	}
	return cookies[0].Value
}

func browserFixtureRequest(t *testing.T, host *httptest.Server, method, path, cookie, key, body, origin string, expectedActor ...string) *httptest.ResponseRecorder {
	t.Helper()
	req, err := http.NewRequest(method, host.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if cookie != "" {
		req.Header.Set("Cookie", nativeSessionCookie+"="+cookie+"; unrelated=not-delegated")
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	for _, value := range expectedActor {
		req.Header.Add(expectedActorHeader, value)
	}
	req.Header.Set("Authorization", "Bearer ignored")
	req.Header.Set("X-User-ID", "11")
	resp, err := host.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	result := httptest.NewRecorder()
	result.Code = resp.StatusCode
	_, err = io.Copy(result.Body, resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range []string{"Set-Cookie", "Location"} {
		if resp.StatusCode != http.StatusCreated && resp.Header.Get(h) != "" {
			t.Fatalf("unexpected %s header for HTTP %d", h, resp.StatusCode)
		}
	}
	if resp.StatusCode != http.StatusNotFound && resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("non-cacheable response missing for HTTP %d", resp.StatusCode)
	}
	if strings.Contains(result.Body.String(), "-cookie") {
		t.Fatal("browser response exposed an upstream session")
	}
	return result
}

func requireBrowserError(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	var body map[string]string
	if response.Code != status || json.Unmarshal(response.Body.Bytes(), &body) != nil ||
		len(body) != 1 || body["code"] != code {
		t.Fatalf("HTTP %d %s, expected %d %s", response.Code, response.Body, status, code)
	}
}

func fixtureClientCertificate(t *testing.T) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(11),
		NotBefore:    now.Add(-time.Minute), NotAfter: now.Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true, IsCA: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, pub, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, roots
}
