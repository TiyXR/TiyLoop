package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const (
	currentSessionPath = "/api/auth/current"
	firstSession       = "fixture-user-one"
	secondSession      = "fixture-user-two"
	privateMarker      = "fixture-native-private"
)

func browserRequest(t *testing.T, handler http.Handler, cookie string, status int, moreCookies ...string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, contextPath+"?userId=22&projectId=other&source=demo", nil)
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	for _, extra := range moreCookies {
		req.Header.Add("Cookie", extra)
	}
	req.Header.Set("Authorization", "Bearer fixture-ignored")
	req.Header.Set("Staffname", "fixture-ignored")
	req.Header.Set("X-User-Id", "22")
	req.Header.Set("X-Forwarded-For", "192.0.2.1")
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)

	if resp.Code != status || resp.Header().Get("Cache-Control") != "no-store" ||
		resp.Header().Get("Set-Cookie") != "" || resp.Header().Get("Location") != "" ||
		strings.Contains(resp.Body.String(), privateMarker) {
		t.Fatalf("unexpected response status=%d headers=%v body=%s", resp.Code, resp.Header(), resp.Body)
	}
	return resp
}

func browserNative(t *testing.T, handler http.HandlerFunc) *LoopForge {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookies := r.Cookies()
		if r.Method != http.MethodGet || len(cookies) != 1 || cookies[0].Name != "agentflow_user" ||
			(cookies[0].Value != firstSession && cookies[0].Value != secondSession) ||
			r.Header.Get("Authorization") != "" || r.Header.Get("Staffname") != "" ||
			r.Header.Get("X-User-Id") != "" || r.Header.Get("X-Forwarded-For") != "" {
			t.Error("unexpected request sent to the session origin")
		}
		w.Header().Set("Set-Cookie", "agentflow_user="+privateMarker+"; HttpOnly")
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	upstream, err := NewLoopForge(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(upstream.http.CloseIdleConnections)
	return upstream
}

func writeBrowserIdentity(w http.ResponseWriter, userID int) {
	fmt.Fprintf(w, `{"authRequired":true,"user":{"id":%d,"isGuest":false,"loginName":%q},"loginUrl":%q}`,
		userID, privateMarker, privateMarker)
}

func TestBrowserDevelopmentContextRejectsAmbiguousCredentialsBeforeReading(t *testing.T) {
	upstream := browserNative(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("invalid browser request contacted the origin")
		w.WriteHeader(http.StatusInternalServerError)
	})
	lookup := func(context.Context, int64, string) (ProductScope, error) {
		t.Error("lookup called without a verified browser identity")
		return ProductScope{}, ErrProductNotFound
	}
	handler := NewBrowserHandler(lookup, upstream)
	valid := "agentflow_user=" + firstSession
	broken := `agentflow_user="broken`
	for _, tc := range []struct {
		name  string
		first string
		extra []string
	}{
		{name: "missing"},
		{name: "unrelated", first: "irrelevant=one"},
		{name: "empty", first: "agentflow_user="},
		{name: "malformed", first: broken},
		{name: "invalid control character", first: "agentflow_user=\x01"},
		{name: "duplicate on one line", first: valid + "; agentflow_user=" + secondSession},
		{name: "malformed duplicate on one line", first: valid + "; " + broken},
		{name: "duplicate across lines", first: valid, extra: []string{"agentflow_user=" + secondSession}},
		{name: "malformed duplicate across lines", first: valid, extra: []string{broken}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := browserRequest(t, handler, tc.first, http.StatusUnauthorized, tc.extra...)
			if resp.Body.String() != `{"code":"authentication_required"}` {
				t.Fatalf("unexpected authentication response: %s", resp.Body)
			}
		})
	}
	if resp := browserRequest(t, NewBrowserHandler(nil, upstream), "agentflow_user="+firstSession, http.StatusServiceUnavailable); resp.Body.String() != `{"code":"catalog_unavailable"}` {
		t.Fatalf("unexpected response for an unwired binding lookup: %s", resp.Body)
	}
}

func TestBrowserDevelopmentContextUsesSameUserAndBindings(t *testing.T) {
	var authReads, runnerReads atomic.Int32
	var authenticatedCookie atomic.Value
	var revoked atomic.Bool
	upstream := browserNative(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RequestURI() == currentSessionPath {
			authReads.Add(1)
			cookie, err := r.Cookie("agentflow_user")
			if err != nil {
				t.Error("session was omitted")
				return
			}
			authenticatedCookie.Store(r.Header.Get("Cookie"))
			if cookie.Value == secondSession {
				writeBrowserIdentity(w, 22)
			} else {
				writeBrowserIdentity(w, 11)
			}
			return
		}
		if r.Header.Get("Cookie") != authenticatedCookie.Load() {
			t.Error("native query did not use the cookie verified for this request")
		}
		if revoked.Load() && r.URL.Path == "/api/projects/development" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.URL.Path == "/api/runners" {
			runnerReads.Add(1)
		}
		serveFixture(w, r)
	})
	handler := http.NewServeMux()
	handler.Handle("/api/catalog/v1/products/", NewBrowserHandler(projectScope, upstream))
	for _, tc := range []struct {
		session    string
		defaultID  string
		machineIDs []string
		reasons    []string
	}{
		{firstSession, "offline", []string{"not-shared", "offline", "unverified"}, []string{"project_not_granted", "offline", "unverified"}},
		{secondSession, "", []string{"other"}, []string{"unverified"}},
	} {
		resp := browserRequest(t, handler, "agentflow_user="+tc.session, http.StatusOK, "irrelevant=fixture")
		var result developmentContext
		if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Source != "live" || result.ProductID != "demo" || result.DevelopmentProject.ID != "development" ||
			result.Repository.ID != "repository" || !result.CanDevelop {
			t.Fatalf("unexpected development scope: %+v", result)
		}
		if tc.defaultID == "" && result.DefaultMachineID != nil ||
			tc.defaultID != "" && (result.DefaultMachineID == nil || *result.DefaultMachineID != tc.defaultID) {
			t.Fatalf("incorrect personal default: %+v", result)
		}
		var ids, reasons []string
		for _, item := range result.Machines {
			if item.State != "blocked" {
				t.Fatalf("machine %q was selectable without readiness evidence", item.ID)
			}
			ids, reasons = append(ids, item.ID), append(reasons, item.Reason)
		}
		if !slices.Equal(ids, tc.machineIDs) || !slices.Equal(reasons, tc.reasons) {
			t.Fatalf("incorrect personal machines: %+v", result.Machines)
		}
	}

	revoked.Store(true)
	resp := browserRequest(t, handler, "agentflow_user="+firstSession, http.StatusNotFound)
	if resp.Body.String() != `{"code":"product_not_found"}` || authReads.Load() != 3 || runnerReads.Load() != 2 {
		t.Fatalf("revoked product read reached machine lookup or reused session: %s", resp.Body)
	}
}

func TestBrowserDevelopmentContextHandlesNativeSessionFailures(t *testing.T) {
	for _, tc := range []struct {
		name, body, code     string
		status, nativeStatus int
	}{
		{"guest 200", `{"authRequired":true,"user":{"id":11,"isGuest":true}}`, "authentication_required", 401, 200},
		{"disabled 200", `{"authRequired":true,"accountDisabled":true,"user":{"id":11,"isGuest":false}}`, "authentication_required", 401, 200},
		{"authentication disabled", `{"authRequired":false,"user":{"id":11,"isGuest":false}}`, "catalog_unavailable", 503, 200},
		{"missing auth configuration", `{"user":{"id":11,"isGuest":false}}`, "catalog_unavailable", 503, 200},
		{"malformed contract", `{"authRequired":true,"user":{"id":11}}`, "catalog_unavailable", 503, 200},
		{"unauthorized", privateMarker, "authentication_required", 401, 401},
		{"unavailable", privateMarker, "catalog_unavailable", 503, 500},
		{"redirect", privateMarker, "catalog_unavailable", 503, 302},
	} {
		t.Run(tc.name, func(t *testing.T) {
			upstream := browserNative(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.RequestURI() != currentSessionPath {
					t.Error("session failure reached another native route")
				}
				if tc.nativeStatus == http.StatusFound {
					w.Header().Set("Location", "/redirect-target")
				}
				w.WriteHeader(tc.nativeStatus)
				fmt.Fprint(w, tc.body)
			})
			lookup := func(context.Context, int64, string) (ProductScope, error) {
				t.Error("failed native session reached the product lookup")
				return ProductScope{}, ErrProductNotFound
			}
			resp := browserRequest(t, NewBrowserHandler(lookup, upstream), "agentflow_user="+firstSession, tc.status)
			if resp.Body.String() != `{"code":"`+tc.code+`"}` {
				t.Fatalf("unexpected public error body: %s", resp.Body)
			}
		})
	}
}

func TestBrowserDevelopmentContextFailsIfSessionExpiresDuringLookup(t *testing.T) {
	upstream := browserNative(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.RequestURI() {
		case currentSessionPath:
			writeBrowserIdentity(w, 11)
		case "/api/projects/development":
			w.WriteHeader(http.StatusUnauthorized)
		default:
			t.Error("query continued after native session expired")
		}
	})
	resp := browserRequest(t, NewBrowserHandler(projectScope, upstream), "agentflow_user="+firstSession, http.StatusUnauthorized)
	if resp.Body.String() != `{"code":"authentication_required"}` {
		t.Fatalf("unexpected public error body: %s", resp.Body)
	}
}

func TestBrowserDevelopmentContextBoundsNativeWait(t *testing.T) {
	upstream := browserNative(t, func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	})
	upstream.timeout = 30 * time.Millisecond
	resp := browserRequest(t, NewBrowserHandler(projectScope, upstream), "agentflow_user="+firstSession, http.StatusServiceUnavailable)
	if resp.Body.String() != `{"code":"catalog_unavailable"}` {
		t.Fatalf("unexpected public error body: %s", resp.Body)
	}
}
