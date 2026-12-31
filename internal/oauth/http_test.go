// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package oauth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/oauth"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// fakeFetcher knows one client.
type fakeFetcher struct{}

func (fakeFetcher) Fetch(_ context.Context, id string) (oauth.ClientMetadata, error) {
	if id != clientID {
		return oauth.ClientMetadata{}, oauth.ErrInvalidClient
	}
	return oauth.ClientMetadata{ClientID: clientID, ClientName: "Test <Client>", RedirectURIs: []string{redirectURI, "https://app.example/cb"}}, nil
}

type web struct {
	*fixture
	public *httptest.Server
	server *oauth.Server
	client *http.Client
	log    *logBuffer
}

// logBuffer is a log sink the servers and the test may use at once.
type logBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *logBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func newWeb(t *testing.T) *web {
	t.Helper()
	w := &web{fixture: newFixture(t), log: &logBuffer{}}
	logger := slog.New(slog.NewTextHandler(w.log, nil))

	publicMux := http.NewServeMux()
	w.public = httptest.NewServer(publicMux)
	t.Cleanup(w.public.Close)
	w.server = oauth.NewServer(w.store, fakeFetcher{}, w.public.URL, logger)
	w.server.Register(publicMux)

	// The test plays the browser and must see every redirect itself.
	w.client = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return w
}

func (w *web) authorizeURL(change func(url.Values)) string {
	q := url.Values{
		"response_type": {"code"}, "client_id": {clientID}, "redirect_uri": {redirectURI}, "state": {"state-1"},
		"code_challenge": {challengeOf(verifier)}, "code_challenge_method": {"S256"}, "resource": {w.server.Resource()},
	}
	if change != nil {
		change(q)
	}
	return w.public.URL + oauth.PathAuthorize + "?" + q.Encode()
}

// reply is what a test keeps of an HTTP response.
type reply struct {
	status int
	header http.Header
}

func (w *web) do(t *testing.T, req *http.Request) (resp reply, body string) {
	t.Helper()
	httpResp, err := w.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", req.Method, req.URL, err)
	}
	defer func() { _ = httpResp.Body.Close() }()
	raw, err := io.ReadAll(httpResp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return reply{status: httpResp.StatusCode, header: httpResp.Header}, string(raw)
}

func (w *web) get(t *testing.T, target string) (resp reply, body string) {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, target, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	return w.do(t, req)
}

var codePattern = regexp.MustCompile(`[A-Z2-9]{4}-[A-Z2-9]{4}`)

// start sends the authorization request and returns the waiting address and
// the user code the waiting page shows.
func (w *web) start(t *testing.T) (waitURL, userCode string) {
	t.Helper()
	resp, _ := w.get(t, w.authorizeURL(nil))
	if resp.status != http.StatusSeeOther {
		t.Fatalf("authorize: status %d", resp.status)
	}
	waitURL = resp.header.Get("Location")
	resp, body := w.get(t, waitURL)
	if resp.status != http.StatusOK {
		t.Fatalf("wait: status %d", resp.status)
	}
	userCode = codePattern.FindString(body)
	if userCode == "" {
		t.Fatalf("the waiting page shows no code:\n%s", body)
	}
	return waitURL, userCode
}

func (w *web) postToken(t *testing.T, form url.Values) (resp reply, fields map[string]any) {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, w.public.URL+oauth.PathToken, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, body := w.do(t, req)
	if err := json.Unmarshal([]byte(body), &fields); err != nil {
		t.Fatalf("token response is not JSON: %s", body)
	}
	return resp, fields
}

func TestMetadataDescribesWhatTheServerDoes(t *testing.T) {
	t.Parallel()
	w := newWeb(t)

	_, body := w.get(t, w.public.URL+oauth.PathServerMetadata)
	var as map[string]any
	if err := json.Unmarshal([]byte(body), &as); err != nil {
		t.Fatalf("server metadata: %v", err)
	}
	if as["issuer"] != w.public.URL || as["authorization_endpoint"] != w.public.URL+oauth.PathAuthorize ||
		as["token_endpoint"] != w.public.URL+oauth.PathToken ||
		as["client_id_metadata_document_supported"] != true ||
		as["authorization_response_iss_parameter_supported"] != true ||
		!strings.Contains(body, `"code_challenge_methods_supported":["S256"]`) {
		t.Fatalf("server metadata = %s", body)
	}
	if _, has := as["registration_endpoint"]; has {
		t.Fatal("the metadata offers dynamic client registration")
	}

	for _, path := range []string{oauth.PathResourceMetadata, oauth.PathResourceMetadata + oauth.PathMCP} {
		_, body := w.get(t, w.public.URL+path)
		var rs struct {
			Resource             string   `json:"resource"`
			AuthorizationServers []string `json:"authorization_servers"`
		}
		if err := json.Unmarshal([]byte(body), &rs); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if rs.Resource != w.public.URL+oauth.PathMCP || len(rs.AuthorizationServers) != 1 || rs.AuthorizationServers[0] != w.public.URL {
			t.Fatalf("%s = %s", path, body)
		}
	}
}

// An approval, made on the sidebar page through the store, lets the waiting
// browser finish the flow.
func TestApprovalLetsTheWaitingBrowserFinish(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	waitURL, userCode := w.start(t)

	if err := w.store.Decide(context.Background(), userCode, true, rules.ProfileLocal, admin); err != nil {
		t.Fatalf("decide: %v", err)
	}

	resp, _ := w.get(t, waitURL)
	if resp.status != http.StatusFound {
		t.Fatalf("wait after approval: status %d", resp.status)
	}
	target, err := url.Parse(resp.header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	q := target.Query()
	if !strings.HasPrefix(target.String(), redirectURI+"?") || q.Get("state") != "state-1" || q.Get("iss") != w.public.URL || q.Get("code") == "" {
		t.Fatalf("redirect = %s", target)
	}

	tokenResp, tokens := w.postToken(t, url.Values{
		"grant_type": {"authorization_code"}, "code": {q.Get("code")}, "client_id": {clientID},
		"code_verifier": {verifier}, "redirect_uri": {redirectURI}, "resource": {w.server.Resource()},
	})
	if tokenResp.status != http.StatusOK || tokenResp.header.Get("Cache-Control") != "no-store" || tokens["token_type"] != "Bearer" {
		t.Fatalf("token response: %d %v", tokenResp.status, tokens)
	}
	accessToken, _ := tokens["access_token"].(string)
	info, err := w.server.Verifier()(context.Background(), accessToken, nil)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if info.UserID != clientID {
		t.Fatalf("token info = %+v", info)
	}

	_, refreshed := w.postToken(t, url.Values{
		"grant_type": {"refresh_token"}, "refresh_token": {tokens["refresh_token"].(string)}, "client_id": {clientID},
	})
	if refreshed["access_token"] == nil || refreshed["refresh_token"] == tokens["refresh_token"] {
		t.Fatalf("refresh response = %v", refreshed)
	}
}

func TestWaitingPageIsNotCachedFramedOrLeakedAsReferrer(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	waitURL, _ := w.start(t)

	resp, _ := w.get(t, waitURL)

	for header, want := range map[string]string{
		"Cache-Control": "no-store", "Referrer-Policy": "no-referrer", "X-Frame-Options": "DENY", "Refresh": "3",
	} {
		if got := resp.header.Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}
}

func TestDenialSendsTheClientAnError(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	waitURL, userCode := w.start(t)
	if err := w.store.Decide(context.Background(), userCode, false, "", admin); err != nil {
		t.Fatalf("decide: %v", err)
	}

	resp, _ := w.get(t, waitURL)

	target, _ := url.Parse(resp.header.Get("Location"))
	if resp.status != http.StatusFound || target.Query().Get("error") != "access_denied" || target.Query().Get("code") != "" {
		t.Fatalf("after denial: %d %s", resp.status, target)
	}
}

func TestAuthorizeShowsAnErrorAndRedirectsNowhereWhenClientOrRedirectIsWrong(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	cases := map[string]func(url.Values){
		"unknown client":         func(q url.Values) { q.Set("client_id", "https://unknown.example/metadata.json") },
		"unregistered redirect":  func(q url.Values) { q.Set("redirect_uri", "https://evil.example/cb") },
		"no redirect of several": func(q url.Values) { q.Del("redirect_uri") },
		"repeated parameter":     func(q url.Values) { q.Add("redirect_uri", "https://evil.example/cb") },
	}
	for name, change := range cases {
		resp, _ := w.get(t, w.authorizeURL(change))
		if resp.status != http.StatusBadRequest || resp.header.Get("Location") != "" {
			t.Errorf("%s: status %d, Location %q", name, resp.status, resp.header.Get("Location"))
		}
	}
	if len(w.store.PendingRequests()) != 0 {
		t.Fatal("a refused request was parked")
	}
}

func TestAuthorizeReportsOtherErrorsToTheClient(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	cases := map[string]struct {
		change func(url.Values)
		want   string
	}{
		"no code challenge":   {func(q url.Values) { q.Del("code_challenge") }, "invalid_request"},
		"plain challenge":     {func(q url.Values) { q.Set("code_challenge_method", "plain") }, "invalid_request"},
		"no challenge method": {func(q url.Values) { q.Del("code_challenge_method") }, "invalid_request"},
		"another resource":    {func(q url.Values) { q.Set("resource", "https://other.example/mcp") }, "invalid_target"},
		"no resource":         {func(q url.Values) { q.Del("resource") }, "invalid_target"},
		"implicit grant":      {func(q url.Values) { q.Set("response_type", "token") }, "unsupported_response_type"},
	}
	for name, c := range cases {
		resp, _ := w.get(t, w.authorizeURL(c.change))
		target, _ := url.Parse(resp.header.Get("Location"))
		if resp.status != http.StatusFound || !strings.HasPrefix(target.String(), redirectURI) ||
			target.Query().Get("error") != c.want || target.Query().Get("state") != "state-1" {
			t.Errorf("%s: %d %s", name, resp.status, target)
		}
	}
	if len(w.store.PendingRequests()) != 0 {
		t.Fatal("a refused request was parked")
	}
}

// Before the owner has decided, nobody is sent on to an address that is not
// on their own computer: the document that registers it is the sender's.
func TestAnErrorBeforeTheDecisionStaysOnThePageUnlessTheTargetIsLoopback(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	const away = "https://app.example/cb"
	long := strings.Repeat("s", oauth.MaxState+1)
	for name, change := range map[string]func(url.Values){
		"no response type":      func(q url.Values) { q.Del("response_type") },
		"no code challenge":     func(q url.Values) { q.Del("code_challenge") },
		"a short challenge":     func(q url.Values) { q.Set("code_challenge", "abc") },
		"a long challenge":      func(q url.Values) { q.Set("code_challenge", challengeOf(verifier)+"A") },
		"a challenge not coded": func(q url.Values) { q.Set("code_challenge", strings.Repeat("!", 43)) },
		"another resource":      func(q url.Values) { q.Set("resource", "https://other.example/mcp") },
	} {
		resp, _ := w.get(t, w.authorizeURL(func(q url.Values) { change(q); q.Set("redirect_uri", away) }))
		if resp.status != http.StatusBadRequest || resp.header.Get("Location") != "" {
			t.Errorf("%s: status %d, Location %q, want the page", name, resp.status, resp.header.Get("Location"))
		}
		resp, _ = w.get(t, w.authorizeURL(change))
		if resp.status != http.StatusFound || !strings.HasPrefix(resp.header.Get("Location"), redirectURI+"?") {
			t.Errorf("%s, loopback: status %d, Location %q, want the client told", name, resp.status, resp.header.Get("Location"))
		}
	}
	resp, _ := w.get(t, w.authorizeURL(func(q url.Values) { q.Set("state", long) }))
	if resp.status != http.StatusBadRequest || resp.header.Get("Location") != "" {
		t.Errorf("a state too long: status %d, want the page", resp.status)
	}
	if len(w.store.PendingRequests()) != 0 {
		t.Fatal("a refused request was parked")
	}
	resp, _ = w.get(t, w.authorizeURL(func(q url.Values) { q.Set("state", long[1:]); q.Set("redirect_uri", away) }))
	if resp.status != http.StatusSeeOther {
		t.Fatalf("a request with the longest state: status %d", resp.status)
	}
	// Once the owner has decided, the client is told wherever it is.
	pending := w.store.PendingRequests()[0]
	if err := w.store.Decide(t.Context(), pending.UserCode, false, "", admin); err != nil {
		t.Fatal(err)
	}
	resp, _ = w.get(t, resp.header.Get("Location"))
	if !strings.HasPrefix(resp.header.Get("Location"), away+"?") {
		t.Fatalf("after the denial: %d %q", resp.status, resp.header.Get("Location"))
	}
	for i := 0; ; i++ {
		resp, _ = w.get(t, w.authorizeURL(func(q url.Values) { q.Set("redirect_uri", away) }))
		if resp.status != http.StatusSeeOther {
			break
		}
		if i > oauth.MaxPending {
			t.Fatal("the waiting requests are not bounded")
		}
	}
	if resp.status != http.StatusBadRequest || resp.header.Get("Location") != "" {
		t.Fatalf("too many waiting: status %d, Location %q, want the page", resp.status, resp.header.Get("Location"))
	}
}

func TestARedirectAddressOfAnyLengthIsNotKept(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	// The port of a loopback address is the client's to choose.
	resp, _ := w.get(t, w.authorizeURL(func(q url.Values) {
		q.Set("redirect_uri", "http://127.0.0.1:"+strings.Repeat("0", 4096)+"1/callback")
	}))
	if resp.status != http.StatusBadRequest || len(w.store.PendingRequests()) != 0 {
		t.Fatalf("status %d, %d parked", resp.status, len(w.store.PendingRequests()))
	}
}

// A refresh names this server or nothing, and one that comes too often is
// told to come back, not to sign in again.
func TestRefreshAnswersAnotherResourceAndTooMany(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	w.store.Serve(resource)
	token := w.tokens(t, rules.ProfileLocal).RefreshToken
	form := url.Values{"grant_type": {"refresh_token"}, "client_id": {clientID}, "refresh_token": {token}, "resource": {"https://other.example/mcp"}}
	if resp, body := w.postToken(t, form); resp.status != http.StatusBadRequest || body["error"] != "invalid_target" {
		t.Fatalf("another resource: %d %v", resp.status, body)
	}
	// What a client's URL type makes of the address is the same address.
	form.Set("resource", strings.Replace(w.server.Resource(), "http://", "HTTP://", 1))
	for range oauth.MaxRefreshes {
		resp, body := w.postToken(t, form)
		if resp.status != http.StatusOK {
			t.Fatalf("refresh: %d %v", resp.status, body)
		}
		form.Set("refresh_token", body["refresh_token"].(string))
	}
	resp, body := w.postToken(t, form)
	if resp.status != http.StatusTooManyRequests || body["error"] != "temporarily_unavailable" || resp.header.Get("Retry-After") == "" {
		t.Fatalf("one refresh too many: %d %v, Retry-After %q", resp.status, body, resp.header.Get("Retry-After"))
	}
	w.clock.Advance(oauth.RefreshWindow)
	if resp, body := w.postToken(t, form); resp.status != http.StatusOK {
		t.Fatalf("the same token a minute later: %d %v", resp.status, body)
	}
}

func TestTokenEndpointRefusesBadRequests(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	cases := map[string]struct {
		form url.Values
		want string
	}{
		"unknown code":       {url.Values{"grant_type": {"authorization_code"}, "code": {"nope"}, "client_id": {clientID}, "code_verifier": {verifier}}, "invalid_grant"},
		"unknown refresh":    {url.Values{"grant_type": {"refresh_token"}, "refresh_token": {"nope"}, "client_id": {clientID}}, "invalid_grant"},
		"password grant":     {url.Values{"grant_type": {"password"}, "username": {"a"}, "password": {"b"}}, "unsupported_grant_type"},
		"client credentials": {url.Values{"grant_type": {"client_credentials"}}, "unsupported_grant_type"},
		"repeated parameter": {url.Values{"grant_type": {"authorization_code"}, "code": {"a", "b"}}, "invalid_request"},
	}
	for name, c := range cases {
		resp, body := w.postToken(t, c.form)
		if resp.status != http.StatusBadRequest || body["error"] != c.want || resp.header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d %v", name, resp.status, body)
		}
	}
}

// Every page states its own colours for the light and the dark scheme, and
// uses no colour outside them: a fixed dark text on whatever lies behind
// the frame in Home Assistant is not readable.
func TestEveryPageSetsItsColoursForLightAndDark(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	waitURL, _ := w.start(t)
	_, waiting := w.get(t, waitURL)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, w.authorizeURL(func(q url.Values) { q.Set("client_id", "https://unknown.example/c") }), http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	_, refused := w.do(t, req)

	fixed := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`)
	for name, page := range map[string]string{"waiting": waiting, "refused": refused} {
		style, _, ok := strings.Cut(page, "</style>")
		if !ok {
			t.Errorf("%s: the page has no style", name)
			continue
		}
		for _, want := range []string{"color-scheme:light dark", "prefers-color-scheme:dark", "background:var(--bg)", "color:var(--fg)"} {
			if !strings.Contains(style, want) {
				t.Errorf("%s: the style lacks %q", name, want)
			}
		}
		// Colours are named once, in the two schemes; everything after uses them.
		_, rest, _ := strings.Cut(style, "html,body{")
		if found := fixed.FindString(rest); found != "" {
			t.Errorf("%s: fixed colour %s outside the two schemes", name, found)
		}
		if strings.Contains(page[len(style):], "style=") {
			t.Errorf("%s: an element sets its own style", name)
		}
	}
}

// The server takes grants for its own address only: one approved before the
// public address changed is refused at the token endpoint.
func TestAServerUnderAnotherAddressRefusesTheEarlierGrants(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	w.store.Serve(resource)
	form := url.Values{"grant_type": {"refresh_token"}, "client_id": {clientID}, "refresh_token": {w.tokens(t, rules.ProfileLocal).RefreshToken}}
	oauth.NewServer(w.store, fakeFetcher{}, "https://moved.example", slog.New(slog.DiscardHandler))
	if resp, body := w.postToken(t, form); resp.status != http.StatusBadRequest || body["error"] != "invalid_grant" {
		t.Fatalf("under another address: %d %v, want invalid_grant", resp.status, body)
	}
	oauth.NewServer(w.store, fakeFetcher{}, strings.TrimSuffix(resource, oauth.PathMCP), slog.New(slog.DiscardHandler))
	if resp, body := w.postToken(t, form); resp.status != http.StatusOK {
		t.Fatalf("under its own address: %d %v", resp.status, body)
	}
}
