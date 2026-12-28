package task

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestBrowserHostRejectsStaleActorBeforeTaskAccess(t *testing.T) {
	var nativeCalls, catalogCalls atomic.Int32
	native := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nativeCalls.Add(1)
		if r.URL.Path != "/api/auth/current" || fixtureDelegation(t, r) != "bob-cookie" {
			t.Errorf("unexpected native request after account switch: %s", r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		fmt.Fprint(w, `{"authRequired":true,"user":{"id":22,"isGuest":false}}`)
	}))
	t.Cleanup(native.Close)
	catalog := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		catalogCalls.Add(1)
		if r.URL.Path != "/internal/catalog/v1/products/product-a/read-scope" || fixtureDelegation(t, r) != "bob-cookie" {
			t.Errorf("unexpected Catalog request: %s", r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		fmt.Fprint(w, `{"productId":"product-a","developmentProjectId":"project"}`)
	}))
	t.Cleanup(catalog.Close)

	store := &actorGuardStore{testStore: &testStore{rows: map[string]record{"bob-task": {
		ID: "bob-task", Actor: "22", ProductID: "product-a", Key: "bob-key", Revision: 1,
		Data: data{Request: Input{Description: "乙的原单", MaintenanceLine: "0.1.0"}, Status: "accepted"},
	}}}}
	app := startBrowserFixture(t, store, BrowserHostConfig{CatalogOrigin: catalog.URL, LoopForgeOrigin: native.URL})
	for _, tc := range []struct {
		method, path, key, body string
		expected                []string
	}{
		{"GET", taskURL("bob-task"), "", "", []string{"11"}},
		{"POST", submission, "bob-key", recoverBody, []string{"11"}},
		{"POST", submission, "bob-key", continueBody, []string{"11"}},
		{"POST", submission, "new-key", sample, []string{"11"}},
		{"GET", taskURL("bob-task"), "", "", []string{""}},
		{"GET", taskURL("bob-task"), "", "", []string{"22", "22"}},
		{"GET", taskURL("bob-task"), "", "", []string{"22,22"}},
	} {
		res := browserFixtureRequest(t, app, tc.method, tc.path, "bob-cookie", tc.key, tc.body, app.URL, tc.expected...)
		requireBrowserError(t, res, http.StatusConflict, "actor_changed")
	}
	if nativeCalls.Load() != 7 || catalogCalls.Load() != 0 || store.calls.Load() != 0 {
		t.Fatal("actor mismatch reached a business dependency")
	}
	res := browserFixtureRequest(t, app, "GET", taskURL("bob-task"), "", "", "", app.URL, "11")
	requireBrowserError(t, res, http.StatusUnauthorized, "authentication_required")

	// Matching the now-current account and omitting the optional condition
	// both preserve the existing authorized read contract.
	res = browserFixtureRequest(t, app, "POST", submission, "bob-cookie", "bob-key", recoverBody, app.URL, "22")
	got := readView(t, res, http.StatusOK)
	if got.ID != "bob-task" || got.Blocker != "submission_not_dispatched" {
		t.Fatalf("matching actor did not recover the original row: %+v", got)
	}
	res = browserFixtureRequest(t, app, "GET", taskURL("bob-task"), "bob-cookie", "", "", app.URL)
	if got := readView(t, res, http.StatusOK); got.ID != "bob-task" {
		t.Fatalf("legacy read returned a different row: %+v", got)
	}
	if store.calls.Load() != 2 || catalogCalls.Load() != 2 || nativeCalls.Load() != 9 {
		t.Fatal("successful reads made unexpected storage or upstream calls")
	}
}

type actorGuardStore struct {
	*testStore
	calls atomic.Int32
}

func (s *actorGuardStore) find(ctx context.Context, id string) (record, error) {
	s.calls.Add(1)
	return s.testStore.find(ctx, id)
}

func (s *actorGuardStore) findSubmission(ctx context.Context, actor, product, key string) (record, error) {
	s.calls.Add(1)
	return s.testStore.findSubmission(ctx, actor, product, key)
}

func (s *actorGuardStore) create(ctx context.Context, row record) (record, error) {
	s.calls.Add(1)
	return s.testStore.create(ctx, row)
}

func (s *actorGuardStore) replace(ctx context.Context, row record) (bool, error) {
	s.calls.Add(1)
	return s.testStore.replace(ctx, row)
}
