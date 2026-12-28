package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"tiyloop/services/catalog"
)

func TestConfigureDefaultsToLoopbackAndRejectsInvalidSettings(t *testing.T) {
	env := map[string]string{
		"TIYLOOP_CATALOG_MYSQL_DSN":        "test:fixture-only@tcp(127.0.0.1:3306)/catalog",
		"TIYLOOP_CATALOG_LOOPFORGE_ORIGIN": "http://127.0.0.1:8090",
	}
	getenv := func(name string) string { return env[name] }
	settings, err := configure(getenv)
	if err != nil || settings.address != "127.0.0.1:8082" {
		t.Fatalf("listen default = %q, error = %v", settings.address, err)
	}
	for _, tc := range []struct{ name, value string }{
		{"TIYLOOP_CATALOG_READHOST_MODE", "invalid"},
		{"TIYLOOP_CATALOG_READHOST_MODE", "task-internal"},
		{"TIYLOOP_CATALOG_MYSQL_DSN", ""},
		{"TIYLOOP_CATALOG_MYSQL_DSN", "test:fixture-only@tcp(127.0.0.1:3306)/"},
		{"TIYLOOP_CATALOG_MYSQL_DSN", "test:fixture-only@tcp(127.0.0.1:3306)/catalog?multiStatements=true"},
		{"TIYLOOP_CATALOG_MYSQL_DSN", "fixture-only"},
		{"TIYLOOP_CATALOG_LOOPFORGE_ORIGIN", "http://test:fixture-only@127.0.0.1:8090"},
	} {
		prior := env[tc.name]
		env[tc.name] = tc.value
		_, err := configure(getenv)
		env[tc.name] = prior
		if err == nil || strings.Contains(err.Error(), "fixture-only") {
			t.Fatalf("invalid %s accepted or exposed", tc.name)
		}
	}
}

func readHostNativeFixture(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	nativeReads := new(atomic.Int32)
	native := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nativeReads.Add(1)
		cookie, err := r.Cookie("agentflow_user")
		if r.Method != http.MethodGet || err != nil || len(r.Cookies()) != 1 ||
			r.Header.Get("Authorization") != "" || r.Header.Get("X-User-Id") != "" {
			t.Error("unexpected native request attributes")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		const project = `{"id":"dev","name":"研发","ownerId":11,"members":[{"userId":22,"role":"member"}]}`
		switch r.URL.RequestURI() {
		case "/api/auth/current":
			switch cookie.Value {
			case "first":
				fmt.Fprint(w, `{"authRequired":true,"user":{"id":11,"isGuest":false,"loginName":"private-fixture","email":"private-fixture"}}`)
			case "second":
				fmt.Fprint(w, `{"authRequired":true,"user":{"id":22,"isGuest":false}}`)
			case "guest":
				fmt.Fprint(w, `{"authRequired":true,"user":{"id":0,"isGuest":true}}`)
			case "revoked":
				w.WriteHeader(http.StatusUnauthorized)
			case "missing-id":
				fmt.Fprint(w, `{"authRequired":true,"user":{"isGuest":false}}`)
			case "zero-id":
				fmt.Fprint(w, `{"authRequired":true,"user":{"id":0,"isGuest":false}}`)
			case "negative-id":
				fmt.Fprint(w, `{"authRequired":true,"user":{"id":-11,"isGuest":false}}`)
			default:
				w.WriteHeader(http.StatusServiceUnavailable)
			}
		case "/api/projects":
			fmt.Fprint(w, "["+project+"]")
		case "/api/projects/dev":
			fmt.Fprint(w, project)
		case "/api/repositories/repo":
			fmt.Fprint(w, `{"id":"repo","name":"仓库","projectId":"dev"}`)
		case "/api/runners?mine=1":
			fmt.Fprint(w, `[{"id":"first-machine","name":"甲研发机","ownerUserId":11}]`)
		case "/api/runners?projectId=dev":
			fmt.Fprint(w, `[{"id":"first-machine","name":"甲研发机","ownerUserId":11,"status":"online","os":"windows","canUseInProject":true,"runtimes":[{"provider":"terminal","status":"online","capabilities":["windows-direct-v1"]},{"provider":"windows-desktop","status":"online"},{"provider":"codex","status":"online","authMode":"local","capabilities":["non_interactive"]}]},{"id":"second-machine","name":"乙研发机","ownerUserId":22,"status":"online","canUseInProject":true}]`)
		default:
			t.Errorf("unexpected native path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(native.Close)
	return native, nativeReads
}

func TestReadHostExposesOnlyCatalogBrowserQueries(t *testing.T) {
	native, nativeReads := readHostNativeFixture(t)
	upstream, err := catalog.NewLoopForge(native.URL)
	if err != nil {
		t.Fatal(err)
	}
	pool := sql.OpenDB(fixtureConnector{})
	defer pool.Close()
	handler, err := hostHandler(pool, config{upstream: upstream})
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	stopped := make(chan error, 1)
	go func() { stopped <- serve(ctx, listener, handler, nil) }()

	client := &http.Client{Timeout: 2 * time.Second}
	defer client.CloseIdleConnections()
	request := func(method, path, session string, want int) string {
		t.Helper()
		req, err := http.NewRequest(method, "http://"+listener.Addr().String()+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-User-Id", "22")
		req.Header.Set("Authorization", "Bearer ignored")
		if session != "" {
			req.AddCookie(&http.Cookie{Name: "agentflow_user", Value: session})
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != want {
			t.Fatalf("%s %s returned %d (%s), want %d", method, path, resp.StatusCode, data, want)
		}
		if want != http.StatusNotFound && resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("Catalog response cache policy is missing")
		}
		return string(data)
	}
	const listPath = "/api/catalog/v1/products"
	const contextPath = listPath + "/sample/development-context"
	for _, entry := range []struct{ method, path string }{
		{http.MethodPost, listPath},
		{http.MethodPut, contextPath},
		{http.MethodGet, enrollHostPath},
		{http.MethodPost, enrollHostPath},
		{http.MethodGet, "/internal/catalog/v1/products/sample/read-scope"},
		{http.MethodGet, "/api/auth/current"},
		{http.MethodPost, "/api/auth/password"},
		{http.MethodGet, "/api/runners"},
		{http.MethodGet, "/migrate"},
	} {
		request(entry.method, entry.path, "first", 404)
	}
	if body := request(http.MethodGet, listPath, "", 401); body != `{"code":"authentication_required"}` {
		t.Fatalf("missing session = %s", body)
	}
	if nativeReads.Load() != 0 {
		t.Fatal("an unmounted or unauthenticated route contacted the origin")
	}

	for _, tc := range []struct{ session, actorID string }{{"first", "11"}, {"second", "22"}, {"first", "11"}} {
		want := `{"products":[{"id":"sample","name":"验证产品"}],"actorId":"` + tc.actorID + `"}`
		if body := request(http.MethodGet, listPath, tc.session, 200); body != want {
			t.Fatalf("product list = %s, want %s", body, want)
		}
	}
	for _, tc := range []struct{ user, other string }{{"first", "second"}, {"second", "first"}} {
		body := request(http.MethodGet, contextPath, tc.user, 200)
		if !strings.Contains(body, `"defaultMachineId":"`+tc.user+`-machine"`) ||
			strings.Contains(body, tc.other+"-machine") || !strings.Contains(body, `"reason":"unverified"`) {
			t.Fatalf("unexpected personal scope: %s", body)
		}
	}
	for _, session := range []string{"guest", "revoked"} {
		if body := request(http.MethodGet, listPath, session, 401); body != `{"code":"authentication_required"}` {
			t.Fatalf("rejected session %s = %s", session, body)
		}
	}
	for _, session := range []string{"missing-id", "zero-id", "negative-id", "unavailable"} {
		if body := request(http.MethodGet, listPath, session, 503); body != `{"code":"catalog_unavailable"}` {
			t.Fatalf("unverifiable session %s = %s", session, body)
		}
	}

	cancel()
	select {
	case err := <-stopped:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(6 * time.Second):
		t.Fatal("server did not shut down")
	}
}

func TestReadHostUsesConfiguredReadinessFile(t *testing.T) {
	native, _ := readHostNativeFixture(t)
	path := filepath.Join(t.TempDir(), "readiness.json")
	now := time.Now()
	const scope = `"userId":11,"productId":"sample","projectId":"dev","runnerId":"first-machine","bindingRevision":"r1","directory":"C:/fixture/runs","volumeId":"volume","accountRef":"local-codex"`
	snapshot := fmt.Sprintf(`{"binding":{%s,"quotaBytes":200,"budgetBytes":50},"facts":{%s,"rootMatch":true,"directoryReady":true,"callerFreeBytes":75,"usedBytes":125,"reservedBytes":25,"measuredAt":%q,"expiresAt":%q}}`,
		scope, scope, now.Add(-time.Minute).UTC().Format(time.RFC3339), now.Add(time.Minute).UTC().Format(time.RFC3339))
	if err := os.WriteFile(path, []byte(snapshot), 0600); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{
		"TIYLOOP_CATALOG_MYSQL_DSN":        "test:fixture-only@tcp(127.0.0.1:3306)/catalog",
		"TIYLOOP_CATALOG_LOOPFORGE_ORIGIN": native.URL,
		"TIYLOOP_CATALOG_READINESS_FILE":   path,
	}
	settings, err := configure(func(name string) string { return env[name] })
	if err != nil {
		t.Fatal(err)
	}
	pool := sql.OpenDB(fixtureConnector{})
	defer pool.Close()
	handler, err := hostHandler(pool, settings)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/catalog/v1/products/sample/development-context", nil)
	req.AddCookie(&http.Cookie{Name: "agentflow_user", Value: "first"})
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK || !strings.Contains(resp.Body.String(), `"defaultMachineId":"first-machine","machines":[{"id":"first-machine","name":"甲研发机","state":"selectable"}]`) {
		t.Fatalf("expected a ready personal machine: %d %s", resp.Code, resp.Body)
	}
}

// The SQL fixture only supports the read queries emitted by the real Store.
type fixtureConnector struct{}

func (fixtureConnector) Connect(context.Context) (driver.Conn, error) { return fixtureConn{}, nil }
func (fixtureConnector) Driver() driver.Driver                        { return fixtureConnector{} }
func (fixtureConnector) Open(string) (driver.Conn, error)             { return fixtureConn{}, nil }

type fixtureConn struct{}

func (fixtureConn) Close() error              { return nil }
func (fixtureConn) Begin() (driver.Tx, error) { return nil, errors.New("unexpected SQL transaction") }
func (fixtureConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected SQL statement")
}

func (fixtureConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	switch {
	case strings.HasPrefix(query, "SELECT * FROM `catalog_products`"):
		return &fixtureRows{columns: []string{"id", "name", "native_project_id", "native_repository_id"},
			row: []driver.Value{"sample", "验证产品", "dev", "repo"}}, nil
	case strings.HasPrefix(query, "SELECT b.runner_id, d.runner_id IS NOT NULL AS is_default") && len(args) == 1:
		var runner string
		switch args[0].Value {
		case int64(11):
			runner = "first-machine"
		case int64(22):
			runner = "second-machine"
		default:
			return nil, errors.New("unexpected binding owner")
		}
		return &fixtureRows{columns: []string{"runner_id", "is_default"}, row: []driver.Value{runner, true}}, nil
	default:
		return nil, errors.New("unexpected SQL read")
	}
}

type fixtureRows struct {
	columns []string
	row     []driver.Value
}

func (r *fixtureRows) Columns() []string { return r.columns }
func (*fixtureRows) Close() error        { return nil }
func (r *fixtureRows) Next(out []driver.Value) error {
	if r.row == nil {
		return io.EOF
	}
	copy(out, r.row)
	r.row = nil
	return nil
}
