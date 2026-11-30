// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package oauth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/oauth"
	"github.com/SukramJ/ha-airlock/internal/panel"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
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
	public  *httptest.Server
	consent *httptest.Server
	server  *oauth.Server
	client  *http.Client
	halt    *fakeSwitch
	actions *approval.Store
	states  *fakeStates
	made    *fakeChanges
	rules   *rulestore.Store
	guard   *panel.Guard
	log     *logBuffer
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

// fakeChanges is a journal with what it was given, and remembers what it
// was asked to undo.
type fakeChanges struct {
	list   []changes.Change
	undone []string
	err    error
}

func (f *fakeChanges) List() []changes.Change { return f.list }

func (f *fakeChanges) Undo(_ context.Context, id, by string) error {
	f.undone = append(f.undone, id+" by "+by)
	return f.err
}

// fakeStates answers with the states it was given, or fails.
type fakeStates struct {
	states map[string]string
	fail   bool
	asked  [][]string
}

func (f *fakeStates) States(_ context.Context, ids []string) (map[string]string, error) {
	f.asked = append(f.asked, ids)
	if f.fail {
		return nil, errors.New("core is away")
	}
	return f.states, nil
}

// fakeSwitch is a kill switch that remembers who operated it.
type fakeSwitch struct {
	engaged bool
	by      []string
}

func (f *fakeSwitch) Engaged() bool { return f.engaged }

func (f *fakeSwitch) Set(_ context.Context, engage bool, by string) error {
	f.engaged = engage
	f.by = append(f.by, by)
	return nil
}

func newWeb(t *testing.T) *web {
	t.Helper()
	return newWebWith(t, nil)
}

// newWebWith is newWeb with a step on the data directory before the rule
// store is opened from it.
func newWebWith(t *testing.T, prepare func(dir string)) *web {
	t.Helper()
	w := &web{fixture: newFixture(t), log: &logBuffer{}}
	if prepare != nil {
		prepare(w.dir)
	}
	logger := slog.New(slog.NewTextHandler(w.log, nil))

	publicMux := http.NewServeMux()
	w.public = httptest.NewServer(publicMux)
	t.Cleanup(w.public.Close)
	w.server = oauth.NewServer(w.store, fakeFetcher{}, w.public.URL, logger)
	w.server.Register(publicMux)

	w.halt = &fakeSwitch{}
	w.actions = approval.New(w.auditLog, nil, time.Now)
	w.states = &fakeStates{states: map[string]string{}}
	w.made = &fakeChanges{}
	ruleSet, err := rulestore.Open(context.Background(), filepath.Join(w.dir, "rules.json"), w.auditLog)
	if err != nil {
		t.Fatalf("rules: %v", err)
	}
	w.rules = ruleSet
	w.guard, err = panel.NewGuard(logger)
	if err != nil {
		t.Fatalf("guard: %v", err)
	}
	consent, err := oauth.NewConsent(w.store, w.halt, w.auditLog, w.actions, w.states, w.made, w.rules, w.guard, nil, logger)
	if err != nil {
		t.Fatalf("consent: %v", err)
	}
	consentMux := http.NewServeMux()
	consent.Register(consentMux)
	w.consent = httptest.NewServer(consentMux)
	t.Cleanup(w.consent.Close)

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

// asAdmin sends a request to the consent page the way the Supervisor does.
func (w *web) asAdmin(t *testing.T, method, path string, form url.Values) (resp reply, body string) {
	t.Helper()
	return w.consentRequest(t, method, path, form, admin, "system-admin,system-users")
}

func (w *web) consentRequest(t *testing.T, method, path string, form url.Values, userID, groups string) (resp reply, body string) {
	t.Helper()
	var payload io.Reader = http.NoBody
	if form != nil {
		payload = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(context.Background(), method, w.consent.URL+path, payload)
	if err != nil {
		t.Fatal(err)
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if userID != "" {
		req.Header.Set("X-Remote-User-Id", userID)
	}
	if groups != "" {
		req.Header.Set("X-Remote-User-Groups", groups)
	}
	return w.do(t, req)
}

var (
	codePattern = regexp.MustCompile(`[A-Z2-9]{4}-[A-Z2-9]{4}`)
	csrfPattern = regexp.MustCompile(`name="csrf" value="([^"]+)"`)
)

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

func (w *web) csrf(t *testing.T) string {
	t.Helper()
	_, body := w.asAdmin(t, http.MethodGet, "/", nil)
	m := csrfPattern.FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("the consent page has no form token:\n%s", body)
	}
	return m[1]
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

func TestApprovalInTheConsentPageLetsTheWaitingBrowserFinish(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	waitURL, userCode := w.start(t)

	_, page := w.asAdmin(t, http.MethodGet, "/", nil)
	if !strings.Contains(page, userCode) || !strings.Contains(page, "client.example") || !strings.Contains(page, "127.0.0.1:33418") {
		t.Fatalf("the consent page does not show the request:\n%s", page)
	}
	if strings.Contains(page, "Test <Client>") || !strings.Contains(page, "Test &lt;Client&gt;") {
		t.Fatal("the client's name is not escaped on the consent page")
	}
	resp, _ := w.asAdmin(t, http.MethodPost, "/decide", url.Values{
		"csrf": {w.csrf(t)}, "code": {userCode}, "action": {"approve"}, "profile": {rules.ProfileLocal},
	})
	if resp.status != http.StatusOK {
		t.Fatalf("decide: status %d", resp.status)
	}

	resp, _ = w.get(t, waitURL)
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
	w.asAdmin(t, http.MethodPost, "/decide", url.Values{"csrf": {w.csrf(t)}, "code": {userCode}, "action": {"deny"}})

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

func TestConsentPageServesAdministratorsOnly(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	_, userCode := w.start(t)
	token := w.csrf(t)
	approve := url.Values{"csrf": {token}, "code": {userCode}, "action": {"approve"}, "profile": {rules.ProfileLocal}}

	callers := map[string][2]string{
		"no user":          {"", ""},
		"user, no groups":  {"some-user", ""},
		"user, not admin":  {"some-user", "system-users"},
		"groups, no user":  {"", "system-admin"},
		"admin-like group": {"some-user", "not-system-admin,system-admins"},
	}
	for name, c := range callers {
		if resp, _ := w.consentRequest(t, http.MethodGet, "/", nil, c[0], c[1]); resp.status != http.StatusForbidden {
			t.Errorf("%s: page status %d, want 403", name, resp.status)
		}
		if resp, _ := w.consentRequest(t, http.MethodPost, "/decide", approve, c[0], c[1]); resp.status != http.StatusForbidden {
			t.Errorf("%s: decide status %d, want 403", name, resp.status)
		}
	}
	if pending := w.store.PendingRequests(); len(pending) != 1 {
		t.Fatalf("the request was decided by someone who is not an administrator: %+v", pending)
	}
}

func TestConsentFormsNeedThePagesOwnToken(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	_, userCode := w.start(t)

	for name, token := range map[string]string{"missing": "", "wrong": "not-the-token"} {
		resp, _ := w.asAdmin(t, http.MethodPost, "/decide", url.Values{
			"csrf": {token}, "code": {userCode}, "action": {"approve"}, "profile": {rules.ProfileLocal},
		})
		if resp.status != http.StatusForbidden {
			t.Errorf("%s token: status %d, want 403", name, resp.status)
		}
	}
	if len(w.store.PendingRequests()) != 1 {
		t.Fatal("a forged form decided the request")
	}
}

func TestRefusedFormIsLoggedWithItsReason(t *testing.T) {
	t.Parallel()
	const changeID, forged = "change-to-undo-7f3a", "forged-token-91c2"
	for _, tc := range []struct {
		reason, user, groups string
		form                 url.Values
		status               int
	}{
		{"not administrator", "plain-user", "system-users", url.Values{"csrf": {forged}, "id": {changeID}}, http.StatusForbidden},
		{"unreadable form", admin, "system-admin", url.Values{"csrf": {forged}, "id": {changeID}, "pad": {strings.Repeat("x", 5<<10)}}, http.StatusBadRequest},
		{"csrf mismatch", admin, "system-admin", url.Values{"csrf": {forged}, "id": {changeID}}, http.StatusForbidden},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			t.Parallel()
			w := newWeb(t)

			resp, _ := w.consentRequest(t, http.MethodPost, "/undo", tc.form, tc.user, tc.groups)

			if resp.status != tc.status {
				t.Fatalf("status %d, want %d", resp.status, tc.status)
			}
			if len(w.made.undone) != 0 {
				t.Fatalf("a refused form undid a change: %v", w.made.undone)
			}
			got := w.log.String()
			want := []string{"level=WARN", `msg="form refused"`, `reason="` + tc.reason + `"`, "path=/undo", "user=" + tc.user}
			for _, part := range want {
				if !strings.Contains(got, part) {
					t.Fatalf("no log line for %s: %q missing from\n%s", tc.reason, part, got)
				}
			}
			for _, secret := range []string{forged, changeID} {
				if strings.Contains(got, secret) {
					t.Fatalf("the log carries a form value %q:\n%s", secret, got)
				}
			}
		})
	}
}

func TestAcceptedFormIsNotLoggedAsRefused(t *testing.T) {
	t.Parallel()
	w := newWeb(t)

	resp, _ := w.asAdmin(t, http.MethodPost, "/undo", url.Values{"csrf": {w.csrf(t)}, "id": {"some-change"}})

	if resp.status != http.StatusOK || len(w.made.undone) != 1 {
		t.Fatalf("status %d, undone %v", resp.status, w.made.undone)
	}
	if got := w.log.String(); strings.Contains(got, "form refused") {
		t.Fatalf("an accepted form was logged as refused:\n%s", got)
	}
}

func TestRevokingOnTheConsentPageEndsAccess(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	tokens := w.tokens(t, rules.ProfileLocal)
	grant := w.store.Grants()[0]

	resp, body := w.asAdmin(t, http.MethodPost, "/revoke", url.Values{"csrf": {w.csrf(t)}, "grant": {grant.ID}})

	if resp.status != http.StatusOK || !strings.Contains(body, "Access revoked") {
		t.Fatalf("revoke: %d\n%s", resp.status, body)
	}
	if _, err := w.server.Verifier()(context.Background(), tokens.AccessToken, nil); err == nil {
		t.Fatal("the access token works after revocation")
	}
}

func TestKillSwitchIsOperatedFromTheConsentPageByAnAdministrator(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	token := w.csrf(t)

	resp, body := w.asAdmin(t, http.MethodPost, "/halt", url.Values{"csrf": {token}, "action": {"engage"}})
	if resp.status != http.StatusOK || !w.halt.engaged || !strings.Contains(body, "ha-airlock is halted") {
		t.Fatalf("engage: status %d, engaged %t", resp.status, w.halt.engaged)
	}
	resp, body = w.asAdmin(t, http.MethodPost, "/halt", url.Values{"csrf": {token}, "action": {"release"}})
	if resp.status != http.StatusOK || w.halt.engaged || strings.Contains(body, "ha-airlock is halted") {
		t.Fatalf("release: status %d, engaged %t", resp.status, w.halt.engaged)
	}
	if len(w.halt.by) != 2 || w.halt.by[0] != admin {
		t.Fatalf("operated by %v", w.halt.by)
	}

	// Not an administrator, and an administrator without the page's token.
	if resp, _ := w.consentRequest(t, http.MethodPost, "/halt", url.Values{"csrf": {token}, "action": {"engage"}}, "some-user", "system-users"); resp.status != http.StatusForbidden {
		t.Errorf("non-administrator: status %d, want 403", resp.status)
	}
	if resp, _ := w.asAdmin(t, http.MethodPost, "/halt", url.Values{"csrf": {"wrong"}, "action": {"engage"}}); resp.status != http.StatusForbidden {
		t.Errorf("forged form: status %d, want 403", resp.status)
	}
	if w.halt.engaged {
		t.Fatal("the kill switch was operated without authority")
	}
}

const hallwayRules = `{"version":1,"rules":[{"id":"hallway","name":"Hallway <switches>","enabled":true,"clients":{},` +
	`"subject":{"areas":["hallway"]},"except":{},"classes":["control"],"effect":"ask"}]}`

func TestRulesAreEditedOnTheConsentPageByAnAdministratorAndRecorded(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	token := w.csrf(t)
	_, body := w.asAdmin(t, http.MethodGet, "/", nil)
	base := w.rules.View().Hash
	if !strings.Contains(body, `name="base" value="`+base+`"`) || !strings.Contains(body, "read-everything") {
		t.Fatalf("the page does not show the rules in force with their hash:\n%s", body)
	}

	resp, body := w.asAdmin(t, http.MethodPost, "/rules", url.Values{"csrf": {token}, "base": {base}, "rules": {hallwayRules}})
	if resp.status != http.StatusOK || !strings.Contains(body, "Applied") {
		t.Fatalf("apply: status %d\n%s", resp.status, body)
	}
	if strings.Contains(body, "<switches>") {
		t.Fatal("a rule's name reached the page unescaped")
	}
	set, err := w.rules.Current()
	if err != nil || len(set) != 1 || set[0].ID != "hallway" {
		t.Fatalf("rules after apply: %+v, %v", set, err)
	}
	page, err := w.auditLog.Read(context.Background(), 0, 1)
	if err != nil || page.Records[0].Event != rulestore.Event || page.Records[0].Approver != admin || page.Records[0].RulesHash != w.rules.View().Hash {
		t.Fatalf("newest audit record = %+v, %v", page.Records[0], err)
	}

	// The same edit again is made from a set that is no longer in force.
	if _, body := w.asAdmin(t, http.MethodPost, "/rules", url.Values{"csrf": {token}, "base": {base}, "rules": {hallwayRules}}); !strings.Contains(body, "Nothing changed") {
		t.Fatalf("a stale edit was not refused:\n%s", body)
	}
	allowConfigure := strings.Replace(strings.Replace(hallwayRules, `"control"`, `"configure:helper"`, 1), `"ask"`, `"allow"`, 1)
	if _, body := w.asAdmin(t, http.MethodPost, "/rules", url.Values{"csrf": {token}, "base": {w.rules.View().Hash}, "rules": {allowConfigure}}); !strings.Contains(body, "does not accept the effect allow") {
		t.Fatalf("a rule the engine refuses was not explained:\n%s", body)
	}
	if set, _ := w.rules.Current(); len(set) != 1 || set[0].Effect != rules.Ask {
		t.Fatalf("a refused edit took effect: %+v", set)
	}
}

func TestRulesAreNotChangedWithoutAnAdministratorOrThePagesToken(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	token := w.csrf(t)
	before := w.rules.View().Hash
	form := func(csrf string) url.Values {
		return url.Values{"csrf": {csrf}, "base": {before}, "rules": {hallwayRules}}
	}

	for name, c := range map[string][2]string{"no user": {"", ""}, "not admin": {"some-user", "system-users"}} {
		if resp, _ := w.consentRequest(t, http.MethodPost, "/rules", form(token), c[0], c[1]); resp.status != http.StatusForbidden {
			t.Errorf("%s: status %d, want 403", name, resp.status)
		}
	}
	for _, path := range []string{"/rules", "/rules/reset", "/rules/accept"} {
		if resp, _ := w.asAdmin(t, http.MethodPost, path, form("wrong")); resp.status != http.StatusForbidden {
			t.Errorf("%s with a forged token: status %d, want 403", path, resp.status)
		}
	}
	if w.rules.View().Hash != before {
		t.Fatal("the rules were changed without authority")
	}
}

func TestBrokenRulesAreShownWithAcceptAndReset(t *testing.T) {
	t.Parallel()
	// A file no change on the page wrote: the audit log records none.
	w := newWebWith(t, func(dir string) {
		if err := os.WriteFile(filepath.Join(dir, "rules.json"), []byte(hallwayRules), 0o600); err != nil {
			t.Fatal(err)
		}
	})
	broken := w.rules
	token := w.csrf(t)

	_, body := w.asAdmin(t, http.MethodGet, "/", nil)
	shown := broken.View().Hash
	if !strings.Contains(body, "Every tool call is refused") || !strings.Contains(body, `name="shown" value="`+shown+`"`) ||
		!strings.Contains(body, "hallway") || strings.Contains(body, "<switches>") || strings.Contains(body, `action="rules"`) {
		t.Fatalf("the page does not show the broken rules for a decision, or still offers the editor:\n%s", body)
	}

	if _, body := w.asAdmin(t, http.MethodPost, "/rules/accept", url.Values{"csrf": {token}, "shown": {shown}}); !strings.Contains(body, "Accepted") {
		t.Fatalf("accept:\n%s", body)
	}
	if set, err := broken.Current(); err != nil || len(set) != 1 || set[0].ID != "hallway" {
		t.Fatalf("rules after accept: %+v, %v", set, err)
	}
	if _, body := w.asAdmin(t, http.MethodPost, "/rules/reset", url.Values{"csrf": {token}}); !strings.Contains(body, "Nothing changed: the stored rules are in order") {
		t.Fatalf("reset of rules in order:\n%s", body)
	}
}

func TestAuditPageShowsTheLogToAdministratorsOnly(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	w.tokens(t, rules.ProfileLocal)

	resp, body := w.asAdmin(t, http.MethodGet, "/audit", nil)
	if resp.status != http.StatusOK || !strings.Contains(body, "client_approved") || !strings.Contains(body, "by "+admin) {
		t.Fatalf("audit page: status %d\n%s", resp.status, body)
	}
	if !strings.Contains(body, "The chain holds") || strings.Contains(body, "not intact") {
		t.Fatalf("the page does not report an intact log:\n%s", body)
	}
	if csp := resp.header.Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'none'") || resp.header.Get("Cache-Control") != "no-store" {
		t.Fatalf("headers: %v", resp.header)
	}

	for name, c := range map[string][2]string{"no user": {"", ""}, "not admin": {"some-user", "system-users"}} {
		if resp, body := w.consentRequest(t, http.MethodGet, "/audit", nil, c[0], c[1]); resp.status != http.StatusForbidden || strings.Contains(body, "client_approved") {
			t.Errorf("%s: status %d, want 403 and no record", name, resp.status)
		}
	}
	if resp, _ := w.asAdmin(t, http.MethodGet, "/audit?before=newest", nil); resp.status != http.StatusBadRequest {
		t.Errorf("a record number that is none: status %d, want 400", resp.status)
	}
}

// What the log holds was written by clients and by Home Assistant; the page
// must show it as text.
func TestAuditPageShowsRecordedTextAsTextNotAsMarkup(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	hostile := `<script>alert(1)</script><img src=x onerror=alert(2)>`
	_, err := w.auditLog.Append(context.Background(), audit.Entry{
		Event: "tool_call", Client: hostile, Tool: hostile, Decision: hostile, Approver: hostile, Result: hostile,
		Arguments: json.RawMessage(`{"q":"</code><script>alert(3)</script>"}`),
	})
	if err != nil {
		t.Fatalf("append: %v", err)
	}

	_, body := w.asAdmin(t, http.MethodGet, "/audit", nil)

	if strings.Contains(body, "<script") || strings.Contains(body, "<img") {
		t.Fatalf("recorded text reached the page as markup:\n%s", body)
	}
	if !strings.Contains(body, "&lt;script&gt;alert(1)") || !strings.Contains(body, "alert(3)") {
		t.Fatalf("the record is not shown:\n%s", body)
	}
}

func TestAuditPageLeadsBackThroughOlderRecords(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	// The first record is the rule set the store created.
	for range 129 {
		if _, err := w.auditLog.Append(context.Background(), audit.Entry{Event: "tool_call", Tool: "system_log_list"}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}

	_, newest := w.asAdmin(t, http.MethodGet, "/audit", nil)
	if !strings.Contains(newest, "<td>130</td>") || !strings.Contains(newest, "<td>31</td>") || strings.Contains(newest, "<td>30</td>") {
		t.Fatalf("the newest page does not hold records 130 to 31:\n%s", newest)
	}
	if !strings.Contains(newest, `href="audit?before=31"`) {
		t.Fatalf("the newest page has no link to older records:\n%s", newest)
	}
	_, older := w.asAdmin(t, http.MethodGet, "/audit?before=31", nil)
	if !strings.Contains(older, "<td>30</td>") || !strings.Contains(older, "<td>1</td>") || strings.Contains(older, "<td>31</td>") || strings.Contains(older, "Older records") {
		t.Fatalf("the older page does not hold records 30 to 1 and nothing else:\n%s", older)
	}
}

func TestAuditPageShortensLongArguments(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	long := `{"q":"` + strings.Repeat("ä", 600) + `END"}`
	if _, err := w.auditLog.Append(context.Background(), audit.Entry{Event: "tool_call", Arguments: json.RawMessage(long)}); err != nil {
		t.Fatalf("append: %v", err)
	}
	_, body := w.asAdmin(t, http.MethodGet, "/audit", nil)
	if strings.Contains(body, "END") || !strings.Contains(body, "ää …") || strings.Contains(body, "\uFFFD") {
		t.Fatalf("long arguments are not shortened cleanly:\n%s", body)
	}
}

func TestAuditPageSaysWhenTheLogIsNotIntact(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	w.tokens(t, rules.ProfileLocal)
	if _, err := w.auditLog.Append(context.Background(), audit.Entry{Event: "tool_call", Tool: "last_tool"}); err != nil {
		t.Fatalf("append: %v", err)
	}
	data, err := os.ReadFile(w.auditPath)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.SplitAfter(strings.TrimSuffix(string(data), "\n"), "\n")
	if err := os.WriteFile(w.auditPath, []byte(strings.Join(lines[:len(lines)-1], "")), 0o600); err != nil {
		t.Fatal(err)
	}

	resp, body := w.asAdmin(t, http.MethodGet, "/audit", nil)

	if resp.status != http.StatusOK || !strings.Contains(body, "The audit log is not intact") || strings.Contains(body, "The chain holds") {
		t.Fatalf("status %d\n%s", resp.status, body)
	}
	if !strings.Contains(body, "client_approved") || strings.Contains(body, "last_tool") {
		t.Fatalf("the page does not show exactly the records that are left:\n%s", body)
	}
}

// park puts one action before the owner and returns it.
func (w *web) park(t *testing.T, client, name string) approval.Request {
	t.Helper()
	args := json.RawMessage(`{"entity_id":"light.kitchen"}`)
	key, err := approval.Key(client, "light_turn_on", args)
	if err != nil {
		t.Fatal(err)
	}
	req := &approval.Request{
		Key: key, Client: client, Tool: "light_turn_on", Summary: "Turn on light.kitchen", Arguments: args,
		Entities: []approval.Entity{{ID: "light.kitchen", Name: name}},
	}
	if status, _, err := w.actions.Resolve(context.Background(), req); err != nil || status != approval.Waiting {
		t.Fatalf("park: status %d, %v", status, err)
	}
	pending := w.actions.Pending()
	for i := range pending {
		if pending[i].Key == key {
			return pending[i]
		}
	}
	t.Fatal("the parked action is not pending")
	return approval.Request{}
}

func (w *web) status(t *testing.T, r approval.Request) approval.Status {
	t.Helper()
	status, _, err := w.actions.Resolve(context.Background(), &r)
	if err != nil {
		t.Fatal(err)
	}
	return status
}

func TestWaitingActionIsShownAndApprovedOnThePageByAnAdministrator(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	w.tokens(t, rules.ProfileLocal)
	parked := w.park(t, clientID, `Kitchen <b>ceiling</b>`)

	_, body := w.asAdmin(t, http.MethodGet, "/", nil)
	for _, want := range []string{
		"Turn on light.kitchen", "light.kitchen — Kitchen &lt;b&gt;ceiling&lt;/b&gt;", html.EscapeString(w.store.Grants()[0].ClientName) + " (", "light_turn_on",
		`name="id" value="` + parked.ID + `"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	if strings.Contains(body, "<b>ceiling") || strings.Contains(body, parked.Key) {
		t.Fatalf("the page shows the entity name as markup, or the key:\n%s", body)
	}

	resp, body := w.asAdmin(t, http.MethodPost, "/action", url.Values{"csrf": {w.csrf(t)}, "id": {parked.ID}, "action": {"approve"}})
	if resp.status != http.StatusOK || !strings.Contains(body, "Approved. The action runs") || !strings.Contains(body, "No action is waiting") {
		t.Fatalf("approve: %d\n%s", resp.status, body)
	}
	if got := w.status(t, parked); got != approval.Approved {
		t.Fatalf("status after approval = %d", got)
	}
	if audited := w.auditText(t); !strings.Contains(audited, `"event":"action_approved"`) || !strings.Contains(audited, `"approver":"`+admin+`"`) {
		t.Fatalf("audit log:\n%s", audited)
	}
}

// Beside a waiting action the page shows what state the entity is in now,
// as text. Without an answer from Home Assistant the page still appears and
// the action can still be decided.
func TestWaitingActionShowsTheEntitysPresentState(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	w.tokens(t, rules.ProfileLocal)

	if _, body := w.asAdmin(t, http.MethodGet, "/", nil); len(w.states.asked) != 0 || strings.Contains(body, "State now") {
		t.Fatalf("states were read with nothing waiting: %v", w.states.asked)
	}

	parked := w.park(t, clientID, "Kitchen")
	w.states.states["light.kitchen"] = "<i>off</i>"
	_, body := w.asAdmin(t, http.MethodGet, "/", nil)
	if !strings.Contains(body, "<dt>State now</dt><dd>&lt;i&gt;off&lt;/i&gt;</dd>") {
		t.Fatalf("the page does not show the state as text:\n%s", body)
	}
	if got := w.states.asked; len(got) != 1 || len(got[0]) != 1 || got[0][0] != "light.kitchen" {
		t.Fatalf("states asked for = %v", got)
	}

	delete(w.states.states, "light.kitchen")
	if _, body := w.asAdmin(t, http.MethodGet, "/", nil); !strings.Contains(body, "<dt>State now</dt><dd>not known</dd>") {
		t.Fatalf("an entity without a state is not shown as such:\n%s", body)
	}

	w.states.fail = true
	resp, body := w.asAdmin(t, http.MethodGet, "/", nil)
	if resp.status != http.StatusOK || !strings.Contains(body, "<dt>State now</dt><dd>not known</dd>") || !strings.Contains(body, `value="`+parked.ID+`"`) {
		t.Fatalf("without states the action cannot be decided: %d\n%s", resp.status, body)
	}
}

// parkChange puts a configuration change before the administrator.
func (w *web) parkChange(t *testing.T, key string, change approval.Difference) {
	t.Helper()
	req := &approval.Request{
		Key: key, Client: clientID, Tool: "input_boolean_update", Summary: "Change helper input_boolean.guest",
		Arguments: json.RawMessage(`{}`), Change: &change,
	}
	if status, _, err := w.actions.Resolve(context.Background(), req); err != nil || status != approval.Waiting {
		t.Fatalf("park: status %d, %v", status, err)
	}
}

// A configuration change is shown field by field: what Home Assistant
// holds now, what the application asks for, and which fields differ. Every
// value is text, whatever it contains.
func TestWaitingChangeIsShownFieldByField(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	w.tokens(t, rules.ProfileLocal)
	w.parkChange(t, "update", approval.Difference{
		Kind: "helper", Object: "input_boolean.guest", Name: "Guests <i>",
		Before: json.RawMessage(`{"name":"Guests","icon":"mdi:account","initial":false}`),
		After:  json.RawMessage(`{"initial": false, "name":"<b>Visitors</b>"}`),
		Note:   "A note of the server.",
	})

	_, body := w.asAdmin(t, http.MethodGet, "/", nil)
	for _, want := range []string{
		"<dt>Changes</dt><dd>helper input_boolean.guest — Guests &lt;i&gt;</dd>",
		"<th>Field</th><th>Now</th><th>After</th>",
		`<tr class="changed"><td>icon</td><td><code>&#34;mdi:account&#34;</code></td><td></td></tr>`,
		`<tr><td>initial</td><td><code>false</code></td><td><code>false</code></td></tr>`,
		`<tr class="changed"><td>name</td><td><code>&#34;Guests&#34;</code></td><td><code>&#34;&lt;b&gt;Visitors&lt;/b&gt;&#34;</code></td></tr>`,
		"was read from Home Assistant by ha-airlock", "A note of the server.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	if strings.Contains(body, "<b>Visitors") || strings.Contains(body, "<i>") {
		t.Fatalf("a value of the change is shown as markup:\n%s", body)
	}
}

func TestCreationAndDeletionAreShownAsSuch(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	w.tokens(t, rules.ProfileLocal)
	w.parkChange(t, "create", approval.Difference{Kind: "helper", After: json.RawMessage(`{"name":"Guests"}`)})
	w.parkChange(t, "delete", approval.Difference{Kind: "helper", Object: "input_boolean.old", Before: json.RawMessage(`{"name":"Old"}`)})
	w.parkChange(t, "odd", approval.Difference{Kind: "dashboard", Object: "test", Before: json.RawMessage(`[1]`), After: json.RawMessage(`[2]`)})

	_, body := w.asAdmin(t, http.MethodGet, "/", nil)
	for _, want := range []string{
		"<dt>Creates</dt><dd>helper</dd>", "<th>Field</th><th>—</th><th>After</th>",
		`<tr class="changed"><td>name</td><td></td><td><code>&#34;Guests&#34;</code></td></tr>`,
		"This object is new: every value in the table was chosen by the application.",
		"<dt>Deletes</dt><dd>helper input_boolean.old</dd>", "<th>Field</th><th>Now</th><th>—</th>",
		`<tr class="changed"><td>name</td><td><code>&#34;Old&#34;</code></td><td></td></tr>`,
		// A state that is not an object is one row.
		`<tr class="changed"><td>value</td><td><code>[1]</code></td><td><code>[2]</code></td></tr>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
}

// The page lists the changes that were made and lets an administrator, and
// nobody else, take back one that was made and not taken back yet.
func TestMadeChangesAreListedAndUndoneByAnAdministratorOnly(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	w.tokens(t, rules.ProfileLocal)
	if _, body := w.asAdmin(t, http.MethodGet, "/", nil); !strings.Contains(body, "No configuration was changed through ha-airlock.") {
		t.Fatal("an empty journal is not shown as such")
	}
	at := time.Date(2026, 11, 13, 9, 30, 0, 0, time.UTC)
	w.made.list = []changes.Change{
		{ID: "c3", Time: at, Client: clientID, Tool: "input_boolean_update", Kind: "helper", Object: "input_boolean.guest", Before: json.RawMessage(`{"name":"<b>Old</b>"}`), After: json.RawMessage(`{"name":"New"}`)},
		{ID: "c2", Time: at, Client: clientID, Tool: "input_boolean_create", Kind: "helper", Object: "input_boolean.x", After: json.RawMessage(`{"name":"X"}`), Undone: &changes.Undo{By: admin, Time: at}},
		{ID: "c1", Time: at, Client: clientID, Tool: "input_boolean_delete", Kind: "helper", Object: "input_boolean.y", Before: json.RawMessage(`{"name":"Y"}`), Failed: "home assistant <refused>"},
	}

	_, body := w.asAdmin(t, http.MethodGet, "/", nil)
	for _, want := range []string{
		"<strong>Changed helper input_boolean.guest</strong>", "<dd>2026-11-13 09:30</dd>", "<dd>input_boolean_update</dd>",
		`<tr class="changed"><td>name</td><td><code>&#34;&lt;b&gt;Old&lt;/b&gt;&#34;</code></td><td><code>&#34;New&#34;</code></td></tr>`,
		"<strong>Created helper input_boolean.x</strong>", "— undone 2026-11-13 09:30",
		"<strong>Deleted helper input_boolean.y</strong>", "— not made: home assistant &lt;refused&gt;",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	// Only the change that was made and not taken back has the button.
	if n := strings.Count(body, `action="undo"`); n != 1 || !strings.Contains(body, `name="id" value="c3"`) {
		t.Fatalf("%d undo forms on the page, want one, for c3", n)
	}

	token := w.csrf(t)
	if resp, _ := w.asAdmin(t, http.MethodPost, "/undo", url.Values{"csrf": {"not-the-token"}, "id": {"c3"}}); resp.status != http.StatusForbidden {
		t.Errorf("forged form: status %d, want 403", resp.status)
	}
	if resp, _ := w.consentRequest(t, http.MethodPost, "/undo", url.Values{"csrf": {token}, "id": {"c3"}}, "some-user", "system-users"); resp.status != http.StatusForbidden {
		t.Errorf("non-administrator: status %d, want 403", resp.status)
	}
	if len(w.made.undone) != 0 {
		t.Fatalf("a change was undone without an administrator's own form: %v", w.made.undone)
	}

	resp, body := w.asAdmin(t, http.MethodPost, "/undo", url.Values{"csrf": {w.csrf(t)}, "id": {"c3"}})
	if resp.status != http.StatusOK || !strings.Contains(body, "Undone. The object is as it was before the change.") ||
		len(w.made.undone) != 1 || w.made.undone[0] != "c3 by "+admin {
		t.Fatalf("undo: %d, undone %v", resp.status, w.made.undone)
	}

	w.made.err = errors.New("the object has <changed> since; nothing was undone")
	if _, body := w.asAdmin(t, http.MethodPost, "/undo", url.Values{"csrf": {w.csrf(t)}, "id": {"c3"}}); !strings.Contains(body, "Not undone: the object has &lt;changed&gt; since; nothing was undone") {
		t.Fatalf("a refused undo is not reported:\n%s", body)
	}
}

func TestActionIsDeniedOnThePage(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	parked := w.park(t, clientID, "")

	resp, body := w.asAdmin(t, http.MethodPost, "/action", url.Values{"csrf": {w.csrf(t)}, "id": {parked.ID}, "action": {"deny"}})

	if resp.status != http.StatusOK || !strings.Contains(body, "Denied. The action does not run") {
		t.Fatalf("deny: %d\n%s", resp.status, body)
	}
	if got := w.status(t, parked); got != approval.Denied {
		t.Fatalf("status after denial = %d", got)
	}
	// Anything but the word approve is a denial, and a request is decided once.
	_, body = w.asAdmin(t, http.MethodPost, "/action", url.Values{"csrf": {w.csrf(t)}, "id": {parked.ID}, "action": {"approve"}})
	if !strings.Contains(body, "expired or was already decided") || w.status(t, parked) != approval.Denied {
		t.Fatalf("a decided action was decided again:\n%s", body)
	}
}

func TestActionIsDecidedOnlyByAnAdministratorThroughThePagesOwnForm(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	parked := w.park(t, clientID, "")
	token := w.csrf(t)
	form := func(csrf string) url.Values {
		return url.Values{"csrf": {csrf}, "id": {parked.ID}, "action": {"approve"}}
	}

	if resp, _ := w.consentRequest(t, http.MethodPost, "/action", form(token), "some-user", "system-users"); resp.status != http.StatusForbidden {
		t.Errorf("non-administrator: status %d, want 403", resp.status)
	}
	if resp, _ := w.consentRequest(t, http.MethodPost, "/action", form(token), "", ""); resp.status != http.StatusForbidden {
		t.Errorf("nobody: status %d, want 403", resp.status)
	}
	if resp, _ := w.asAdmin(t, http.MethodPost, "/action", form("not-the-token")); resp.status != http.StatusForbidden {
		t.Errorf("forged form: status %d, want 403", resp.status)
	}
	if got := w.status(t, parked); got != approval.Waiting {
		t.Fatalf("the action was decided: status %d", got)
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
	_, consent := w.asAdmin(t, http.MethodGet, "/", nil)
	_, auditView := w.asAdmin(t, http.MethodGet, "/audit", nil)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, w.authorizeURL(func(q url.Values) { q.Set("client_id", "https://unknown.example/c") }), http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	_, refused := w.do(t, req)

	fixed := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`)
	for name, page := range map[string]string{"waiting": waiting, "consent": consent, "audit": auditView, "refused": refused} {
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

// A list the owner's rules filtered shows how many items they left out.
func TestAuditPageCountsWhatAListLeftOut(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	for _, e := range []audit.Entry{
		{Event: "tool_call", Tool: "entities_list", Decision: "filtered", Omitted: 3},
		{Event: "tool_call", Tool: "states_get", Decision: "allow"},
	} {
		if _, err := w.auditLog.Append(context.Background(), e); err != nil {
			t.Fatalf("append: %v", err)
		}
	}

	_, body := w.asAdmin(t, http.MethodGet, "/audit", nil)

	if !strings.Contains(body, "<td>filtered · 3 omitted</td>") || !strings.Contains(body, "<td>allow</td>") {
		t.Fatalf("the omission is not shown:\n%s", body)
	}
}

// The page says that the rules decide every tool call.
func TestPageSaysTheRulesDecide(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	_, body := w.asAdmin(t, http.MethodGet, "/", nil)
	if strings.Contains(body, "the policy still does") || !strings.Contains(body, "Every tool call is decided by them") {
		t.Fatalf("the page does not say that the rules decide:\n%s", body)
	}
}

// The forms carry the guard's token, the one the API checks: there is one
// token for the page, not one per surface.
func TestFormsCarryTheGuardsToken(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	_, body := w.asAdmin(t, http.MethodGet, "/", nil)
	if !strings.Contains(body, `name="csrf" value="`+w.guard.Token()+`"`) {
		t.Fatalf("the form token is not the guard's:\n%s", body)
	}
}
