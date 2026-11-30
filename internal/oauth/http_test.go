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
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/approval"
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

// fakeSwitch is a kill switch the page shows.
type fakeSwitch struct{ engaged bool }

func (f *fakeSwitch) Engaged() bool { return f.engaged }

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
	ruleSet, err := rulestore.Open(context.Background(), filepath.Join(w.dir, "rules.json"), w.auditLog)
	if err != nil {
		t.Fatalf("rules: %v", err)
	}
	w.rules = ruleSet
	w.guard, err = panel.NewGuard(logger)
	if err != nil {
		t.Fatalf("guard: %v", err)
	}
	consent, err := oauth.NewConsent(w.store, w.halt, w.actions, w.rules, w.guard, nil, logger)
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

// An approval, made on the new page through the store, lets the waiting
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
	before := w.rules.View().Hash
	apply := w.applyForm(t, w.csrf(t))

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
		if resp, _ := w.consentRequest(t, http.MethodPost, "/rules", apply, c[0], c[1]); resp.status != http.StatusForbidden {
			t.Errorf("%s: rules status %d, want 403", name, resp.status)
		}
	}
	if w.rules.View().Hash != before {
		t.Fatal("the rules were changed by someone who is not an administrator")
	}
}

// applyForm is the form that applies hallwayRules over the rules in force:
// accepted, it changes the rules' hash.
func (w *web) applyForm(t *testing.T, token string) url.Values {
	t.Helper()
	return url.Values{"csrf": {token}, "base": {w.rules.View().Hash}, "rules": {hallwayRules}}
}

func TestConsentFormsNeedThePagesOwnToken(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	before := w.rules.View().Hash

	for name, token := range map[string]string{"missing": "", "wrong": "not-the-token"} {
		resp, _ := w.asAdmin(t, http.MethodPost, "/rules", w.applyForm(t, token))
		if resp.status != http.StatusForbidden {
			t.Errorf("%s token: status %d, want 403", name, resp.status)
		}
	}
	if w.rules.View().Hash != before {
		t.Fatal("a forged form changed the rules")
	}
}

func TestRefusedFormIsLoggedWithItsReason(t *testing.T) {
	t.Parallel()
	const forged = "forged-token-91c2"
	form := func(w *web, pad int) url.Values {
		f := w.applyForm(t, forged)
		if pad > 0 {
			f.Set("pad", strings.Repeat("x", pad))
		}
		return f
	}
	for _, tc := range []struct {
		reason, user, groups string
		pad                  int
		status               int
	}{
		{"not administrator", "plain-user", "system-users", 0, http.StatusForbidden},
		{"unreadable form", admin, "system-admin", 2 << 20, http.StatusBadRequest},
		{"csrf mismatch", admin, "system-admin", 0, http.StatusForbidden},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			t.Parallel()
			w := newWeb(t)
			before := w.rules.View().Hash

			resp, _ := w.consentRequest(t, http.MethodPost, "/rules", form(w, tc.pad), tc.user, tc.groups)

			if resp.status != tc.status {
				t.Fatalf("status %d, want %d", resp.status, tc.status)
			}
			if w.rules.View().Hash != before {
				t.Fatal("a refused form changed the rules")
			}
			got := w.log.String()
			want := []string{"level=WARN", `msg="form refused"`, `reason="` + tc.reason + `"`, "path=/rules", "user=" + tc.user}
			for _, part := range want {
				if !strings.Contains(got, part) {
					t.Fatalf("no log line for %s: %q missing from\n%s", tc.reason, part, got)
				}
			}
			for _, secret := range []string{forged, before, "hallway"} {
				if strings.Contains(got, secret) {
					t.Fatalf("the log carries a form value %q:\n%s", secret, got)
				}
			}
		})
	}
}

// The forms other than the rule set's are bounded at 4 KiB: a larger one
// is refused before it is read.
func TestSmallFormsAreBounded(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	for _, path := range []string{"/rules/reset", "/rules/accept"} {
		form := url.Values{"csrf": {w.csrf(t)}, "shown": {w.rules.View().Hash}, "pad": {strings.Repeat("x", 5<<10)}}
		if resp, _ := w.asAdmin(t, http.MethodPost, path, form); resp.status != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", path, resp.status)
		}
	}
	if !strings.Contains(w.log.String(), `reason="unreadable form" path=/rules/reset`) {
		t.Fatalf("no refusal line:\n%s", w.log)
	}
}

// The page is not built without a kill switch to show.
func TestConsentNeedsAKillSwitch(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	if _, err := oauth.NewConsent(w.store, nil, w.actions, w.rules, w.guard, nil, slog.New(slog.DiscardHandler)); err == nil {
		t.Fatal("built without a kill switch")
	}
}

func TestAcceptedFormIsNotLoggedAsRefused(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	before := w.rules.View().Hash

	resp, _ := w.asAdmin(t, http.MethodPost, "/rules", w.applyForm(t, w.csrf(t)))

	if resp.status != http.StatusOK || w.rules.View().Hash == before {
		t.Fatalf("status %d, rules unchanged %t", resp.status, w.rules.View().Hash == before)
	}
	if got := w.log.String(); strings.Contains(got, "form refused") {
		t.Fatalf("an accepted form was logged as refused:\n%s", got)
	}
}

// The form page only counts the waiting clients and names no approved
// one; both are decided on the new page. The forms that did are gone.
func TestClientsAreCountedAndLeftToTheNewPage(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	w.tokens(t, rules.ProfileLocal)
	grant := w.store.Grants()[0]
	_, userCode := w.start(t)

	_, body := w.asAdmin(t, http.MethodGet, "/", nil)
	if !strings.Contains(body, "<strong>1 waiting.</strong> <a href=\"app\">Open the new page</a> to see and decide them.</p>\n<p><a href=\"app\">The new page</a> lists the approved applications") {
		t.Fatalf("the page does not count the waiting client:\n%s", body)
	}
	if strings.Contains(body, userCode) || strings.Contains(body, grant.ID) || strings.Contains(body, "client.example") {
		t.Fatalf("the page shows a client itself:\n%s", body)
	}
	for path, form := range map[string]url.Values{
		"/decide": {"csrf": {w.csrf(t)}, "code": {userCode}, "action": {"approve"}, "profile": {rules.ProfileLocal}},
		"/revoke": {"csrf": {w.csrf(t)}, "grant": {grant.ID}},
	} {
		if resp, _ := w.asAdmin(t, http.MethodPost, path, form); resp.status != http.StatusNotFound {
			t.Errorf("POST %s: status %d, want 404", path, resp.status)
		}
	}
	if len(w.store.PendingRequests()) != 1 || len(w.store.Grants()) != 1 {
		t.Fatal("a removed form decided or revoked")
	}
}

// The form page shows whether the kill switch is engaged and leaves it to
// the new page; the form that operated it is gone.
func TestKillSwitchIsShownAndLeftToTheNewPage(t *testing.T) {
	t.Parallel()
	w := newWeb(t)

	if _, body := w.asAdmin(t, http.MethodGet, "/", nil); strings.Contains(body, "is halted") || !strings.Contains(body, `<a href="app">The new page</a> halts every tool call.`) {
		t.Fatalf("the page does not say the switch is released:\n%s", body)
	}
	w.halt.engaged = true
	_, body := w.asAdmin(t, http.MethodGet, "/", nil)
	if !strings.Contains(body, `<strong>ha-airlock is halted.</strong> Every tool call is refused. <a href="app">Open the new page</a> to release it.`) {
		t.Fatalf("the page does not say the switch is engaged:\n%s", body)
	}
	if strings.Contains(body, `action="halt"`) {
		t.Fatalf("the page still carries the halt form:\n%s", body)
	}
	for _, action := range []string{"engage", "release"} {
		if resp, _ := w.asAdmin(t, http.MethodPost, "/halt", url.Values{"csrf": {w.csrf(t)}, "action": {action}}); resp.status != http.StatusNotFound {
			t.Errorf("POST /halt %s: status %d, want 404", action, resp.status)
		}
	}
	if !w.halt.engaged {
		t.Fatal("a removed form operated the kill switch")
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

// The form page only counts the waiting actions and sends the
// administrator to the new page, where they are shown and decided; it
// decides none itself.
func TestWaitingActionsAreCountedAndLeftToTheNewPage(t *testing.T) {
	t.Parallel()
	w := newWeb(t)
	if _, body := w.asAdmin(t, http.MethodGet, "/", nil); !strings.Contains(body, "No action is waiting") {
		t.Fatalf("an action waits on an empty store:\n%s", body)
	}
	parked := w.park(t, clientID, `Kitchen <b>ceiling</b>`)

	_, body := w.asAdmin(t, http.MethodGet, "/", nil)
	if !strings.Contains(body, "<strong>1 waiting.</strong>") || !strings.Contains(body, `<a href="app">Open the new page</a>`) {
		t.Fatalf("the page does not count the waiting action:\n%s", body)
	}
	if strings.Contains(body, "ceiling") || strings.Contains(body, parked.ID) || strings.Contains(body, "light.kitchen") {
		t.Fatalf("the page shows the waiting action itself:\n%s", body)
	}
	resp, _ := w.asAdmin(t, http.MethodPost, "/action", url.Values{"csrf": {w.csrf(t)}, "id": {parked.ID}, "action": {"approve"}})
	if resp.status != http.StatusNotFound {
		t.Fatalf("POST /action: status %d, want 404", resp.status)
	}
	if len(w.actions.Pending()) != 1 {
		t.Fatal("the action was decided")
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
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, w.authorizeURL(func(q url.Values) { q.Set("client_id", "https://unknown.example/c") }), http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	_, refused := w.do(t, req)

	fixed := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`)
	for name, page := range map[string]string{"waiting": waiting, "consent": consent, "refused": refused} {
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
