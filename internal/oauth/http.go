// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/oauthex"

	"github.com/SukramJ/ha-airlock/internal/mcpserver"
	"github.com/SukramJ/ha-airlock/internal/phrase"
)

// MetadataFetcher retrieves a client's metadata document.
type MetadataFetcher interface {
	Fetch(ctx context.Context, clientID string) (ClientMetadata, error)
}

// Paths of the public endpoints, below the public URL.
const (
	PathAuthorize        = "/oauth/authorize"
	PathToken            = "/oauth/token" //nolint:gosec // a URL path, not a credential
	PathServerMetadata   = "/.well-known/oauth-authorization-server"
	PathResourceMetadata = "/.well-known/oauth-protected-resource"
	// PathMCP is where the MCP server is served; with the public URL it is
	// the resource tokens are issued for.
	PathMCP = "/mcp"
	// PathWait is where a browser waits for the administrator's decision.
	PathWait = "/oauth/authorize/wait"
)

// Limits on what an authorization request brings along and the server keeps.
const (
	// maxState bounds the client's state. It is the client's own text and
	// has no length in RFC 6749.
	maxState = 4096
	// maxRedirectURI bounds the redirect URI presented, whose port the
	// client chooses.
	maxRedirectURI = 2048
	// maxLoggedHost bounds the client's host as a refusal names it.
	maxLoggedHost = 100
)

// PublicPaths returns every path the public listener serves: those Register
// adds, and the MCP endpoint.
func PublicPaths() []string {
	return []string{
		PathAuthorize, PathWait, PathToken, PathServerMetadata,
		PathResourceMetadata, PathResourceMetadata + PathMCP, PathMCP,
	}
}

// Server is the authorization server's HTTP side.
type Server struct {
	store   *Store
	fetcher MetadataFetcher
	// issuer is the public HTTPS URL of ha-airlock, without a trailing
	// slash. It identifies the authorization server.
	issuer string
	logger *slog.Logger
}

// NewServer returns the HTTP side over a store. issuer is the public URL;
// the store takes from then on only grants for the MCP endpoint below it.
func NewServer(store *Store, fetcher MetadataFetcher, issuer string, logger *slog.Logger) *Server {
	s := &Server{store: store, fetcher: fetcher, issuer: issuer, logger: logger}
	store.Serve(s.Resource())
	return s
}

// Refusal is why an authorization request was refused, for a line in the
// log. Anyone can send such a request, so Reason is a text of ha-airlock's
// own, and ClientHost, cut short, is all it holds of the request.
type Refusal struct{ Reason, ClientHost string }

type refusalKey struct{}

// WithRefusal returns a context in which a request can be served, and where
// its refusal is noted; Reason stays empty if there is none. The server
// itself logs no refusal: whoever serves it bounds the lines.
func WithRefusal(ctx context.Context) (context.Context, *Refusal) {
	noted := &Refusal{}
	return context.WithValue(ctx, refusalKey{}, noted), noted
}

// note notes the refusal of an authorization request.
func note(r *http.Request, reason string) {
	noted, ok := r.Context().Value(refusalKey{}).(*Refusal)
	if !ok {
		return
	}
	noted.Reason = reason
	if u, err := url.Parse(r.URL.Query().Get("client_id")); err == nil {
		noted.ClientHost = strings.ToValidUTF8(u.Host[:min(len(u.Host), maxLoggedHost)], "")
	}
}

// Resource is the identifier of the MCP server that tokens are issued for.
func (s *Server) Resource() string { return s.issuer + PathMCP }

// ResourceMetadataURL is where a client finds the protected resource
// metadata; the MCP endpoint names it when it answers 401.
func (s *Server) ResourceMetadataURL() string { return s.issuer + PathResourceMetadata + PathMCP }

// Register adds the public endpoints to mux.
func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET "+PathServerMetadata, s.serverMetadata)
	resource := auth.ProtectedResourceMetadataHandler(&oauthex.ProtectedResourceMetadata{
		Resource:               s.Resource(),
		AuthorizationServers:   []string{s.issuer},
		BearerMethodsSupported: []string{"header"},
		ResourceName:           "ha-airlock",
	})
	// RFC 9728 puts the well-known part between host and the resource's
	// path; the bare form is served too for clients that look there.
	mux.Handle(PathResourceMetadata+PathMCP, resource)
	mux.Handle(PathResourceMetadata, resource)
	mux.HandleFunc("GET "+PathAuthorize, s.authorize)
	mux.HandleFunc("GET "+PathWait, s.wait)
	mux.HandleFunc("POST "+PathToken, s.token)
}

// Verifier returns the check the MCP endpoint applies to an access token.
func (s *Server) Verifier() auth.TokenVerifier {
	return func(_ context.Context, token string, _ *http.Request) (*auth.TokenInfo, error) {
		identity, err := s.store.Verify(token)
		if err != nil {
			return nil, auth.ErrInvalidToken
		}
		return mcpserver.TokenInfo(identity.ClientID, identity.Profile, identity.GrantID, identity.Expiration), nil
	}
}

func (s *Server) serverMetadata(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{ // RFC 8414 metadata: heterogeneous values by definition
		"issuer":                                         s.issuer,
		"authorization_endpoint":                         s.issuer + PathAuthorize,
		"token_endpoint":                                 s.issuer + PathToken,
		"response_types_supported":                       []string{"code"},
		"grant_types_supported":                          []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":               []string{"S256"},
		"token_endpoint_auth_methods_supported":          []string{"none"},
		"client_id_metadata_document_supported":          true,
		"authorization_response_iss_parameter_supported": true,
	})
}

// authorize validates an authorization request and parks it. It never
// decides anything: the decision is taken in the Ingress UI.
func (s *Server) authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	for name, values := range q {
		if len(values) > 1 {
			note(r, "a parameter is repeated")
			s.errorPage(w, r, phrase.Refusal{Reason: phrase.RepeatedParameter, Parameter: name})
			return
		}
	}

	// Until client and redirect URI are established, an error is shown to
	// the person and never sent to a redirect URI.
	meta, err := s.fetcher.Fetch(r.Context(), q.Get("client_id"))
	if err != nil {
		note(r, reasonOf(err))
		reason := phrase.UnknownClient
		if errors.Is(err, ErrBusy) {
			reason = phrase.TooManyRequests
		}
		s.errorPage(w, r, phrase.Refusal{Reason: reason})
		return
	}
	redirectURI := q.Get("redirect_uri")
	if redirectURI == "" && len(meta.RedirectURIs) == 1 {
		redirectURI = meta.RedirectURIs[0]
	}
	if len(redirectURI) > maxRedirectURI || !MatchRedirect(meta.RedirectURIs, redirectURI) {
		note(r, "the redirect URI is not registered")
		s.errorPage(w, r, phrase.Refusal{Reason: phrase.UnregisteredRedirect})
		return
	}

	// From here on a client on the browser's own computer is told about
	// errors at its redirect URI. Any other is not, until the owner has
	// decided: whoever wrote the document chose the address (ADR 0004).
	state := q.Get("state")
	if len(state) > maxState {
		note(r, "the state is too long")
		s.errorPage(w, r, phrase.Refusal{Reason: phrase.UnsupportedRequest})
		return
	}
	switch {
	case q.Get("response_type") != "code":
		s.refuseUndecided(w, r, redirectURI, state, "unsupported_response_type", "only response_type code is supported", phrase.UnsupportedRequest)
		return
	case !isS256Challenge(q.Get("code_challenge")) || q.Get("code_challenge_method") != "S256":
		s.refuseUndecided(w, r, redirectURI, state, "invalid_request", "a code_challenge with method S256 is required", phrase.UnsupportedRequest)
		return
	case q.Get("resource") != s.Resource():
		s.refuseUndecided(w, r, redirectURI, state, "invalid_target", "the resource parameter must name this server", phrase.OtherResource)
		return
	}

	pending, err := s.store.Park(&Request{
		ClientID: meta.ClientID, ClientName: meta.ClientName, RedirectURI: redirectURI,
		State: state, Challenge: q.Get("code_challenge"), Resource: s.Resource(),
	})
	if err != nil {
		s.refuseUndecided(w, r, redirectURI, state, "temporarily_unavailable", "too many requests are waiting for approval", phrase.TooManyRequests)
		return
	}
	// The browser is sent to its own waiting address, so that reloading
	// does not park the request a second time.
	http.Redirect(w, r, s.issuer+PathWait+"?request="+url.QueryEscape(pending.ID), http.StatusSeeOther)
}

// wait is where the browser stays until the administrator has decided.
func (s *Server) wait(w http.ResponseWriter, r *http.Request) {
	pending, code, err := s.store.Collect(r.URL.Query().Get("request"))
	if err != nil {
		s.errorPage(w, r, phrase.Refusal{Reason: phrase.RequestGone})
		return
	}
	switch pending.Status {
	case StatusApproved:
		target := withQuery(pending.Request.RedirectURI, url.Values{
			"code": {code}, "state": optional(pending.Request.State), "iss": {s.issuer},
		})
		s.redirect(w, r, target)
	case StatusDenied:
		s.redirectError(w, r, pending.Request.RedirectURI, pending.Request.State, "access_denied", "the request was denied")
	case StatusPending:
		securityHeaders(w)
		w.Header().Set("Refresh", "3")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Vary", "Accept-Language")
		lang := pageLanguage(r)
		if err := waitPage.Execute(w, waitView{
			Lang: lang, Words: phrase.AuthorizeWordsIn(lang),
			Code: pending.UserCode, Client: pending.Request.ClientName, ClientHost: hostOf(pending.Request.ClientID),
		}); err != nil {
			s.logger.WarnContext(r.Context(), "waiting page could not be written", slog.Any("error", err))
		}
	}
}

// token is the token endpoint.
func (s *Server) token(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	if err := r.ParseForm(); err != nil {
		tokenError(w, "invalid_request")
		return
	}
	for _, values := range r.PostForm {
		if len(values) > 1 {
			tokenError(w, "invalid_request")
			return
		}
	}
	form := r.PostForm
	var (
		tokens Tokens
		err    error
	)
	switch form.Get("grant_type") {
	case "authorization_code":
		tokens, err = s.store.Exchange(r.Context(), form.Get("code"), form.Get("client_id"),
			form.Get("redirect_uri"), form.Get("resource"), form.Get("code_verifier"))
	case "refresh_token":
		if asked := form.Get("resource"); asked != "" && !sameResource(asked, s.Resource()) {
			tokenError(w, "invalid_target")
			return
		}
		tokens, err = s.store.Refresh(r.Context(), form.Get("refresh_token"), form.Get("client_id"))
	default:
		tokenError(w, "unsupported_grant_type")
		return
	}
	if errors.Is(err, ErrTooManyRefreshes) {
		// Not invalid_grant, which sends a client to sign in again: its token
		// still stands.
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Retry-After", strconv.Itoa(int(refreshWindow/time.Second)))
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "temporarily_unavailable"})
		return
	}
	if errors.Is(err, ErrInvalidGrant) {
		if err != ErrInvalidGrant { //nolint:errorlint // the bare refusal is not logged, one that carries more is
			s.logger.ErrorContext(r.Context(), "a grant ended by its client is not recorded or not stored", slog.Any("error", err))
		}
		tokenError(w, "invalid_grant")
		return
	}
	if err != nil {
		s.logger.ErrorContext(r.Context(), "token request failed", slog.Any("error", err))
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "server_error"})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{ // OAuth token response: strings and a number
		"access_token":  tokens.AccessToken,
		"token_type":    "Bearer",
		"expires_in":    int(tokens.ExpiresIn / time.Second),
		"refresh_token": tokens.RefreshToken,
	})
}

func tokenError(w http.ResponseWriter, code string) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": code})
}

// refuseUndecided refuses a request the owner has not decided: at its
// redirect URI where that leads to the browser's own computer, else on
// ha-airlock's own page, with the reason shown.
func (s *Server) refuseUndecided(w http.ResponseWriter, r *http.Request, redirectURI, state, code, description string, shown phrase.Reason) {
	note(r, description)
	if u, err := url.Parse(redirectURI); err == nil && isLoopbackHost(u.Hostname()) {
		s.redirectError(w, r, redirectURI, state, code, description)
		return
	}
	s.errorPage(w, r, phrase.Refusal{Reason: shown})
}

// redirectError reports an error to the client at its redirect URI.
func (s *Server) redirectError(w http.ResponseWriter, r *http.Request, redirectURI, state, code, description string) {
	s.redirect(w, r, withQuery(redirectURI, url.Values{
		"error": {code}, "error_description": {description}, "state": optional(state), "iss": {s.issuer},
	}))
}

func (s *Server) redirect(w http.ResponseWriter, r *http.Request, target string) {
	securityHeaders(w)
	// The target is a redirect URI that was matched against the client's
	// registered ones before the request was parked.
	http.Redirect(w, r, target, http.StatusFound) //nolint:gosec // see above
}

func (s *Server) errorPage(w http.ResponseWriter, r *http.Request, refusal phrase.Refusal) {
	securityHeaders(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Vary", "Accept-Language")
	w.WriteHeader(http.StatusBadRequest)
	lang := pageLanguage(r)
	_ = errorPage.Execute(w, errorView{Lang: lang, Words: phrase.AuthorizeWordsIn(lang), Message: refusal.In(lang)})
}

// pageLanguage is the language of a page of the authorization server: the
// browser's Accept-Language matched against the languages the server
// speaks. These pages are reached from the client's browser through the
// owner's reverse proxy, not through Ingress, so there is no Home
// Assistant user whose stored choice could come first.
func pageLanguage(r *http.Request) phrase.Language {
	return phrase.Match(r.Header.Get("Accept-Language"))
}

// waitView and errorView are what the pages are drawn from. Lang is always
// one of phrase.Languages, never a part of the request.
type waitView struct {
	Lang                     phrase.Language
	Words                    phrase.AuthorizeWords
	Code, Client, ClientHost string
}

type errorView struct {
	Lang    phrase.Language
	Words   phrase.AuthorizeWords
	Message string
}

// securityHeaders are set on every page and redirect of the authorization
// endpoint: nothing is cached, the page cannot be framed, and the request
// id in the address is not passed on as a referrer.
func securityHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "DENY")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'")
}

// withQuery adds parameters to a URL, keeping the ones it has.
func withQuery(raw string, add url.Values) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	q := u.Query()
	for name, values := range add {
		if len(values) > 0 {
			q.Set(name, values[0])
		}
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// optional is a parameter that is sent only when it has a value.
func optional(value string) []string {
	if value == "" {
		return nil
	}
	return []string{value}
}

func writeJSON(w http.ResponseWriter, status int, value any) { //nolint:revive // value is a response body: any is the encoding/json contract
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// colours is the part of every page's style that sets its colours. A page
// states its own background and text colour for the light and for the dark
// scheme, so it is readable in whichever the browser uses.
const colours = `:root{color-scheme:light dark;--bg:#fff;--fg:#1c1c1c;--muted:#555;--line:#c8c8c8;--warn:#a40000;--ok:#1a6b1a;--note:#e8ebff;--link:#0b57d0}
@media (prefers-color-scheme:dark){:root{--bg:#1c1c1e;--fg:#e6e6e6;--muted:#a8a8a8;--line:#4a4a4a;--warn:#ff8a80;--ok:#7fd68a;--note:#2a3050;--link:#8ab4f8}}
html,body{background:var(--bg);color:var(--fg)}a{color:var(--link)}small{color:var(--muted)}.warn{color:var(--warn)}.ok{color:var(--ok)}
`

const pageStyle = `<style>` + colours + `body{font-family:system-ui,sans-serif;max-width:34rem;margin:3rem auto;padding:0 1rem;line-height:1.5}
.code{font-size:2rem;letter-spacing:.15em;font-weight:600;margin:1rem 0}</style>`

var waitPage = template.Must(template.New("wait").Parse(`<!doctype html><html lang="{{.Lang}}"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>{{.Words.WaitTitle}}</title>` + pageStyle + `</head><body>
<h1>{{.Words.WaitHeading}}</h1>
<p><strong>{{.Client}}</strong> ({{.ClientHost}}) {{.Words.Asks}}</p>
<p>{{.Words.OpenBefore}} <strong>ha-airlock</strong> {{.Words.OpenAfter}}</p>
<p class="code">{{.Code}}</p>
<p><small>{{.Words.WaitNote}}</small></p>
</body></html>`))

var errorPage = template.Must(template.New("error").Parse(`<!doctype html><html lang="{{.Lang}}"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>{{.Words.RefusedTitle}}</title>` + pageStyle + `</head><body>
<h1>{{.Words.RefusedHeading}}</h1><p>{{.Message}}</p></body></html>`))
