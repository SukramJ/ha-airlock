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
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/oauth"
	"github.com/SukramJ/ha-airlock/internal/panel"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
	"github.com/SukramJ/ha-airlock/internal/supervisor"
	"github.com/SukramJ/ha-airlock/internal/watch"
)

const (
	publicURL       = "https://airlock.test"
	testClientID    = "https://client.test/metadata.json"
	testRedirect    = "http://127.0.0.1:41000/callback"
	testVerifier    = "a-code-verifier-that-is-long-enough-for-pkce-0123456789"
	credentialInLog = "hunter2pass"
)

// oneClient is the metadata source of the test: it knows the test's
// client, and the other clients of otherClientID, and never touches the
// network.
type oneClient struct{}

// otherClientID is the id of another client the test's metadata source
// knows, for a test that needs more than one client.
func otherClientID(name string) string {
	return "https://client.test/" + name + "/metadata.json"
}

func (oneClient) Fetch(_ context.Context, id string) (oauth.ClientMetadata, error) {
	rest, below := strings.CutPrefix(id, "https://client.test/")
	name, other := strings.CutSuffix(rest, "/metadata.json")
	if id != testClientID && (!below || !other || name == "" || strings.Contains(name, "/")) {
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
// testPace is the watcher's pace in a test: quick, so that a pass follows
// an event within a fraction of a second.
var testPace = watch.Pace{
	Quiet: 20 * time.Millisecond, Late: 200 * time.Millisecond, Every: time.Hour,
	Ping: time.Second, RetryMin: 20 * time.Millisecond, RetryMax: 200 * time.Millisecond,
}

type running struct {
	// stop stops the server and waits until it has.
	stop func()
	// exited is closed when run has returned; code is then its status.
	exited  <-chan struct{}
	code    int
	home    *provisiontest.Home
	dataDir string
	// configDir is the folder the owner's policy file is read from.
	configDir string
	// haConfigDir is Home Assistant's configuration folder, with
	// configuration.yaml holding credentialInFile under a sensitive key.
	haConfigDir string
	ingress     string
	public      string // empty when the public listener is closed
	log         *safeBuffer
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
	return launch(t, launchSpec{options: optionsJSON, change: change, peers: peers})
}

// launchSpec is how launch starts a server.
type launchSpec struct {
	// home is the stand-in Home Assistant; nil starts a new one.
	home *provisiontest.Home
	// dataDir is the App's data directory; empty makes a new one. A second
	// server on the directory of a first one is a restart.
	dataDir string
	options string
	// prepare runs before the server starts, with the stand-in and the
	// data directory in place.
	prepare func(*running)
	change  func(*environment)
	peers   []netip.Addr
	// exited, if set, is a start expected to fail: launch returns once the
	// server has exited, with its status here, and fails the test if it
	// listens instead.
	exited *int
}

// launch starts a server as spec says and returns once its listeners are
// up and the watcher's first pass has ended. The server stops with the
// test, or before with stop.
func launch(t *testing.T, spec launchSpec) *running {
	t.Helper()
	home, peers := spec.home, spec.peers
	if home == nil {
		home = provisiontest.NewHome(t)
		home.CoreResults = map[string]string{"system_log/list": `[{"name":"homeassistant.components.mqtt","level":"ERROR",
		"message":["cannot connect to mqtt://user:` + credentialInLog + `@broker:1883"],"count":2}]`}
	}
	r := &running{home: home, dataDir: cmpOr(spec.dataDir, t.TempDir()), configDir: t.TempDir(), haConfigDir: haConfigFolder(t), log: &safeBuffer{}}
	// The server runs as the App does, under its profile in enforce mode;
	// a test that says otherwise changes confinementFiles.
	enforced := filepath.Join(t.TempDir(), "current")
	if err := os.WriteFile(enforced, []byte(provisiontest.AppSlug+" (enforce)\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	optionsJSON, change := spec.options, spec.change
	if optionsJSON != "" {
		if err := os.WriteFile(filepath.Join(r.dataDir, "options.json"), []byte(optionsJSON), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if spec.prepare != nil {
		spec.prepare(r)
	}
	if len(peers) == 0 {
		peers = []netip.Addr{netip.MustParseAddr("127.0.0.1")}
	}
	listening := make(chan map[string]net.Addr, 1)
	env := environment{
		supervisorAPI:   supervisor.API{URL: home.Supervisor.URL, Token: provisiontest.SupervisorToken},
		coreHost:        "127.0.0.1",
		dataDir:         r.dataDir,
		configDir:       r.configDir,
		haConfigDir:     r.haConfigDir,
		secretsHelper:   builtHelper,
		ingressAddr:     "127.0.0.1:0",
		publicAddr:      "127.0.0.1:0",
		supervisorPeers: func(context.Context) ([]netip.Addr, error) { return peers, nil },
		clientMetadata:  oneClient{},
		onListening:     func(addrs map[string]net.Addr) { listening <- addrs },
		now:             time.Now,
		sweepEvery:      sweepEvery,
		noticeAgain:     time.Minute,
		tools:           catalog.All(),
		watchPace:       testPace,

		confinementFiles: []string{enforced},
	}
	if change != nil {
		change(&env)
	}
	ctx, cancel := context.WithCancel(context.Background())
	exited := make(chan struct{})
	r.exited = exited
	go func() {
		defer close(exited)
		r.code = run(ctx, []string{"serve"}, env, r.log)
	}()
	var once sync.Once
	r.stop = func() {
		once.Do(func() {
			cancel()
			select {
			case <-exited:
			case <-time.After(15 * time.Second):
				t.Error("the server did not stop")
			}
		})
	}
	t.Cleanup(r.stop)
	select {
	case addrs := <-listening:
		if spec.exited != nil {
			t.Fatalf("the server started; log:\n%s", r.log.String())
		}
		r.ingress = "http://" + addrs["ingress"].String()
		if a, ok := addrs["public"]; ok {
			r.public = a.String()
		}
	case <-exited:
		if spec.exited != nil {
			*spec.exited = r.code
			return r
		}
		t.Fatalf("the server exited with %d before listening; log:\n%s", r.code, r.log.String())
	case <-time.After(15 * time.Second):
		t.Fatalf("the server did not start; log:\n%s", r.log.String())
	}
	r.settle(t)
	return r
}

// watchState is the watcher's state as the page's status carries it.
type watchState struct {
	State       string    `json:"state"`
	Since       time.Time `json:"since"`
	BehindSince time.Time `json:"behind_since"`
	Error       string    `json:"error"`
	Pending     int       `json:"pending"`
	Skipped     int       `json:"skipped"`
}

// watched returns the watcher's state from the page's status.
func (r *running) watched(t *testing.T) watchState {
	t.Helper()
	got := r.apiRequest(t, http.MethodGet, "/api/v1/status", "admin-user-id", "system-admin", r.pageToken(t))
	var status struct {
		Watch watchState `json:"watch"`
	}
	if err := json.Unmarshal([]byte(got.body), &status); err != nil {
		t.Fatalf("status: %v: %s", err, got.body)
	}
	return status.Watch
}

// waitWatch waits until the watcher's state satisfies ok.
func (r *running) waitWatch(t *testing.T, what string, ok func(watchState) bool) watchState {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		w := r.watched(t)
		if ok(w) {
			return w
		}
		if time.Now().After(deadline) {
			t.Fatalf("the watcher is not %s: %+v; log:\n%s", what, w, r.log.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// settle waits for the watcher's first pass to end, then forgets the
// commands the stand-in recorded until then: a test then sees what it
// caused itself.
// The watcher runs on; with no event it reads nothing more within the
// hour.
//
// It reads the log, not the page: a test may run the page for another
// peer. The notices are kept: the start's own are a test's to count.
func (r *running) settle(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		log := r.log.String()
		if strings.Contains(log, "the registries were compared with the baseline") ||
			strings.Contains(log, "the registries could not be compared with the baseline") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the watcher's first pass did not end; log:\n%s", log)
		}
		time.Sleep(5 * time.Millisecond)
	}
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	r.home.CoreCommands, r.home.CoreMessages = nil, nil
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

var userCodeRE = regexp.MustCompile(`[A-Z2-9]{4}-[A-Z2-9]{4}`)

// authorize plays a client and its owner through the whole OAuth flow and
// returns an access token. The owner approves on the sidebar page's API,
// the only place a client is decided.
func (r *running) authorize(t *testing.T, profile string) string {
	t.Helper()
	return r.authorizeAs(t, testClientID, profile)
}

// authorizeAs is authorize for the client of the id.
func (r *running) authorizeAs(t *testing.T, clientID, profile string) string {
	t.Helper()
	browser, waitURL, userCode := r.startAuthorizationAs(t, clientID)
	if decided := r.decideClient(t, userCode, true, profile); decided.status != http.StatusOK {
		t.Fatalf("decide: status %d\n%s", decided.status, decided.body)
	}

	finished := getPage(t, browser, waitURL)
	target, err := url.Parse(finished.location)
	if err != nil || finished.status != http.StatusFound || target.Query().Get("code") == "" {
		t.Fatalf("after approval: status %d, location %q", finished.status, finished.location)
	}
	form := url.Values{
		"grant_type": {"authorization_code"}, "code": {target.Query().Get("code")}, "client_id": {clientID},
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
	return r.startAuthorizationAs(t, testClientID)
}

// startAuthorizationAs is startAuthorization for the client of the id.
func (r *running) startAuthorizationAs(t *testing.T, clientID string) (browser *http.Client, waitURL, userCode string) {
	t.Helper()
	browser = r.browser()
	sum := sha256.Sum256([]byte(testVerifier))
	q := url.Values{
		"response_type": {"code"}, "client_id": {clientID}, "redirect_uri": {testRedirect}, "state": {"s1"},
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
	if _, err := audit.VerifyLog(context.Background(), path); err != nil {
		t.Fatalf("audit log does not verify: %v", err)
	}
	later, err := audit.LaterSegments(path)
	if err != nil {
		t.Fatal(err)
	}
	var text strings.Builder
	for _, seg := range append([]audit.Segment{{First: 1, Path: path}}, later...) {
		data, err := os.ReadFile(seg.Path) //nolint:gosec // test file below t.TempDir
		if err != nil {
			t.Fatal(err)
		}
		text.Write(data)
	}
	return text.String()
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

	text, isError := r.callTool(t, accessToken, "config_entries_list")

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

// turnedAway asks the sidebar listener for a path, as an administrator, and
// fails the test if it is answered at all.
func (r *running) turnedAway(t *testing.T, path string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, r.ingress+path, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Remote-User-Id", "admin-user-id")
	req.Header.Set("X-Remote-User-Groups", "system-admin")
	resp, err := http.DefaultClient.Do(req)
	if err == nil {
		_ = resp.Body.Close()
		t.Fatalf("%s for another peer: status %d, want no answer", path, resp.StatusCode)
	}
}

func TestSidebarPageIsServedToTheSupervisorOnly(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`, netip.MustParseAddr("172.30.32.2"))

	// The test connects from 127.0.0.1, which is not the Supervisor here.
	r.turnedAway(t, "/")

	if log := r.log.String(); !strings.Contains(log, `level=WARN msg="sidebar connection from a peer that is not the Supervisor"`) ||
		!strings.Contains(log, "peer=127.0.0.1") {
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
		{http.MethodPost, "/api/v1/rules/reset", http.StatusForbidden, `level=INFO msg="sidebar request" method=POST path=/api/v1/rules/reset status=403 user=admin-user-id`},
		{http.MethodPost, "/nowhere", http.StatusNotFound, `level=WARN msg="sidebar request" method=POST path=/nowhere status=404`},
		{http.MethodPost, "/", http.StatusMethodNotAllowed, `level=WARN msg="sidebar request" method=POST path=/ status=405`},
	} {
		// A request without the page's token: the server answers, and the
		// line records what it answered.
		got := r.asAdmin(t, tc.method, tc.path, url.Values{"csrf": {"not-the-token"}, "id": {"c1"}})
		if got.status != tc.status {
			t.Fatalf("%s %s: status %d, want %d", tc.method, tc.path, got.status, tc.status)
		}
		if log := r.log.String(); !strings.Contains(log, tc.line) {
			t.Fatalf("%s %s left no line %q:\n%s", tc.method, tc.path, tc.line, log)
		}
	}
	// A press the page accepts answers 200.
	if got := r.apiSend(t, http.MethodPost, "/api/v1/halt", `{"engage":false}`, "admin-user-id", "system-admin", r.pageToken(t)); got.status != http.StatusOK {
		t.Fatalf("release: status %d, %s", got.status, got.body)
	}
	if log := r.log.String(); !strings.Contains(log, `level=INFO msg="sidebar request" method=POST path=/api/v1/halt status=200`) {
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
			t.Errorf("%s: sidebar page status %d, want 200", name, got.status)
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
	other.turnedAway(t, "/api/v1/audit")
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
	if waiting := r.approvals(t); len(waiting) != 0 {
		t.Fatalf("the refused call waits for approval: %+v", waiting)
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
// server starts, and the log and the sidebar page's status say so, where
// the file lies, until the owner removes it.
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
	got := r.apiRequest(t, http.MethodGet, "/api/v1/status", "admin-user-id", "system-admin", r.pageToken(t))
	var status struct {
		Notices []panel.Notice `json:"notices"`
	}
	if err := json.Unmarshal([]byte(got.body), &status); err != nil {
		t.Fatalf("status %d: %v: %s", got.status, err, got.body)
	}
	if len(status.Notices) != 2 {
		t.Errorf("notices %v, want one per file", status.Notices)
	}
	for _, dir := range []string{configDir, dataDir} {
		path := filepath.Join(dir, "policy.json")
		want := "The policy file " + path + " is no longer read"
		shown := slices.ContainsFunc(status.Notices, func(n panel.Notice) bool {
			return n.Key == panel.KeyNoticePolicyFile && n.Params["path"] == path
		})
		if !shown || !strings.Contains(r.log.String(), want) {
			t.Errorf("the status or the log does not say %q: %q", want, status.Notices)
		}
	}
	// The files deny the remote profile everything; the preset lets every
	// local client read, and it decides.
	r.home.Mu.Lock()
	r.home.CoreResults["config_entries/get"] = `[]`
	r.home.Mu.Unlock()
	accessToken := r.authorize(t, "local")
	if text, isError := r.callTool(t, accessToken, "config_entries_list"); isError {
		t.Fatal("the preset's rule for every local client was not in force: " + text)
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
	if !strings.Contains(log.String(), "a notice could not be updated") || !strings.Contains(log.String(), "notice=ha_airlock_approval") {
		t.Fatalf("log = %s", log.String())
	}
}

// readEverything is the preset's rule; controlAirlock lets profile local
// control what carries the label airlock, after an approval.
const (
	readEverything = `{"id":"read-everything","name":"Read everything","enabled":true,"clients":{},"subject":{"all":true},` +
		`"except":{},"classes":["read","diagnose"],"effect":"allow"}`
	// readEverythingRemote is the preset's rule for the remote profile,
	// which a rule for every client does not reach (ADR 0023, D1).
	readEverythingRemote = `{"id":"read-everything-remote","name":"Read everything, remote","enabled":true,"clients":{"profile":"remote"},` +
		`"subject":{"all":true},"except":{},"classes":["read","diagnose"],"effect":"allow"}`
	controlAirlock = `{"id":"control-airlock","name":"Control airlock","enabled":true,"clients":{"profile":"local"},` +
		`"subject":{"labels":["airlock"]},"except":{},"classes":["control"],"effect":"ask"}`
)

// The App's own slug reaches the gate as main builds it: the switch that
// stops ha-airlock lies on the App's device, and no rule lets a client
// switch it, while a rule that opens every switch does open others.
func TestNoAppsSwitchIsControlledWhateverTheRules(t *testing.T) {
	t.Parallel()
	allSwitches := `{"id":"all-switches","name":"All switches","enabled":true,"clients":{},"subject":{"domains":["switch"]},` +
		`"except":{},"classes":["control"],"effect":"allow"}`
	for name, c := range map[string]struct {
		device, platform, decision string
		runs                       bool
	}{
		"the App's switch": {`"app"`, "hassio", `"decision":"own_app"`, false},
		// Another App's switch would stop that App: an action of R3,
		// never control (ADR 0019, decision 11).
		"another App's switch": {`null`, "hassio", `"decision":"hassio_entity"`, false},
		"another switch":       {`null`, "mqtt", `"decision":"allow"`, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.home.Mu.Lock()
			r.home.CoreResults["config/device_registry/list"] = `[{"id":"app","area_id":null,"labels":[],"parent_device_id":null,` +
				`"identifiers":[["hassio","` + provisiontest.AppSlug + `"]]}]`
			r.home.CoreResults["config/entity_registry/get"] = `{"labels":[],"name":null,"original_name":"Running","device_id":` + c.device + `,"platform":"` + c.platform + `"}`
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

// The authorization server's pages, as main builds the server, speak the
// language of the browser that opens them, chosen from the languages the
// server speaks: the waiting page and the refusal alike. The header only
// chooses; it is never written into the page.
func TestAuthorizationPagesSpeakTheBrowsersLanguage(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`/"}`)
	browser, waitURL, userCode := r.startAuthorization(t)
	fetch := func(target, acceptLanguage string) page {
		t.Helper()
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, target, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Accept-Language", acceptLanguage)
		return fetchPage(t, browser, req)
	}
	gone := publicURL + oauth.PathAuthorize + "/wait?request=unknown"
	for _, c := range []struct {
		target, header, lang, words string
		status                      int
	}{
		{waitURL, "de-DE,de;q=0.9,en;q=0.8", "de", "Warten auf Freigabe", http.StatusOK},
		{waitURL, "en-US,en;q=0.9,de;q=0.8", "en", "Waiting for approval", http.StatusOK},
		{waitURL, `de"><script>x</script>`, "en", "Waiting for approval", http.StatusOK},
		{gone, "de", "de", "Diese Anfrage ist abgelaufen", http.StatusBadRequest},
		{gone, "fr-FR", "en", "This request has expired", http.StatusBadRequest},
		{gone, `de"><script>x</script>`, "en", "This request has expired", http.StatusBadRequest},
	} {
		got := fetch(c.target, c.header)
		if got.status != c.status || !strings.Contains(got.body, `<html lang="`+c.lang+`">`) || !strings.Contains(got.body, c.words) {
			t.Errorf("%s with Accept-Language %q: status %d, want lang %q and %q in\n%s", c.target, c.header, got.status, c.lang, c.words, got.body)
		}
		if c.status == http.StatusOK && !strings.Contains(got.body, userCode) {
			t.Errorf("Accept-Language %q: the waiting page lost its code %s", c.header, userCode)
		}
		if strings.Contains(got.body, "x</script") || strings.Contains(got.body, "x&lt;/script") {
			t.Errorf("Accept-Language %q is written into the page:\n%s", c.header, got.body)
		}
		if got.header.Get("Vary") != "Accept-Language" {
			t.Errorf("Accept-Language %q: Vary %q", c.header, got.header.Get("Vary"))
		}
	}
}

// Do refuses: this stand-in speaks no REST.
func (*noticeCore) Do(context.Context, string, string, string, any, any) error {
	return errors.New("this stand-in speaks no REST")
}

func (*noticeCore) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}
