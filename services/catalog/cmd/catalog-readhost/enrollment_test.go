package main

import (
	"database/sql"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	enrollHostOrigin = "https://workbench.example.test"
	enrollHostPath   = "/api/catalog/v1/products/sample/enrollment"
)

func enrollmentHostEnv(nativeOrigin string) map[string]string {
	return map[string]string{
		"TIYLOOP_CATALOG_READHOST_MODE":            "enrollment",
		"TIYLOOP_CATALOG_MYSQL_DSN":                "test:fixture-only@tcp(127.0.0.1:3306)/catalog",
		"TIYLOOP_CATALOG_LOOPFORGE_ORIGIN":         nativeOrigin,
		"TIYLOOP_CATALOG_ENROLLMENT_USER_ID":       "11",
		"TIYLOOP_CATALOG_ENROLLMENT_PRODUCT_ID":    "sample",
		"TIYLOOP_CATALOG_ENROLLMENT_PRODUCT_NAME":  "验证产品",
		"TIYLOOP_CATALOG_ENROLLMENT_PROJECT_ID":    "dev",
		"TIYLOOP_CATALOG_ENROLLMENT_REPOSITORY_ID": "repo",
		"TIYLOOP_CATALOG_ENROLLMENT_RUNNER_ID":     "first-machine",
		"TIYLOOP_CATALOG_ENROLLMENT_ORIGIN":        enrollHostOrigin,
	}
}

func TestConfigureEnrollmentRequiresApproval(t *testing.T) {
	env := enrollmentHostEnv("http://127.0.0.1:8090")
	getenv := func(name string) string { return env[name] }
	pool := sql.OpenDB(fixtureConnector{})
	defer pool.Close()

	settings, err := configure(getenv)
	if err != nil || settings.address != "127.0.0.1:8085" || settings.taskTLS != nil {
		t.Fatalf("unexpected enrollment defaults: address=%q, error=%v", settings.address, err)
	}
	env["TIYLOOP_CATALOG_READHOST_LISTEN"] = "127.0.0.1:0"
	settings, err = configure(getenv)
	if err != nil || settings.address != "127.0.0.1:0" {
		t.Fatalf("unexpected explicit listener: address=%q, error=%v", settings.address, err)
	}
	for _, tc := range []struct{ key, value string }{
		{"USER_ID", ""},
		{"USER_ID", "0"},
		{"USER_ID", "-1"},
		{"USER_ID", "9223372036854775808"},
		{"USER_ID", "17.1"},
		{"PRODUCT_ID", ""},
		{"PRODUCT_NAME", ""},
		{"PROJECT_ID", ""},
		{"REPOSITORY_ID", ""},
		{"RUNNER_ID", ""},
		{"ORIGIN", ""},
		{"ORIGIN", enrollHostOrigin + "/"},
	} {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			candidate := maps.Clone(env)
			candidate["TIYLOOP_CATALOG_ENROLLMENT_"+tc.key] = tc.value
			settings, err := configure(func(name string) string { return candidate[name] })
			if err == nil {
				_, err = hostHandler(pool, settings)
			}
			if err == nil {
				t.Fatal("invalid approval can start a listener")
			}
		})
	}
}

func TestEnrollmentHostOnlyExposesApprovedConfirmation(t *testing.T) {
	native, nativeReads := readHostNativeFixture(t)
	env := enrollmentHostEnv(native.URL)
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

	request := func(method, path, origin, body string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, enrollHostOrigin+path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "agentflow_user", Value: "first"})
		req.Header.Set("Content-Type", "application/json")
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, req)
		if resp.Code != status {
			t.Fatalf("%s %s status = %d, want %d: %s", method, path, resp.Code, status, resp.Body)
		}
		return resp.Body.String()
	}
	for _, path := range []string{
		"/api/catalog/v1/products",
		"/api/catalog/v1/products/sample/development-context",
		"/internal/catalog/v1/products/sample/read-scope",
		"/api/catalog/v1/products/other/enrollment",
		"/api/auth/current",
		"/migrate",
	} {
		request(http.MethodGet, path, "", "", http.StatusNotFound)
	}
	request(http.MethodPut, enrollHostPath, "", "", http.StatusNotFound)
	request(http.MethodPost, enrollHostPath, "https://foreign.example.test", "{}", http.StatusForbidden)
	if reads := nativeReads.Load(); reads != 0 {
		t.Fatalf("out-of-scope requests reached the origin: %d reads", reads)
	}

	got := request(http.MethodGet, enrollHostPath, "", "", http.StatusOK)
	want := `{"product":{"id":"sample","name":"验证产品"},"developmentProject":{"id":"dev","name":"研发"},"repository":{"id":"repo","name":"仓库"},"machine":{"id":"first-machine","name":"甲研发机"}}`
	if got != want {
		t.Fatalf("preview = %s, want %s", got, want)
	}
	// An authorized POST reaches the enrollment handler, which rejects a
	// confirmation whose runner differs from the configured approval.
	body := `{"confirmed":true,"projectId":"dev","repositoryId":"repo","runnerId":"other"}`
	request(http.MethodPost, enrollHostPath, enrollHostOrigin, body, http.StatusConflict)
}
