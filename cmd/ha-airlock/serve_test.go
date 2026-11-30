// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/oauth"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

const (
	publicURL       = "https://airlock.test"
	testClientID    = "https://client.test/metadata.json"
	testRedirect    = "http://127.0.0.1:41000/callback"
	testVerifier    = "a-code-verifier-that-is-long-enough-for-pkce-0123456789"
	credentialInLog = "hunter2pass"
)

// oneClient is the metadata source of the test: it knows one client and
// never touches the network.
type oneClient struct{}

func (oneClient) Fetch(_ context.Context, id string) (oauth.ClientMetadata, error) {
	if id != testClientID {
		return oauth.ClientMetadata{}, oauth.ErrInvalidClient
	}
	return oauth.ClientMetadata{ClientID: id, ClientName: "Wiring Test Client", RedirectURIs: []string{testRedirect}}, nil
}

// safeBuffer is a log sink the server and the test may use at once.
type safeBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *safeBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *safeBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// running is a server started through run, the way main starts it.
type running struct {
	home    *provisiontest.Home
	dataDir string
	// configDir is the folder the owner's policy file is read from.
	configDir string
	ingress   string
	public    string // empty when the public listener is closed
	log       *safeBuffer
}

// startServer runs "ha-airlock serve" against a stand-in Home Assistant
// and returns once its listeners are up.
func startServer(t *testing.T, optionsJSON string, peers ...netip.Addr) *running {
	t.Helper()
	return startServerIn(t, optionsJSON, nil, peers...)
}

// startServerIn is startServer with a change to the environment the server
// is started in.
func startServerIn(t *testing.T, optionsJSON string, change func(*environment), peers ...netip.Addr) *running {
	t.Helper()
	home := provisiontest.NewHome(t)
	home.CoreResults = map[string]string{"system_log/list": `[{"name":"homeassistant.components.mqtt","level":"ERROR",
		"message":["cannot connect to mqtt://user:` + credentialInLog + `@broker:1883"],"count":2}]`}
	r := &running{home: home, dataDir: t.TempDir(), configDir: t.TempDir(), log: &safeBuffer{}}
	if optionsJSON != "" {
		if err := os.WriteFile(filepath.Join(r.dataDir, "options.json"), []byte(optionsJSON), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if len(peers) == 0 {
		peers = []netip.Addr{netip.MustParseAddr("127.0.0.1")}
	}
	listening := make(chan map[string]net.Addr, 1)
	env := environment{
		supervisorURL:   home.Supervisor.URL,
		supervisorToken: provisiontest.SupervisorToken,
		coreHost:        "127.0.0.1",
		dataDir:         r.dataDir,
		configDir:       r.configDir,
		ingressAddr:     "127.0.0.1:0",
		publicAddr:      "127.0.0.1:0",
		supervisorPeers: func(context.Context) ([]netip.Addr, error) { return peers, nil },
		clientMetadata:  oneClient{},
		onListening:     func(addrs map[string]net.Addr) { listening <- addrs },
		now:             time.Now,
		sweepEvery:      sweepEvery,
	}
	if change != nil {
		change(&env)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() { done <- run(ctx, []string{"serve"}, env, r.log) }()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(15 * time.Second):
			t.Error("the server did not stop")
		}
	})
	select {
	case addrs := <-listening:
		r.ingress = "http://" + addrs["ingress"].String()
		if a, ok := addrs["public"]; ok {
			r.public = a.String()
		}
	case code := <-done:
		t.Fatalf("the server exited with %d before listening; log:\n%s", code, r.log.String())
	case <-time.After(15 * time.Second):
		t.Fatalf("the server did not start; log:\n%s", r.log.String())
	}
	return r
}

// throughProxy sends requests for the public URL to the server's public
// listener, as the owner's reverse proxy does: over plain HTTP, with the
// public host in the Host header.
type throughProxy struct {
	addr   string
	bearer string
}

func (p throughProxy) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Host = req.URL.Host
	req.URL.Scheme, req.URL.Host = "http", p.addr
	if p.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+p.bearer)
	}
	return http.DefaultTransport.RoundTrip(req)
}

func (r *running) browser() *http.Client {
	return &http.Client{
		Transport:     throughProxy{addr: r.public},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

type page struct {
	status   int
	location string
	body     string
	header   http.Header
}

func fetchPage(t *testing.T, client *http.Client, req *http.Request) page {
	t.Helper()
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", req.Method, req.URL, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return page{status: resp.StatusCode, location: resp.Header.Get("Location"), body: string(body), header: resp.Header}
}

func getPage(t *testing.T, client *http.Client, target string) page {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, target, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	return fetchPage(t, client, req)
}

// asAdmin sends a request to the ingress listener with the headers the
// Supervisor sets for an administrator.
func (r *running) asAdmin(t *testing.T, method, path string, form url.Values) page {
	t.Helper()
	var body io.Reader = http.NoBody
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(context.Background(), method, r.ingress+path, body)
	if err != nil {
		t.Fatal(err)
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	req.Header.Set("X-Remote-User-Id", "admin-user-id")
	req.Header.Set("X-Remote-User-Groups", "system-admin")
	return fetchPage(t, http.DefaultClient, req)
}

var (
	userCodeRE  = regexp.MustCompile(`[A-Z2-9]{4}-[A-Z2-9]{4}`)
	formTokenRE = regexp.MustCompile(`name="csrf" value="([^"]+)"`)
)

// authorize plays a client and its owner through the whole OAuth flow and
// returns an access token. The owner approves on the sidebar page's API,
// the only place a client is decided.
func (r *running) authorize(t *testing.T, profile string) string {
	t.Helper()
	browser, waitURL, userCode := r.startAuthorization(t)
	if decided := r.decideClient(t, userCode, true, profile); decided.status != http.StatusOK {
		t.Fatalf("decide: status %d\n%s", decided.status, decided.body)
	}

	finished := getPage(t, browser, waitURL)
	target, err := url.Parse(finished.location)
	if err != nil || finished.status != http.StatusFound || target.Query().Get("code") == "" {
		t.Fatalf("after approval: status %d, location %q", finished.status, finished.location)
	}
	form := url.Values{
		"grant_type": {"authorization_code"}, "code": {target.Query().Get("code")}, "client_id": {testClientID},
		"code_verifier": {testVerifier}, "resource": {publicURL + oauth.PathMCP},
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, publicURL+oauth.PathToken, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	issued := fetchPage(t, browser, req)
	var tokens struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal([]byte(issued.body), &tokens); err != nil || tokens.AccessToken == "" {
		t.Fatalf("token response: %d %s", issued.status, issued.body)
	}
	return tokens.AccessToken
}

// startAuthorization starts the OAuth flow as a client's browser does and
// returns the browser, the address it waits at, and the code the waiting
// page shows.
func (r *running) startAuthorization(t *testing.T) (browser *http.Client, waitURL, userCode string) {
	t.Helper()
	browser = r.browser()
	sum := sha256.Sum256([]byte(testVerifier))
	q := url.Values{
		"response_type": {"code"}, "client_id": {testClientID}, "redirect_uri": {testRedirect}, "state": {"s1"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"},
		"resource": {publicURL + oauth.PathMCP},
	}
	started := getPage(t, browser, publicURL+oauth.PathAuthorize+"?"+q.Encode())
	if started.status != http.StatusSeeOther {
		t.Fatalf("authorize: status %d\n%s", started.status, started.body)
	}
	waiting := getPage(t, browser, started.location)
	userCode = userCodeRE.FindString(waiting.body)
	if waiting.status != http.StatusOK || userCode == "" {
		t.Fatalf("waiting page: status %d\n%s", waiting.status, waiting.body)
	}
	return browser, started.location, userCode
}

func (r *running) callTool(t *testing.T, accessToken, name string) (text string, isError bool) {
	t.Helper()
	return r.callToolWith(t, accessToken, name, nil)
}

// callToolWith calls the tool with the arguments; args is whatever
// encodes to the tool's JSON arguments, so any is the encoding contract.
func (r *running) callToolWith(t *testing.T, accessToken, name string, args any) (text string, isError bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "wiring-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:             publicURL + oauth.PathMCP,
		HTTPClient:           &http.Client{Transport: throughProxy{addr: r.public, bearer: accessToken}},
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = session.Close() }()
	params := &mcp.CallToolParams{Name: name}
	if args != nil {
		params.Arguments = args
	}
	result, err := session.CallTool(ctx, params)
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}
	content, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("content is %T", result.Content[0])
	}
	return content.Text, result.IsError
}

// dismissals counts how often a notification was dismissed in the stand-in
// Home Assistant.
func (r *running) dismissals() int {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	n := 0
	for _, s := range r.home.Services {
		if s == "persistent_notification.dismiss" {
			n++
		}
	}
	return n
}

func (r *running) auditText(t *testing.T) string {
	t.Helper()
	path := filepath.Join(r.dataDir, "audit.jsonl")
	if _, err := audit.VerifyFile(path); err != nil {
		t.Fatalf("audit log does not verify: %v", err)
	}
	data, err := os.ReadFile(path) //nolint:gosec // test file below t.TempDir
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// The server as main builds it: a client that an administrator approved for
// the local profile calls a tool, and the call passes policy, redaction and
// the audit log.
func TestServedToolCallPassesAuthorizationPolicyRedactionAndAudit(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`/"}`)
	accessToken := r.authorize(t, "local")

	text, isError := r.callTool(t, accessToken, "system_log_list")

	if isError || !strings.Contains(text, "homeassistant.components.mqtt") {
		t.Fatalf("tool result: isError = %t, %s", isError, text)
	}
	if strings.Contains(text, credentialInLog) {
		t.Fatalf("a credential reached the client: %s", text)
	}
	audited := r.auditText(t)
	for _, want := range []string{
		`"event":"provisioning"`, `"event":"client_approved"`, `"approver":"admin-user-id"`,
		`"event":"tool_call"`, `"tool":"system_log_list"`, `"client":"` + testClientID + `"`, `"decision":"allow"`,
	} {
		if !strings.Contains(audited, want) {
			t.Errorf("audit log lacks %s:\n%s", want, audited)
		}
	}
	if strings.Contains(audited, credentialInLog) || strings.Contains(audited, accessToken) {
		t.Fatal("the audit log holds a credential")
	}
	if strings.Contains(r.log.String(), accessToken) || strings.Contains(r.log.String(), provisiontest.RefreshToken) {
		t.Fatal("the server log holds a token")
	}
}

// The same server, a client approved for the remote profile: the default
// policy denies it, the tool does not run, and the refusal is recorded.
func TestServedToolCallIsRefusedForAProfileNoRuleOpens(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.setRules(t, strings.Replace(readEverything, `"clients":{}`, `"clients":{"profile":"local"}`, 1))
	accessToken := r.authorize(t, "remote")

	text, isError := r.callTool(t, accessToken, "system_log_list")

	if !isError || !strings.Contains(text, "rules do not allow") {
		t.Fatalf("tool result: isError = %t, %s", isError, text)
	}
	r.home.Mu.Lock()
	reached := len(r.home.CoreCommands)
	r.home.Mu.Unlock()
	if reached != 0 {
		t.Fatal("Home Assistant was reached although no rule opens the call")
	}
	if audited := r.auditText(t); !strings.Contains(audited, `"decision":"deny"`) {
		t.Fatalf("the refusal is not recorded:\n%s", audited)
	}
}

func TestPublicListenerAnswersUnderThePublicHostOnlyAndRequiresAToken(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)

	direct := getPage(t, http.DefaultClient, "http://"+r.public+oauth.PathServerMetadata)
	if direct.status != http.StatusMisdirectedRequest {
		t.Fatalf("request under the listener's own address: status %d, want 421", direct.status)
	}
	named := getPage(t, r.browser(), publicURL+oauth.PathServerMetadata)
	if named.status != http.StatusOK || !strings.Contains(named.body, `"issuer":"`+publicURL+`"`) {
		t.Fatalf("request under the public host: %d %s", named.status, named.body)
	}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, publicURL+oauth.PathMCP,
		strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	unauthenticated := fetchPage(t, r.browser(), req)
	if unauthenticated.status != http.StatusUnauthorized ||
		!strings.Contains(unauthenticated.header.Get("WWW-Authenticate"), publicURL+oauth.PathResourceMetadata) {
		t.Fatalf("MCP without a token: %d, challenge %q", unauthenticated.status, unauthenticated.header.Get("WWW-Authenticate"))
	}
	invented, err := http.NewRequestWithContext(context.Background(), http.MethodPost, publicURL+oauth.PathMCP,
		strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	if err != nil {
		t.Fatal(err)
	}
	invented.Header.Set("Content-Type", "application/json")
	invented.Header.Set("Accept", "application/json, text/event-stream")
	invented.Header.Set("Authorization", "Bearer a-token-nobody-issued")
	if got := fetchPage(t, r.browser(), invented); got.status != http.StatusUnauthorized {
		t.Fatalf("MCP with an invented token: status %d, want 401", got.status)
	}
}

func TestConsentPageIsServedToTheSupervisorOnly(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`, netip.MustParseAddr("172.30.32.2"))

	// The test connects from 127.0.0.1, which is not the Supervisor here.
	got := r.asAdmin(t, http.MethodGet, "/", nil)

	if got.status != http.StatusForbidden {
		t.Fatalf("consent page for another peer: status %d, want 403", got.status)
	}
	if log := r.log.String(); !strings.Contains(log, `level=WARN msg="sidebar request from a peer that is not the Supervisor"`) ||
		!strings.Contains(log, "peer=127.0.0.1:") {
		t.Fatalf("the refused peer left no log line:\n%s", log)
	}
}

func TestSidebarRequestsThatAreNotReadsAreLoggedWithTheirAnswer(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)

	for _, tc := range []struct {
		method, path string
		status       int
		line         string
	}{
		{http.MethodPost, "/rules/reset", http.StatusForbidden, `level=INFO msg="sidebar request" method=POST path=/rules/reset status=403 user=admin-user-id`},
		{http.MethodPost, "/nowhere", http.StatusNotFound, `level=WARN msg="sidebar request" method=POST path=/nowhere status=404`},
		{http.MethodPost, "/", http.StatusMethodNotAllowed, `level=WARN msg="sidebar request" method=POST path=/ status=405`},
	} {
		// A form without the page's token: the server answers, and the
		// line records what it answered.
		got := r.asAdmin(t, tc.method, tc.path, url.Values{"csrf": {"not-the-token"}, "id": {"c1"}})
		if got.status != tc.status {
			t.Fatalf("%s %s: status %d, want %d", tc.method, tc.path, got.status, tc.status)
		}
		if log := r.log.String(); !strings.Contains(log, tc.line) {
			t.Fatalf("%s %s left no line %q:\n%s", tc.method, tc.path, tc.line, log)
		}
	}
	// A press the page accepts answers with an implicit 200.
	token := regexp.MustCompile(`name="csrf" value="([^"]+)"`).FindStringSubmatch(r.asAdmin(t, http.MethodGet, "/", nil).body)
	if token == nil {
		t.Fatal("no csrf token on the page")
	}
	r.asAdmin(t, http.MethodPost, "/rules/reset", url.Values{"csrf": {token[1]}})
	if log := r.log.String(); !strings.Contains(log, `level=INFO msg="sidebar request" method=POST path=/rules/reset status=200`) {
		t.Fatalf("an accepted press left no line with status 200:\n%s", log)
	}
	// A read of the page is not logged; a read of a path it does not serve is.
	if got := r.asAdmin(t, http.MethodGet, "/", nil); got.status != http.StatusOK {
		t.Fatalf("GET /: status %d", got.status)
	}
	if log := r.log.String(); strings.Contains(log, "method=GET path=/ ") {
		t.Fatalf("a read of the page was logged:\n%s", log)
	}
	if got := r.asAdmin(t, http.MethodGet, "/nowhere", nil); got.status != http.StatusNotFound {
		t.Fatalf("GET /nowhere: status %d", got.status)
	}
	if log := r.log.String(); !strings.Contains(log, `level=WARN msg="sidebar request" method=GET path=/nowhere status=404`) {
		t.Fatalf("a read of a path the page does not serve was not logged:\n%s", log)
	}
}

func TestPublicListenerStaysClosedWithoutAUsablePublicURL(t *testing.T) {
	t.Parallel()
	for name, opts := range map[string]string{
		"no options":     "",
		"empty":          `{"public_url":""}`,
		"plain http":     `{"public_url":"http://airlock.test"}`,
		"with a path":    `{"public_url":"https://airlock.test/airlock"}`,
		"not a URL":      `{"public_url":"airlock.test"}`,
		"with user info": `{"public_url":"https://user@airlock.test"}`,
	} {
		r := startServer(t, opts)
		if r.public != "" {
			t.Errorf("%s: the public listener is open", name)
		}
		if got := r.asAdmin(t, http.MethodGet, "/", nil); got.status != http.StatusOK {
			t.Errorf("%s: consent page status %d, want 200", name, got.status)
		}
		if !strings.Contains(r.log.String(), "no MCP access") {
			t.Errorf("%s: the log does not say why there is no MCP access", name)
		}
	}
}

// The kill switch as the owner operates it, on the server as main builds
// it: once engaged through the page's API, an approved client's call is
// refused and recorded, the switch survives in the data directory, and
// both presses are recorded with the administrator who made them. The
// form that operated it is gone.
func TestKillSwitchEngagedInTheSidebarStopsAnApprovedClient(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	accessToken := r.authorize(t, "local")

	if got := r.setHalt(t, true); got.status != http.StatusOK || strings.TrimSpace(got.body) != `{"halted":true}` {
		t.Fatalf("engage: status %d: %s", got.status, got.body)
	}
	text, isError := r.callTool(t, accessToken, "system_log_list")

	if !isError || !strings.Contains(text, "halted") {
		t.Fatalf("tool result while halted: isError = %t, %s", isError, text)
	}
	r.home.Mu.Lock()
	reached := len(r.home.CoreCommands)
	r.home.Mu.Unlock()
	if reached != 0 {
		t.Fatal("Home Assistant was reached while the kill switch was engaged")
	}
	audited := r.auditText(t)
	if !strings.Contains(audited, `"event":"kill_switch","decision":"engaged","approver":"admin-user-id"`) ||
		!strings.Contains(audited, `"decision":"halted"`) {
		t.Fatalf("audit log:\n%s", audited)
	}
	if _, err := os.Stat(filepath.Join(r.dataDir, "halted")); err != nil {
		t.Fatalf("the engaged switch is not stored: %v", err)
	}
	if got := r.apiRequest(t, http.MethodGet, "/api/v1/status", "admin-user-id", "system-admin", r.pageToken(t)); !strings.Contains(got.body, `"halted":true`) {
		t.Fatalf("status while halted: %s", got.body)
	}
	for _, action := range []string{"engage", "release"} {
		if got := r.asAdmin(t, http.MethodPost, "/halt", url.Values{"csrf": {r.pageToken(t)}, "action": {action}}); got.status != http.StatusNotFound {
			t.Fatalf("POST /halt %s: status %d, want 404", action, got.status)
		}
	}

	if got := r.setHalt(t, false); got.status != http.StatusOK || strings.TrimSpace(got.body) != `{"halted":false}` {
		t.Fatalf("release: status %d: %s", got.status, got.body)
	}
	if text, isError := r.callTool(t, accessToken, "system_log_list"); isError {
		t.Fatalf("tool result after release: %s", text)
	}
	if !strings.Contains(r.auditText(t), `"event":"kill_switch","decision":"released","approver":"admin-user-id"`) {
		t.Fatalf("the release is not recorded with the administrator:\n%s", r.auditText(t))
	}
	if _, err := os.Stat(filepath.Join(r.dataDir, "halted")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the released switch is still stored: %v", err)
	}
}

// The audit log on the server as main builds it: the page's API returns
// the log the gate writes to, and only through the Supervisor. The form
// page's own audit view is gone; its address answers 404.
func TestAuditViewInTheSidebarShowsTheServedToolCall(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	accessToken := r.authorize(t, "local")
	if _, isError := r.callTool(t, accessToken, "system_log_list"); isError {
		t.Fatal("the tool call failed")
	}

	got := r.apiRequest(t, http.MethodGet, "/api/v1/audit", "admin-user-id", "system-admin", r.pageToken(t))

	if got.status != http.StatusOK {
		t.Fatalf("audit: status %d: %s", got.status, got.body)
	}
	for _, want := range []string{`"event":"provisioning"`, `"event":"client_approved"`, `"tool":"system_log_list"`, `"decision":"allow"`} {
		if !strings.Contains(got.body, want) {
			t.Errorf("the audit answer lacks %s:\n%s", want, got.body)
		}
	}
	if strings.Contains(got.body, `"broken"`) {
		t.Errorf("the audit answer reports a broken chain:\n%s", got.body)
	}
	if strings.Contains(got.body, accessToken) || strings.Contains(got.body, credentialInLog) {
		t.Fatal("the audit answer shows a credential")
	}
	if old := r.asAdmin(t, http.MethodGet, "/audit", nil); old.status != http.StatusNotFound {
		t.Errorf("the form page's audit view: status %d, want 404", old.status)
	}

	other := startServer(t, `{"public_url":"`+publicURL+`"}`, netip.MustParseAddr("172.30.32.2"))
	if got := other.apiRequest(t, http.MethodGet, "/api/v1/audit", "admin-user-id", "system-admin", ""); got.status != http.StatusForbidden ||
		strings.Contains(got.body, "client_approved") || !strings.Contains(other.log.String(), "sidebar request from a peer that is not the Supervisor") {
		t.Fatalf("audit for a peer that is not the Supervisor: status %d, want 403 from the peer check: %s", got.status, got.body)
	}
}

// The approval of an action on the server as main builds it: the gate the
// MCP endpoint calls and the page the Supervisor reaches share one store.
// A call the default policy wants approved does not reach Home Assistant
// until an administrator approved it in the sidebar page, and then once.
func TestActionRunsOnlyAfterApprovalInTheSidebar(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/get"] = `{"labels":["airlock"],"name":"Desk <lamp>","original_name":null}`
	r.home.CoreResults["get_states"] = `[{"entity_id":"light.other","state":"on"},{"entity_id":"light.desk","state":"off"}]`
	r.home.Mu.Unlock()
	r.setRules(t, readEverything, controlAirlock)
	accessToken := r.authorize(t, "local")
	args := map[string]string{"entity_id": "light.desk"}
	services := func() []string {
		r.home.Mu.Lock()
		defer r.home.Mu.Unlock()
		var out []string
		for _, s := range r.home.Services {
			if strings.HasPrefix(s, "light.") {
				out = append(out, s)
			}
		}
		return out
	}

	// The start took away whatever notice an earlier run left.
	notices := func() int { return r.dismissals() - 1 }
	// Provisioning announced the new user with a notification of its own.
	r.home.Mu.Lock()
	before := 0
	for _, s := range r.home.Services {
		if s == "persistent_notification.create" {
			before++
		}
	}
	r.home.Mu.Unlock()
	created := func() int {
		r.home.Mu.Lock()
		defer r.home.Mu.Unlock()
		n := 0
		for _, s := range r.home.Services {
			if s == "persistent_notification.create" {
				n++
			}
		}
		return n - before
	}

	text, isError := r.callToolWith(t, accessToken, "light_turn_on", args)
	if isError || !strings.HasPrefix(text, "NOT RUN YET") || len(services()) != 0 {
		t.Fatalf("call before the approval: isError = %t, services %v, %s", isError, services(), text)
	}
	if created() != 1 || notices() != 0 {
		t.Fatalf("the owner was not told that an approval waits: %d notices created, %d dismissed", created(), notices())
	}

	waiting := r.approvals(t)
	if len(waiting) != 1 || waiting[0].Summary != "Turn on light.desk" ||
		string(waiting[0].Entities) != `[{"id":"light.desk","name":"Desk \u003clamp\u003e","state":"off","known":true}]` {
		t.Fatalf("the sidebar page does not show the waiting action: %+v", waiting)
	}
	if old := r.asAdmin(t, http.MethodPost, "/action", url.Values{"csrf": {r.pageToken(t)}, "id": {waiting[0].ID}, "action": {"approve"}}); old.status != http.StatusNotFound {
		t.Fatalf("the form page's decision: status %d, want 404", old.status)
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	if again := r.decide(t, waiting[0].ID, true); again.status != http.StatusNotFound {
		t.Fatalf("a second decision: status %d, want 404", again.status)
	}

	if created() != 1 || notices() != 1 {
		t.Fatalf("the notice was not taken away after the decision: %d created, %d dismissed", created(), notices())
	}

	text, isError = r.callToolWith(t, accessToken, "light_turn_on", args)
	if isError || !strings.Contains(text, `\"called\":\"light.turn_on\"`) && !strings.Contains(text, `"called":"light.turn_on"`) {
		t.Fatalf("call after the approval: isError = %t, %s", isError, text)
	}
	if got := services(); len(got) != 1 || got[0] != "light.turn_on" {
		t.Fatalf("services called = %v, want one light.turn_on", got)
	}
	if text, _ := r.callToolWith(t, accessToken, "light_turn_on", args); !strings.HasPrefix(text, "NOT RUN YET") || len(services()) != 1 {
		t.Fatalf("the approval was used twice: %s", text)
	}

	audited := r.auditText(t)
	for _, want := range []string{
		`"decision":"ask","rules":["control-airlock"]`, `"result":"waiting for approval"`,
	} {
		if !strings.Contains(audited, want) {
			t.Errorf("audit log lacks %s:\n%s", want, audited)
		}
	}
	// The approval's own record names the administrator the guard named;
	// other records name the same user, so only that line counts.
	var approved string
	for line := range strings.SplitSeq(audited, "\n") {
		if strings.Contains(line, `"event":"action_approved"`) {
			approved = line
		}
	}
	if !strings.Contains(approved, `"approver":"admin-user-id"`) {
		t.Errorf("the audit log does not record the approval by the administrator:\n%s", audited)
	}
}

// An entity without the owner's label is not controlled and not even put
// before the owner, on the server as main builds it.
func TestEntityNoRuleSelectsIsNotControlled(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/get"] = `{"labels":["kitchen"],"name":null,"original_name":"Desk"}`
	r.home.Mu.Unlock()
	r.setRules(t, readEverything, controlAirlock)
	accessToken := r.authorize(t, "local")

	text, isError := r.callToolWith(t, accessToken, "switch_turn_off", map[string]string{"entity_id": "switch.heating"})

	if !isError || !strings.Contains(text, "rules do not allow") {
		t.Fatalf("isError = %t, %s", isError, text)
	}
	if shown := r.asAdmin(t, http.MethodGet, "/", nil).body; !strings.Contains(shown, "No action is waiting") {
		t.Fatalf("the refused call waits for approval:\n%s", shown)
	}
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	for _, s := range r.home.Services {
		if strings.HasPrefix(s, "switch.") {
			t.Fatalf("a service was called: %v", r.home.Services)
		}
	}
	if !strings.Contains(r.auditText(t), `"result":"refused: no rule allows it"`) {
		t.Fatal("the refusal is not recorded")
	}
}

// A request nobody decides on expires on the server as main builds it,
// without a further call from anyone: the expiry is recorded and the notice
// in Home Assistant is taken away.
func TestWaitingActionExpiresOnTheRunningServerWithoutAFurtherCall(t *testing.T) {
	t.Parallel()
	var ahead atomic.Int64 // nanoseconds the server's clock is ahead
	r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, func(env *environment) {
		env.now = func() time.Time { return time.Now().Add(time.Duration(ahead.Load())) }
		env.sweepEvery = 10 * time.Millisecond
	})
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/get"] = `{"labels":["airlock"],"name":"Desk","original_name":null}`
	r.home.Mu.Unlock()
	r.setRules(t, readEverything, controlAirlock)
	accessToken := r.authorize(t, "local")
	// One dismissal is the start's own.
	dismissed := func() bool { return r.dismissals() > 1 }

	if text, _ := r.callToolWith(t, accessToken, "light_turn_on", map[string]string{"entity_id": "light.desk"}); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("the call was not parked: %s", text)
	}
	// Several sweeps pass while the request is still within its time.
	time.Sleep(100 * time.Millisecond)
	if dismissed() || strings.Contains(r.auditText(t), "action_expired") {
		t.Fatal("the request expired before its time")
	}

	ahead.Store(int64(approval.WaitFor + time.Second))

	deadline := time.Now().Add(10 * time.Second)
	for !dismissed() || !strings.Contains(r.auditText(t), `"event":"action_expired"`) {
		if time.Now().After(deadline) {
			t.Fatalf("the expiry was not noticed: notice dismissed = %t, audit log:\n%s", dismissed(), r.auditText(t))
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// A helper is changed through the server as main builds it: a rule opens
// the helpers carrying the label airlock, the call waits with its difference on the sidebar
// page, and after the approval the change is in the journal and was sent
// to Home Assistant.
func TestHelperIsChangedOnlyAfterApprovalAndIsJournalled(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.setRules(t, readEverything, strings.NewReplacer("control-airlock", "change-airlock", `["control"]`, `["configure:helper"]`).Replace(controlAirlock))
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/get"] = `{"labels":["airlock"],"platform":"input_boolean","unique_id":"guest_mode","name":"Guests <here>","original_name":null}`
	r.home.CoreResults["input_boolean/list"] = `[{"id":"guest_mode","name":"Guest mode","icon":"mdi:account"}]`
	r.home.CoreResults["input_boolean/update"] = `null`
	// After the write Home Assistant holds more than it was sent, as it
	// does where a field has a default.
	r.home.CoreThen = map[string]map[string]string{
		"input_boolean/update": {"input_boolean/list": `[{"id":"guest_mode","name":"Visitors","initial":false}]`},
	}
	r.home.CoreResults["get_states"] = `[{"entity_id":"input_boolean.guests","state":"off"}]`
	r.home.Mu.Unlock()
	accessToken := r.authorize(t, "local")
	args := map[string]string{"entity_id": "input_boolean.guests", "name": "Visitors"}
	updates := func() int {
		r.home.Mu.Lock()
		defer r.home.Mu.Unlock()
		n := 0
		for _, c := range r.home.CoreCommands {
			if c == "input_boolean/update" {
				n++
			}
		}
		return n
	}

	text, isError := r.callToolWith(t, accessToken, "input_boolean_update", args)
	if isError || !strings.HasPrefix(text, "NOT RUN YET") || updates() != 0 {
		t.Fatalf("call before the approval: isError = %t, %d updates, %s", isError, updates(), text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 || waiting[0].Change == nil {
		t.Fatalf("the sidebar page does not show the change: %+v", waiting)
	}
	if c := waiting[0].Change; waiting[0].Summary != "Change the toggle helper input_boolean.guests" ||
		c.Kind != "helper" || c.Object != "input_boolean.guests" || c.Name != "Guests <here>" || len(c.Rows) != 2 ||
		string(c.Rows[0]) != `{"field":"icon","before":"\"mdi:account\"","after":"","in_before":true,"in_after":false,"changed":true}` ||
		string(c.Rows[1]) != `{"field":"name","before":"\"Guest mode\"","after":"\"Visitors\"","in_before":true,"in_after":true,"changed":true}` {
		t.Fatalf("the sidebar page does not show the change field by field: %s %+v", waiting[0].Summary, waiting[0].Change)
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}

	text, isError = r.callToolWith(t, accessToken, "input_boolean_update", args)
	if isError || !strings.Contains(text, "input_boolean.guests") || !strings.Contains(text, "changed") || updates() != 1 {
		t.Fatalf("call after the approval: isError = %t, %d updates, %s", isError, updates(), text)
	}
	journal, err := os.ReadFile(filepath.Join(r.dataDir, "changes.json")) //nolint:gosec // test file below t.TempDir
	if err != nil {
		t.Fatalf("the journal of changes: %v", err)
	}
	for _, want := range []string{`"object":"input_boolean.guests"`, `"before":{"icon":"mdi:account","name":"Guest mode"}`, `"after":{"name":"Visitors"}`, `"left":{"initial":false,"name":"Visitors"}`} {
		if !strings.Contains(string(journal), want) {
			t.Errorf("the journal lacks %s:\n%s", want, journal)
		}
	}
	if audited := r.auditText(t); !strings.Contains(audited, "; change ") || !strings.Contains(audited, `"tool":"input_boolean_update"`) {
		t.Errorf("the audit log does not name the change:\n%s", audited)
	}

	// The change is on the sidebar page, and an administrator takes it
	// back there: Home Assistant, which holds what the journal read back
	// and not only what was asked for, is sent the old configuration.
	made := r.changes(t)
	if len(made) != 1 || !made[0].Undoable || made[0].Change.Object != "input_boolean.guests" ||
		!strings.Contains(fmt.Sprint(made[0].Change.Rows), `{"field":"initial","before":"","after":"false","in_before":false,"in_after":true,"changed":true}`) {
		t.Fatalf("the sidebar page does not list the change: %+v", made)
	}
	got := r.undo(t, made[0].ID)
	if got.status != http.StatusOK || updates() != 2 {
		t.Fatalf("undo: status %d, %d updates:\n%s", got.status, updates(), got.body)
	}
	// The undo's own record names the administrator the guard named; the
	// approval before it names the same user, so only that line counts.
	audited := r.auditText(t)
	var undoLine string
	for line := range strings.SplitSeq(audited, "\n") {
		if strings.Contains(line, `"event":"change_undone"`) {
			undoLine = line
		}
	}
	if !strings.Contains(undoLine, `"approver":"admin-user-id"`) {
		t.Errorf("the audit log does not record the undo by the administrator:\n%s", audited)
	}
	if again := r.changes(t); again[0].Undoable {
		t.Error("a change that was undone can be undone again")
	}
	if again := r.undo(t, made[0].ID); again.status != http.StatusConflict || updates() != 2 {
		t.Errorf("a second undo: status %d, %d updates: %s", again.status, updates(), again.body)
	}
	if old := r.asAdmin(t, http.MethodPost, "/undo", url.Values{"csrf": {r.pageToken(t)}, "id": {made[0].ID}}); old.status != http.StatusNotFound {
		t.Errorf("the form page's undo: status %d, want 404", old.status)
	}
}

// A policy file an earlier version read is not read: the rules decide. The
// server starts, and the log and the sidebar page say so, where the file
// lies, until the owner removes it.
func TestAPolicyFileIsNotReadAndThePageSaysSo(t *testing.T) {
	t.Parallel()
	var configDir, dataDir string
	r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, func(env *environment) {
		configDir, dataDir = env.configDir, env.dataDir
		for _, dir := range []string{env.configDir, env.dataDir} {
			if err := os.WriteFile(filepath.Join(dir, "policy.json"), []byte(`{"version":1,"profiles":{"remote":{}}}`), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	})
	page := r.asAdmin(t, http.MethodGet, "/", nil).body
	for _, dir := range []string{configDir, dataDir} {
		want := "The policy file " + filepath.Join(dir, "policy.json") + " is no longer read"
		if !strings.Contains(page, want) || !strings.Contains(r.log.String(), want) {
			t.Errorf("neither the page nor the log says %q:\n%s", want, page)
		}
	}
	// The files deny the remote profile everything; the preset lets every
	// client read, and it decides.
	accessToken := r.authorize(t, "remote")
	if _, isError := r.callTool(t, accessToken, "system_log_list"); isError {
		t.Fatal("the preset's rule for every client was not in force")
	}
}

// No waiting request outlives the server, so a notice that an earlier run
// left in Home Assistant is taken away when the server starts.
func TestStartTakesAwayANoticeLeftByAnEarlierRun(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")

	if got := r.dismissals(); got != 1 {
		t.Fatalf("notices dismissed at the start = %d, want 1", got)
	}
}

// noticeCore records the service calls of the approval notice.
type noticeCore struct {
	calls []string
	fail  bool
}

func (c *noticeCore) Call(_ context.Context, command string, params, _ any) error {
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	c.calls = append(c.calls, command+" "+string(raw))
	if c.fail {
		return errors.New("core is away")
	}
	return nil
}

// The notice says that something waits and nothing else: no action, no
// entity, no application. It is one notification, replaced and dismissed
// by its id.
func TestApprovalNoticeNamesNothingAndIsOneNotification(t *testing.T) {
	t.Parallel()
	core := &noticeCore{}
	var log safeBuffer
	notify := approvalNotice(core, slog.New(slog.NewTextHandler(&log, nil)))

	notify(context.Background(), true)
	notify(context.Background(), false)

	want := []string{
		`call_service {"domain":"persistent_notification","service":"create","service_data":{"message":"An action is waiting for your approval. Open ha-airlock in Home Assistant to see it.","notification_id":"ha_airlock_approval","title":"ha-airlock"}}`,
		`call_service {"domain":"persistent_notification","service":"dismiss","service_data":{"notification_id":"ha_airlock_approval"}}`,
	}
	if len(core.calls) != 2 || core.calls[0] != want[0] || core.calls[1] != want[1] {
		t.Fatalf("calls =\n%s\nwant\n%s", strings.Join(core.calls, "\n"), strings.Join(want, "\n"))
	}

	// A notice that cannot be sent is logged; it stops nothing.
	core.fail = true
	notify(context.Background(), true)
	if !strings.Contains(log.String(), "approval notice could not be updated") {
		t.Fatalf("log = %s", log.String())
	}
}

// readEverything is the preset's rule; controlAirlock lets profile local
// control what carries the label airlock, after an approval.
const (
	readEverything = `{"id":"read-everything","name":"Read everything","enabled":true,"clients":{},"subject":{"all":true},` +
		`"except":{},"classes":["read","diagnose"],"effect":"allow"}`
	controlAirlock = `{"id":"control-airlock","name":"Control airlock","enabled":true,"clients":{"profile":"local"},` +
		`"subject":{"labels":["airlock"]},"except":{},"classes":["control"],"effect":"ask"}`
)

// setRules puts the rules in force as an administrator does, on the
// sidebar page.
func (r *running) setRules(t *testing.T, set ...string) {
	t.Helper()
	page := r.asAdmin(t, http.MethodGet, "/", nil)
	token, base := formTokenRE.FindStringSubmatch(page.body), baseRulesRE.FindStringSubmatch(page.body)
	if token == nil || base == nil {
		t.Fatalf("the page has no rule editor:\n%s", page.body)
	}
	text := `{"version":1,"rules":[` + strings.Join(set, ",") + `]}`
	if got := r.asAdmin(t, http.MethodPost, "/rules", url.Values{"csrf": {token[1]}, "base": {base[1]}, "rules": {text}}); !strings.Contains(got.body, "Applied") {
		t.Fatalf("the rules were not applied:\n%s", got.body)
	}
}

var (
	shownRulesRE = regexp.MustCompile(`name="shown" value="([0-9a-f]{64})"`)
	baseRulesRE  = regexp.MustCompile(`name="base" value="([0-9a-f]{64})"`)
)

// A rule file that no change on the page wrote, found at start: the server
// as main builds it refuses every call, reaches nothing in Home Assistant,
// records the refusal, and runs again once an administrator accepts the
// file on the page.
func TestRulesChangedOutsideThePageRefuseEveryCallUntilAnAdministratorAccepts(t *testing.T) {
	t.Parallel()
	r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, func(env *environment) {
		text := `{"version":1,"rules":[{"id":"all","name":"All","enabled":true,"clients":{},"subject":{"all":true},"except":{},"classes":["read","diagnose"],"effect":"allow"}]}`
		if err := os.WriteFile(filepath.Join(env.dataDir, "rules.json"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	})
	accessToken := r.authorize(t, "local")

	text, isError := r.callTool(t, accessToken, "system_log_list")

	if !isError || !strings.Contains(text, "rules") {
		t.Fatalf("tool result with rules not recorded: isError = %t, %s", isError, text)
	}
	r.home.Mu.Lock()
	reached := len(r.home.CoreCommands)
	r.home.Mu.Unlock()
	if reached != 0 {
		t.Fatal("Home Assistant was reached with rules that are not the ones recorded")
	}
	if audited := r.auditText(t); !strings.Contains(audited, `"decision":"rules_broken"`) {
		t.Fatalf("the refusal is not recorded:\n%s", audited)
	}
	page := r.asAdmin(t, http.MethodGet, "/", nil)
	token, shown := formTokenRE.FindStringSubmatch(page.body), shownRulesRE.FindStringSubmatch(page.body)
	if token == nil || shown == nil || !strings.Contains(page.body, "Every tool call is refused") {
		t.Fatalf("the page does not offer the stored rules for a decision:\n%s", page.body)
	}

	if got := r.asAdmin(t, http.MethodPost, "/rules/accept", url.Values{"csrf": {token[1]}, "shown": {shown[1]}}); !strings.Contains(got.body, "Accepted") {
		t.Fatalf("accept:\n%s", got.body)
	}
	if text, isError := r.callTool(t, accessToken, "system_log_list"); isError {
		t.Fatalf("tool result after the accept: %s", text)
	}
	if audited := r.auditText(t); !strings.Contains(audited, `"event":"rules","decision":"accepted","approver":"admin-user-id","rules_hash":"`+shown[1]+`"`) {
		t.Fatalf("the accept is not recorded with the hash shown:\n%s", audited)
	}
}

// The first start of the server as main builds it creates "read
// everything" and records it; an administrator changes it on the page, a
// request without the page's token does not.
func TestRulesAreCreatedAtFirstStartAndChangedOnlyOnThePage(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	stored := func() string {
		data, err := os.ReadFile(filepath.Join(r.dataDir, "rules.json")) //nolint:gosec // test file below t.TempDir
		if err != nil {
			t.Fatalf("rules file: %v", err)
		}
		return string(data)
	}
	if !strings.Contains(stored(), `"read-everything"`) || !strings.Contains(r.auditText(t), `"event":"rules","decision":"created"`) {
		t.Fatalf("first start: file\n%s\naudit\n%s", stored(), r.auditText(t))
	}
	page := r.asAdmin(t, http.MethodGet, "/", nil)
	token, base := formTokenRE.FindStringSubmatch(page.body), baseRulesRE.FindStringSubmatch(page.body)
	if token == nil || base == nil {
		t.Fatalf("the page has no rule editor:\n%s", page.body)
	}
	edit := `{"version":1,"rules":[]}`

	if got := r.asAdmin(t, http.MethodPost, "/rules", url.Values{"csrf": {"forged"}, "base": {base[1]}, "rules": {edit}}); got.status != http.StatusForbidden {
		t.Fatalf("forged edit: status %d, want 403", got.status)
	}
	if !strings.Contains(stored(), `"read-everything"`) {
		t.Fatal("a forged edit changed the rules")
	}
	if got := r.asAdmin(t, http.MethodPost, "/rules", url.Values{"csrf": {token[1]}, "base": {base[1]}, "rules": {edit}}); !strings.Contains(got.body, "Applied") {
		t.Fatalf("edit:\n%s", got.body)
	}
	if strings.Contains(stored(), `"read-everything"`) || !strings.Contains(r.auditText(t), `"event":"rules","decision":"applied","approver":"admin-user-id"`) {
		t.Fatalf("after the edit: file\n%s\naudit\n%s", stored(), r.auditText(t))
	}
}

// The App's own slug reaches the gate as main builds it: the switch that
// stops ha-airlock lies on the App's device, and no rule lets a client
// switch it, while a rule that opens every switch does open others.
func TestTheAppsOwnSwitchIsNotControlledWhateverTheRules(t *testing.T) {
	t.Parallel()
	allSwitches := `{"id":"all-switches","name":"All switches","enabled":true,"clients":{},"subject":{"domains":["switch"]},` +
		`"except":{},"classes":["control"],"effect":"allow"}`
	for name, c := range map[string]struct {
		device, decision string
		runs             bool
	}{
		"the App's switch": {`"app"`, `"decision":"own_app"`, false},
		"another switch":   {`null`, `"decision":"allow"`, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.home.Mu.Lock()
			r.home.CoreResults["config/device_registry/list"] = `[{"id":"app","area_id":null,"labels":[],"parent_device_id":null,` +
				`"identifiers":[["hassio","` + provisiontest.AppSlug + `"]]}]`
			r.home.CoreResults["config/entity_registry/get"] = `{"labels":[],"name":null,"original_name":"Running","device_id":` + c.device + `,"platform":"hassio"}`
			r.home.Mu.Unlock()
			r.setRules(t, readEverything, allSwitches)
			accessToken := r.authorize(t, "local")

			text, isError := r.callToolWith(t, accessToken, "switch_turn_off", map[string]string{"entity_id": "switch.ha_airlock_running"})

			r.home.Mu.Lock()
			ran := slices.Contains(r.home.Services, "switch.turn_off")
			r.home.Mu.Unlock()
			if ran != c.runs || isError == c.runs {
				t.Fatalf("ran = %t, isError = %t, %s", ran, isError, text)
			}
			if audited := r.auditText(t); !strings.Contains(audited, c.decision) {
				t.Fatalf("the audit log lacks %s:\n%s", c.decision, audited)
			}
		})
	}
}
