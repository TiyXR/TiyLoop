package catalog

import (
	"errors"
	"net/http"
)

const authCookieName = "agentflow_user"

var errBrowserSessionUnavailable = errors.New("catalog: native browser session unavailable")

// NewBrowserHandler mounts the live Catalog endpoint for the trusted same-origin
// entry point. The origin verifies the browser's session on every request.
func NewBrowserHandler(lookup LookupProduct, upstream *LoopForge) http.Handler {
	return NewHandler(upstream.resolveBrowserCaller, lookup, upstream)
}

type nativeBrowserSession struct {
	AuthRequired    *bool `json:"authRequired"`
	AccountDisabled bool  `json:"accountDisabled"`
	User            *struct {
		ID      int64 `json:"id"`
		IsGuest *bool `json:"isGuest"`
	} `json:"user"`
}

func (l *LoopForge) resolveBrowserCaller(req *http.Request) (Caller, error) {
	// CookiesNamed skips malformed entries. Validate every header value first
	// so a malformed duplicate cannot disappear from the uniqueness check.
	for _, value := range req.Header.Values("Cookie") {
		if _, err := http.ParseCookie(value); err != nil {
			return Caller{}, ErrAuthenticationRequired
		}
	}
	cookies := req.CookiesNamed(authCookieName)
	if len(cookies) != 1 || cookies[0].Value == "" || cookies[0].Valid() != nil {
		return Caller{}, ErrAuthenticationRequired
	}

	caller := Caller{LoopForgeSession: cookies[0].Value}
	var session nativeBrowserSession
	err := l.read(req.Context(), caller, "/api/auth/current", &session)
	switch {
	case errors.Is(err, ErrAuthenticationRequired):
		return Caller{}, ErrAuthenticationRequired
	case err != nil || session.AuthRequired == nil || !*session.AuthRequired:
		return Caller{}, errBrowserSessionUnavailable
	case session.AccountDisabled:
		return Caller{}, ErrAuthenticationRequired
	case session.User == nil || session.User.IsGuest == nil:
		return Caller{}, errBrowserSessionUnavailable
	case *session.User.IsGuest:
		return Caller{}, ErrAuthenticationRequired
	case session.User.ID <= 0:
		return Caller{}, errBrowserSessionUnavailable
	}

	caller.UserID = session.User.ID
	return caller, nil
}
