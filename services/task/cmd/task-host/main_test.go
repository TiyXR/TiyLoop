package main

import (
	"context"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestConfigureTaskHost(t *testing.T) {
	env := map[string]string{
		"TIYLOOP_TASK_MYSQL_DSN":        "test:fixture-only@tcp(127.0.0.1:3306)/task",
		"TIYLOOP_TASK_CATALOG_ORIGIN":   "http://127.0.0.1:8082",
		"TIYLOOP_TASK_LOOPFORGE_ORIGIN": "http://127.0.0.1:8090",
	}
	getenv := func(name string) string { return env[name] }
	settings, err := configure(getenv)
	if err != nil || settings.address != "127.0.0.1:8083" {
		t.Fatalf("unexpected Task listener default: %q, %v", settings.address, err)
	}
	for _, tc := range []struct{ name, value string }{
		{"TIYLOOP_TASK_MYSQL_DSN", ""},
		{"TIYLOOP_TASK_MYSQL_DSN", "test:fixture-only@tcp(127.0.0.1:3306)/task?multiStatements=true"},
		{"TIYLOOP_TASK_CATALOG_ORIGIN", "http://127.0.0.1/path"},
		{"TIYLOOP_TASK_LOOPFORGE_ORIGIN", "http://test:fixture-only@127.0.0.1:8090"},
		{"TIYLOOP_TASK_CATALOG_TLS_CERT_FILE", "fixture-only"},
	} {
		prior := env[tc.name]
		env[tc.name] = tc.value
		_, err := configure(getenv)
		env[tc.name] = prior
		if err == nil || strings.Contains(err.Error(), "fixture-only") {
			t.Fatalf("setting %s accepted or exposed invalid configuration", tc.name)
		}
	}
}

func TestTaskHostServeClosesListener(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- serve(ctx, listener, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}))
	}()
	client := &http.Client{Timeout: 2 * time.Second}
	defer client.CloseIdleConnections()
	resp, err := client.Get("http://" + listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("unexpected response: %d", resp.StatusCode)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(6 * time.Second):
		t.Fatal("Task server did not shut down")
	}
}
