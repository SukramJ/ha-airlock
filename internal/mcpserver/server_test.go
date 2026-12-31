// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package mcpserver_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/mcpserver"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

const (
	localToken  = "token-of-the-local-client"
	remoteToken = "token-of-the-remote-client"
	metadataURL = "https://airlock.example/.well-known/oauth-protected-resource"
)

// fakeCore answers system_log/list with one entry that carries a credential.
type fakeCore struct {
	mu    sync.Mutex
	calls []string
}

func (f *fakeCore) Call(_ context.Context, command string, _, out any) error {
	f.mu.Lock()
	f.calls = append(f.calls, command)
	f.mu.Unlock()
	switch command {
	case "config/entity_registry/get":
		return json.Unmarshal([]byte(`{"labels":["airlock"],"name":null,"original_name":"Lamp"}`), out)
	case "call_service":
		return json.Unmarshal([]byte(`{"context":{"id":"01J"}}`), out)
	case "config/device_registry/list", "config/area_registry/list":
		return json.Unmarshal([]byte(`[]`), out)
	case "config/device_registry/list_composite_splits":
		return json.Unmarshal([]byte(`{}`), out)
	}
	return json.Unmarshal([]byte(`[{"name":"homeassistant.components.mqtt","level":"ERROR",
		"message":["cannot connect to mqtt://user:hunter2pass@broker:1883"],"count":2}]`), out)
}

func (f *fakeCore) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

// countOf returns how often one command was sent.
func (f *fakeCore) countOf(command string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.calls {
		if c == command {
			n++
		}
	}
	return n
}

// verify accepts the two test tokens.
func verify(_ context.Context, token string, _ *http.Request) (*auth.TokenInfo, error) {
	switch token {
	case localToken:
		return mcpserver.TokenInfo("client-local", rules.ProfileLocal, "grant", time.Now().Add(time.Hour)), nil
	case remoteToken:
		return mcpserver.TokenInfo("client-remote", rules.ProfileRemote, "grant", time.Now().Add(time.Hour)), nil
	default:
		return nil, auth.ErrInvalidToken
	}
}

type fixture struct {
	url       string
	core      *fakeCore
	auditPath string
	approvals *approval.Store
}

// newFixture builds the server from the real catalogue and serves it over
// HTTP, the way the composition root does.
func newFixture(t *testing.T) fixture {
	t.Helper()
	return newFixtureWith(t, func(log gate.Appender) gate.Appender { return log })
}

// newFixtureWith is newFixture with the gate's audit log wrapped.
func newFixtureWith(t *testing.T, wrap func(gate.Appender) gate.Appender) fixture {
	t.Helper()
	return newHoldingFixture(t, wrap, 0, verify)
}

// newHoldingFixture is newFixtureWith with calls held for the time and
// tokens checked by the verifier.
func newHoldingFixture(t *testing.T, wrap func(gate.Appender) gate.Appender, held time.Duration, verify auth.TokenVerifier) fixture {
	t.Helper()
	auditPath := filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(auditPath)
	if err != nil {
		t.Fatalf("open audit log: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	core := &fakeCore{}
	approvals := approval.New(log, nil, time.Now)
	g := gate.New(gate.Config{
		End:     endNone,
		Granted: func(string) bool { return true },
		Audit:   wrap(log), Core: core, Tools: catalog.All(), Timeout: 5 * time.Second, Approvals: approvals,
		Rules: soundRules{}, App: "local_ha_airlock",
	})
	server, err := mcpserver.New(t.Context(), g, catalog.All(), "test", mcpserver.Holding{For: held, Until: t.Context(), Await: approvals.Await})
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	// The handler needs the host it is served under, which exists only once
	// the test server listens.
	var handler http.Handler
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handler.ServeHTTP(w, r) }))
	t.Cleanup(httpServer.Close)
	handler = mcpserver.Handler(server, verify, metadataURL, strings.TrimPrefix(httpServer.URL, "http://"))
	return fixture{url: httpServer.URL, core: core, auditPath: auditPath, approvals: approvals}
}

// bearer adds an access token to every request.
type bearer struct{ token string }

func (b bearer) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+b.token)
	return http.DefaultTransport.RoundTrip(req)
}

func connect(t *testing.T, f fixture, token string) *mcp.ClientSession {
	t.Helper()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1"}, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:             f.url,
		HTTPClient:           &http.Client{Transport: bearer{token: token}},
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func call(t *testing.T, session *mcp.ClientSession, name string, args map[string]any) (text string, isError bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}
	if len(result.Content) != 1 {
		t.Fatalf("call %s: %d content parts, want 1", name, len(result.Content))
	}
	content, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("call %s: content is %T", name, result.Content[0])
	}
	return content.Text, result.IsError
}

func (f fixture) auditText(t *testing.T) string {
	t.Helper()
	if _, err := audit.VerifyFile(f.auditPath); err != nil {
		t.Fatalf("audit log does not verify: %v", err)
	}
	data, err := os.ReadFile(f.auditPath)
	if err != nil {
		t.Fatalf("read audit log: %v", err)
	}
	return string(data)
}

// A server whose tool calls nothing could end is not built: without a stop
// context New refuses, so the composition root cannot leave it out.
func TestMCPServerWithoutAStopContextIsNotBuilt(t *testing.T) {
	t.Parallel()
	log, err := audit.Open(filepath.Join(t.TempDir(), "audit.jsonl"))
	if err != nil {
		t.Fatalf("open audit log: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	g := gate.New(gate.Config{
		End:   endNone,
		Audit: log, Core: &fakeCore{}, Tools: catalog.All(), Timeout: 5 * time.Second,
		Approvals: approval.New(log, nil, time.Now), Rules: soundRules{}, App: "local_ha_airlock",
	})
	//nolint:staticcheck // a nil context is what the test hands New on purpose
	if server, err := mcpserver.New(nil, g, catalog.All(), "test", mcpserver.Holding{}); err == nil || server != nil {
		t.Fatalf("New without a stop context: a server built %t, error %v; want no server and an error", server != nil, err)
	}
}

func TestServerOffersExactlyTheCatalogue(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	session := connect(t, f, localToken)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	listed, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}

	want := catalog.All()
	if len(listed.Tools) != len(want) {
		t.Fatalf("%d tools listed, catalogue has %d", len(listed.Tools), len(want))
	}
	for _, tool := range want {
		found := false
		for _, got := range listed.Tools {
			if got.Name == tool.Name {
				found = true
				if got.Annotations == nil || got.Annotations.ReadOnlyHint != (tool.Tier == catalog.R0) {
					t.Errorf("tool %s: read-only hint does not follow its tier", tool.Name)
				}
			}
		}
		if !found {
			t.Errorf("catalogue tool %s is not offered", tool.Name)
		}
	}
}

func TestRequestWithoutAValidTokenIsRefusedBeforeTheServer(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	for name, header := range map[string]string{"no token": "", "wrong token": "Bearer nonsense"} {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, f.url,
			strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"system_log_list"}}`))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s: status %d, want 401", name, resp.StatusCode)
		}
		if challenge := resp.Header.Get("WWW-Authenticate"); !strings.Contains(challenge, metadataURL) {
			t.Errorf("%s: challenge %q does not name the resource metadata", name, challenge)
		}
	}
	if f.core.count() != 0 {
		t.Fatal("Home Assistant was reached without a valid token")
	}
}

func TestToolCallOfAnAllowedClientPassesTheWholeChain(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	session := connect(t, f, localToken)

	text, isError := call(t, session, "system_log_list", map[string]any{"limit": 10})

	if isError {
		t.Fatalf("call failed: %s", text)
	}
	var wrapped struct {
		Notice string `json:"notice"`
	}
	if err := json.Unmarshal([]byte(text), &wrapped); err != nil {
		t.Fatalf("result is not JSON: %v", err)
	}
	if wrapped.Notice != gate.Notice || !strings.Contains(text, "homeassistant.components.mqtt") {
		t.Fatalf("result = %s", text)
	}
	if strings.Contains(text, "hunter2pass") {
		t.Fatalf("a credential reached the client: %s", text)
	}
	audited := f.auditText(t)
	if !strings.Contains(audited, `"client":"client-local"`) || !strings.Contains(audited, `"decision":"allow"`) ||
		!strings.Contains(audited, `"tool":"system_log_list"`) {
		t.Fatalf("audit log:\n%s", audited)
	}
	if strings.Contains(audited, "hunter2pass") {
		t.Fatalf("a credential reached the audit log:\n%s", audited)
	}
}

func TestToolCallOfAClientNoRuleOpensRunsNothing(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	session := connect(t, f, remoteToken)

	text, isError := call(t, session, "config_entries_list", nil)

	if !isError || !strings.Contains(text, "rules do not allow") {
		t.Fatalf("result = %q, isError = %t", text, isError)
	}
	if f.core.count() != 0 {
		t.Fatal("Home Assistant was reached although no rule opens the call")
	}
	audited := f.auditText(t)
	if !strings.Contains(audited, `"client":"client-remote"`) || !strings.Contains(audited, `"decision":"deny"`) {
		t.Fatalf("audit log:\n%s", audited)
	}
}

func TestCallOfAnUndeclaredToolIsRefusedAndRecorded(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	session := connect(t, f, localToken)

	text, isError := call(t, session, "call_any_service", map[string]any{"domain": "lock", "service": "unlock"})

	if !isError || !strings.Contains(text, "no such tool") {
		t.Fatalf("result = %q, isError = %t", text, isError)
	}
	if f.core.count() != 0 {
		t.Fatal("Home Assistant was reached by an undeclared tool")
	}
	audited := f.auditText(t)
	if !strings.Contains(audited, `"tool":"call_any_service"`) || !strings.Contains(audited, `"decision":"unknown_tool"`) {
		t.Fatalf("audit log:\n%s", audited)
	}
}

func TestRequestUnderAnotherHostNameIsRefused(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, f.url,
		strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"system_log_list"}}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "attacker.example"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+localToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusMisdirectedRequest {
		t.Fatalf("status %d, want 421", resp.StatusCode)
	}
	if f.core.count() != 0 {
		t.Fatal("Home Assistant was reached under a foreign host name")
	}
}

// A call the policy wants approved, over MCP: the client is told in plain
// words that nothing ran, cannot approve anything itself, and gets the
// result once an administrator approved.
func TestCallWaitingForApprovalIsReportedAsNotRunAndRunsAfterTheApproval(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	session := connect(t, f, localToken)
	args := map[string]any{"entity_id": "light.lamp"}

	text, isError := call(t, session, "light_turn_on", args)
	if isError || !strings.HasPrefix(text, "NOT RUN YET") || f.core.countOf("call_service") != 0 {
		t.Fatalf("waiting call: isError = %t, %d service calls, %s", isError, f.core.countOf("call_service"), text)
	}
	pending := f.approvals.Pending()
	if len(pending) != 1 || pending[0].Client != "client-local" || strings.Contains(text, pending[0].ID) {
		t.Fatalf("pending = %+v; the text for the client must not name the request: %s", pending, text)
	}
	if err := f.approvals.Decide(context.Background(), pending[0].ID, true, "admin-1"); err != nil {
		t.Fatalf("decide: %v", err)
	}

	text, isError = call(t, session, "light_turn_on", args)
	if isError || !strings.Contains(text, `"called":"light.turn_on"`) || f.core.countOf("call_service") != 1 {
		t.Fatalf("call after approval: isError = %t, %d service calls, %s", isError, f.core.countOf("call_service"), text)
	}
	if audited := f.auditText(t); !strings.Contains(audited, `"event":"action_approved"`) || !strings.Contains(audited, `"approver":"admin-1"`) {
		t.Fatalf("audit log:\n%s", audited)
	}
}

// soundRules is a rule set in order: the local profile reads everything
// and controls what carries the label airlock, after an approval.
type soundRules struct{}

func (soundRules) InForce() ([]rules.Rule, string, error) {
	local := rules.Clients{Profile: rules.Names{rules.ProfileLocal}}
	return []rules.Rule{
		{
			ID: "read", Enabled: true, Clients: local, Subject: rules.Selector{All: true},
			Classes: []rules.Class{rules.Read, rules.Diagnose}, Effect: rules.Allow,
		},
		{
			ID: "control", Enabled: true, Clients: local, Subject: rules.Selector{Labels: []string{"airlock"}},
			Classes: []rules.Class{rules.Control}, Effect: rules.Ask,
		},
	}, "sound", nil
}

// Do refuses: this stand-in speaks no REST.
func (*fakeCore) Do(context.Context, string, string, string, any, any) error {
	return errors.New("this stand-in speaks no REST")
}

// refusingLog is an audit log that takes no entry and answers err.
type refusingLog struct{ err error }

func (r refusingLog) Append(context.Context, audit.Entry) (audit.Receipt, error) {
	return audit.Receipt{}, r.err
}

// A call the audit log refuses because it takes no more records after a
// failed write tells the client to stop and name it to the administrator;
// any other refusal of the log keeps the general sentence.
func TestACallSaysWhenTheAuditLogRefuses(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		err  error
		want string
	}{
		{fmt.Errorf("%w: sync audit log: input/output error", audit.ErrFailed), "takes no more records until ha-airlock is restarted"},
		{errors.New("disk full"), "could not be recorded in the audit log, so no result is returned"},
	} {
		f := newFixtureWith(t, func(gate.Appender) gate.Appender { return refusingLog{c.err} })
		session := connect(t, f, localToken)

		text, isError := call(t, session, "system_log_list", map[string]any{"limit": 10})

		if !isError || !strings.Contains(text, c.want) || strings.Contains(text, "homeassistant.components.mqtt") {
			t.Errorf("log answering %v: %q (error %v), want %q", c.err, text, isError, c.want)
		}
	}
}

func (*fakeCore) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}

// endNone ends no client: these tests stay within the allowance.
func endNone(context.Context, string, string) error { return nil }

// The token of a held call is verified again before the call runs: one that
// expired meanwhile, or stands for another client, runs nothing. The
// control is the token that is still good. It is a held call of a rule's
// ask, beside the changes of configuration the served tests hold.
func TestHeldCallRunsOnlyUnderTheTokenItCameWith(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		client string
		valid  time.Duration
		runs   int
	}{
		"still good":     {"client-local", time.Hour, 1},
		"expired":        {"client-local", -time.Second, 0},
		"another client": {"client-other", time.Hour, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var later atomic.Bool
			f := newHoldingFixture(t, func(log gate.Appender) gate.Appender { return log }, 10*time.Second,
				func(ctx context.Context, token string, r *http.Request) (*auth.TokenInfo, error) {
					if later.Load() {
						return mcpserver.TokenInfo(c.client, rules.ProfileLocal, "grant", time.Now().Add(c.valid)), nil
					}
					return verify(ctx, token, r)
				})
			session := connect(t, f, localToken)
			go func() {
				for len(f.approvals.Pending()) == 0 {
					time.Sleep(5 * time.Millisecond)
				}
				later.Store(true)
				_ = f.approvals.Decide(context.Background(), f.approvals.Pending()[0].ID, true, "admin")
			}()
			text, isError := call(t, session, "light_turn_on", map[string]any{"entity_id": "light.lamp"})
			if n := f.core.countOf("call_service"); n != c.runs || strings.HasPrefix(text, "NOT RUN YET") != (c.runs == 0) {
				t.Fatalf("%d calls ran, want %d; isError %t: %s", n, c.runs, isError, text)
			}
			// Nor is the owner asked about a call of someone else.
			if waiting := f.approvals.Pending(); len(waiting) != 0 {
				t.Fatalf("the owner is asked again: %+v", waiting)
			}
		})
	}
}
