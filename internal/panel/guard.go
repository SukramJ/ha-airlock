// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package panel is the sidebar page's interface: the check every request
// to it passes, and the JSON routes the page reads from.
package panel

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"strings"
)

// Headers the Supervisor sets on a request it passes through Ingress, after
// removing whatever the browser sent under these names.
const (
	HeaderUserID     = "X-Remote-User-Id"
	headerUserGroups = "X-Remote-User-Groups"
	// HeaderUserDisplayName is the name Home Assistant shows for the user,
	// set only where the user has one (supervisor/api/ingress.py:59-62,
	// :411-417 @2c41fc3). It is shown, never decided on.
	HeaderUserDisplayName = "X-Remote-User-Display-Name"
	adminGroup            = "system-admin"
)

// HeaderToken is the header a request to the API carries the page's token in.
const HeaderToken = "X-Airlock-Token" //nolint:gosec // a header name, not a credential

// BodyLimit bounds the body of a request to the API that changes something.
const BodyLimit = 64 << 10

// RulesBodyLimit bounds the body of a request that carries a rule set: the
// store's own bound on the text (internal/rulestore), with room for its
// encoding as a JSON string. A text the store would refuse as too long
// reaches it and is refused there.
const RulesBodyLimit = 1 << 20

// Guard decides whether a request to the sidebar page comes from a Home
// Assistant administrator and from the page itself.
//
// It trusts the user headers, and so must be mounted only on the listener
// that accepts no peer but the Supervisor. The token is made once per
// process; the application's shell hands it to the page, which sends it with
// every API request: a browser page that did not get it from this process
// cannot send it.
type Guard struct {
	token  string
	logger *slog.Logger
}

// NewGuard returns a guard with a fresh token.
func NewGuard(logger *slog.Logger) (*Guard, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, fmt.Errorf("panel: random: %w", err)
	}
	return &Guard{token: base64.RawURLEncoding.EncodeToString(raw), logger: logger}, nil
}

// Token is what the page sends back with every API request.
func (g *Guard) Token() string { return g.token }

// Matches reports whether sent is the token. A guard not made by NewGuard
// has none and matches nothing: an empty header never passes.
func (g *Guard) Matches(sent string) bool {
	return g.token != "" && subtle.ConstantTimeCompare([]byte(sent), []byte(g.token)) == 1
}

// Administrator returns the Home Assistant user behind a request, if the
// Supervisor named one and that user is an administrator.
func (g *Guard) Administrator(r *http.Request) (id string, ok bool) {
	id = r.Header.Get(HeaderUserID)
	if id == "" {
		return "", false
	}
	for _, group := range strings.Split(r.Header.Get(headerUserGroups), ",") {
		if strings.TrimSpace(group) == adminGroup {
			return id, true
		}
	}
	return "", false
}

// Protect wraps an API handler: it runs only for an administrator who
// sends the token, and a request that is not a GET carries a JSON body of
// at most BodyLimit bytes. A cross-site page can send neither the header
// nor a JSON body without a preflight that this server never answers.
// Every answer is JSON and is not cached.
func (g *Guard) Protect(handle func(w http.ResponseWriter, r *http.Request, userID string)) http.Handler {
	return g.ProtectWithin(BodyLimit, handle)
}

// ProtectWithin is Protect for a body of at most limit bytes. The limit
// is set here, before the handler runs, so that no handler reads more
// than its route allows.
func (g *Guard) ProtectWithin(limit int64, handle func(w http.ResponseWriter, r *http.Request, userID string)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		userID, ok := g.Administrator(r)
		if !ok {
			g.refuse(w, r, "not administrator", r.Header.Get(HeaderUserID), http.StatusForbidden, KeyNotAdministrator)
			return
		}
		if !g.Matches(r.Header.Get(HeaderToken)) {
			// A page drawn before a restart sends a token that no longer
			// matches; a missing or forged one is refused the same way.
			g.refuse(w, r, "token mismatch", userID, http.StatusForbidden, KeyPageOutOfDate)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || media != "application/json" {
				g.refuse(w, r, "not json", userID, http.StatusUnsupportedMediaType, KeyRequestNotJSON)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, limit)
		}
		handle(w, r, userID)
	})
}

// Page wraps a handler of the application's shell or files: it runs only
// for an administrator. The shell hands out the token, so it cannot ask
// for it; a request from another user or from outside Ingress gets 403.
// handle is given the administrator's user id.
func (g *Guard) Page(handle func(w http.ResponseWriter, r *http.Request, userID string)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := g.Administrator(r)
		if !ok {
			g.logger.WarnContext(r.Context(), "page refused",
				slog.String("reason", "not administrator"), slog.String("path", r.URL.Path),
				slog.String("user", r.Header.Get(HeaderUserID)))
			pageHeaders(w.Header())
			http.Error(w, KeyNotAdministrator.English(nil), http.StatusForbidden)
			return
		}
		handle(w, r, userID)
	})
}

// refuse answers a refused request and logs why. The line names the path
// and the user, never a header value or the body.
func (g *Guard) refuse(w http.ResponseWriter, r *http.Request, reason, userID string, status int, key Key) {
	g.logger.WarnContext(r.Context(), "api refused",
		slog.String("reason", reason), slog.String("path", r.URL.Path), slog.String("user", userID))
	writeError(w, status, key)
}
