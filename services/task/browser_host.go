package task

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	nativeSessionCookie = "agentflow_user"
	expectedActorHeader = "X-TiyLoop-Expected-Actor"
)

var (
	errInvalidSession     = errors.New("invalid user session")
	errSessionUnavailable = errors.New("native session unavailable")
)

// BrowserHostConfig supplies fixed internal origins and deployment-owned HTTP
// transports. The Catalog ingress authenticates the calling Task service on
// that transport before accepting a user's delegated session.
type BrowserHostConfig struct {
	CatalogOrigin, LoopForgeOrigin       string
	CatalogTransport, LoopForgeTransport http.RoundTripper
}

// NewBrowserHost serves Task business operations behind the trusted same-origin
// entry. It uses native session verification and leaves execution unconfigured.
func NewBrowserHost(store *Store, cfg BrowserHostConfig) (http.Handler, error) {
	if store == nil || store.db == nil {
		return nil, errors.New("task: persistent store required")
	}
	return newBrowserHost(store, cfg)
}

func newBrowserHost(store storage, cfg BrowserHostConfig) (http.Handler, error) {
	catalog, err := NewClient(cfg.CatalogOrigin, &http.Client{Transport: directTransport(cfg.CatalogTransport)})
	if err != nil {
		return nil, errors.New("task: invalid internal Catalog origin")
	}
	native, err := NewClient(cfg.LoopForgeOrigin, &http.Client{Transport: directTransport(cfg.LoopForgeTransport)})
	if err != nil {
		return nil, errors.New("task: invalid internal LoopForge origin")
	}

	verifier := browserSessionVerifier{
		catalog: catalog.base,
		native:  native.base,
		client: &http.Client{
			Transport:     native.http.Transport,
			Timeout:       5 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
	handler := newHandler(store, Settings{
		Catalog: catalog, LoopForge: native, Authenticate: verifiedIdentity,
	}, time.Now)

	crossOrigin := http.NewCrossOriginProtection()
	protected := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			http.NotFound(w, r)
			return
		}
		if err := crossOrigin.Check(r); err != nil {
			browserError(w, http.StatusForbidden, "cross_origin_forbidden")
			return
		}
		identity, err := verifier.verify(r)
		if errors.Is(err, errInvalidSession) {
			browserError(w, http.StatusUnauthorized, "authentication_required")
			return
		}
		if err != nil {
			browserError(w, http.StatusServiceUnavailable, "authentication_unavailable")
			return
		}
		if expected := r.Header.Values(expectedActorHeader); len(expected) != 0 &&
			(len(expected) != 1 || expected[0] != identity.Actor) {
			browserError(w, http.StatusConflict, "actor_changed")
			return
		}

		business := r.Clone(context.WithValue(r.Context(), verifiedIdentityKey{}, identity))
		business.Header.Del("Cookie")
		business.Header.Del("Authorization")
		business.Header.Del(expectedActorHeader)
		handler.ServeHTTP(w, business)
	})
	mux := http.NewServeMux()
	mux.Handle("GET /api/task/v1/tasks/{taskId}", protected)
	mux.Handle("POST /api/task/v1/products/{productId}/requirements", protected)
	return mux, nil
}

func directTransport(configured http.RoundTripper) http.RoundTripper {
	if configured != nil {
		return configured
	}
	return &http.Transport{IdleConnTimeout: 90 * time.Second}
}

type verifiedIdentityKey struct{}

func verifiedIdentity(r *http.Request) (Identity, error) {
	identity, ok := r.Context().Value(verifiedIdentityKey{}).(Identity)
	if !ok {
		return Identity{}, errInvalidSession
	}
	return identity, nil
}

func browserError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": code})
}

type browserSessionVerifier struct {
	catalog, native *url.URL
	client          *http.Client
}

type nativeBrowserSession struct {
	AuthRequired    *bool `json:"authRequired"`
	AccountDisabled bool  `json:"accountDisabled"`
	User            *struct {
		ID      int64 `json:"id"`
		IsGuest *bool `json:"isGuest"`
	} `json:"user"`
}

func (v browserSessionVerifier) verify(r *http.Request) (Identity, error) {
	// Match the Catalog browser adapter, including malformed duplicate cookies.
	for _, value := range r.Header.Values("Cookie") {
		if _, err := http.ParseCookie(value); err != nil {
			return Identity{}, errInvalidSession
		}
	}
	cookies := r.CookiesNamed(nativeSessionCookie)
	if len(cookies) != 1 || cookies[0].Value == "" || cookies[0].Valid() != nil {
		return Identity{}, errInvalidSession
	}
	cookie := http.Cookie{Name: nativeSessionCookie, Value: cookies[0].Value}

	endpoint := v.native.ResolveReference(&url.URL{Path: "/api/auth/current"})
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return Identity{}, errSessionUnavailable
	}
	req.Header.Set("Accept", "application/json")
	req.AddCookie(&cookie)
	resp, err := v.client.Do(req)
	if err != nil {
		return Identity{}, errSessionUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return Identity{}, errInvalidSession
	}
	if resp.StatusCode != http.StatusOK {
		return Identity{}, errSessionUnavailable
	}
	payload, err := io.ReadAll(io.LimitReader(resp.Body, responseLimit+1))
	var session nativeBrowserSession
	if err != nil || len(payload) > responseLimit || json.Unmarshal(payload, &session) != nil ||
		session.AuthRequired == nil || !*session.AuthRequired {
		return Identity{}, errSessionUnavailable
	}
	if session.AccountDisabled || (session.User != nil && session.User.IsGuest != nil && *session.User.IsGuest) {
		return Identity{}, errInvalidSession
	}
	if session.User == nil || session.User.IsGuest == nil || session.User.ID <= 0 {
		return Identity{}, errSessionUnavailable
	}
	return Identity{
		Actor:     strconv.FormatInt(session.User.ID, 10),
		Catalog:   delegateCookie(v.catalog, cookie),
		LoopForge: delegateCookie(v.native, cookie),
	}, nil
}

func delegateCookie(origin *url.URL, cookie http.Cookie) Delegation {
	return func(req *http.Request) error {
		if req.URL == nil || req.URL.Scheme != origin.Scheme || req.URL.Host != origin.Host {
			return errors.New("task: invalid delegation target")
		}
		req.AddCookie(&cookie)
		return nil
	}
}
