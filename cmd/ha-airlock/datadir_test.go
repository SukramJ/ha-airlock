// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/oauth"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

// leftovers are the temp files a write killed before its rename leaves,
// one per store of the data directory.
var leftovers = []string{
	".grants-1", ".changes-1", ".rules-1", ".preferences-1",
	".registry-baseline-1", ".credential-1", ".halted-1",
}

// listing is what a data directory holds: every name with its size and
// modification time, and the audit log's bytes.
func listing(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	lines := make([]string, 0, len(entries))
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, fmt.Sprintf("%s %d %s", e.Name(), info.Size(), info.ModTime().Format(time.RFC3339Nano)))
	}
	sort.Strings(lines)
	data, err := os.ReadFile(filepath.Join(dir, "audit.jsonl")) //nolint:gosec // test file below t.TempDir
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(lines, "\n") + "\n" + string(data)
}

// The audit log's lock is the data directory's lock (ADR 0014): while
// another process holds it, neither the server nor the provision command
// opens, writes or sweeps anything there. The control is the same
// directory once the holder is gone: the server starts, sweeps every
// leftover and writes its stores; the provision command sweeps the
// credential's.
func TestNothingInTheDataDirectoryIsTouchedWithoutTheAuditLock(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for _, name := range leftovers {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	holder, err := audit.Open(filepath.Join(dir, "audit.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	before := listing(t, dir)
	home := provisiontest.NewHome(t)

	var code int
	refused := launch(t, launchSpec{home: home, dataDir: dir, exited: &code})
	if code != exitFailed {
		t.Fatalf("serve beside the holder: exit %d; log:\n%s", code, refused.log.String())
	}
	code, out := provisionBeside(&running{home: home, dataDir: dir})
	if code != exitFailed || !strings.Contains(out, "audit log is in use") {
		t.Fatalf("provision beside the holder: exit %d; log:\n%s", code, out)
	}
	if after := listing(t, dir); after != before {
		t.Fatalf("the data directory changed without the lock:\nbefore:\n%s\nafter:\n%s", before, after)
	}

	if err := holder.Close(); err != nil {
		t.Fatal(err)
	}
	r := launch(t, launchSpec{home: home, dataDir: dir})
	r.stop()
	for _, name := range leftovers {
		if _, err := os.Stat(filepath.Join(dir, name)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("leftover %s after a start: %v", name, err)
		}
	}
	for _, name := range []string{"rules.json", "core-credential.json"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("store %s after a start: %v", name, err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, ".credential-2"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, out = provisionBeside(&running{home: home, dataDir: dir})
	if _, err := os.Stat(filepath.Join(dir, ".credential-2")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("provision left the credential's leftover: %v; log:\n%s", err, out)
	}
}

// The kill switch on the server as main builds it comes back engaged
// after its flag was lost, because the audit log's last record of it says
// engaged; it refuses a tool call and stores the flag again. The control
// is a switch released before the stop: it starts released.
func TestTheKillSwitchStaysEngagedWhenItsFlagIsLost(t *testing.T) {
	t.Parallel()
	options := `{"public_url":"` + publicURL + `"}`
	for _, released := range []bool{false, true} {
		t.Run(fmt.Sprintf("released=%t", released), func(t *testing.T) {
			t.Parallel()
			first := launch(t, launchSpec{options: options})
			if got := first.setHalt(t, true); got.status != http.StatusOK {
				t.Fatalf("engage: %d %s", got.status, got.body)
			}
			if released {
				if got := first.setHalt(t, false); got.status != http.StatusOK {
					t.Fatalf("release: %d %s", got.status, got.body)
				}
			}
			first.stop()
			flag := filepath.Join(first.dataDir, "halted")
			if err := os.Remove(flag); err != nil && !errors.Is(err, os.ErrNotExist) {
				t.Fatal(err)
			}

			r := launch(t, launchSpec{home: first.home, dataDir: first.dataDir, options: options})
			status := r.apiRequest(t, http.MethodGet, "/api/v1/status", "admin-user-id", "system-admin", r.pageToken(t)).body
			text, isError := r.callTool(t, r.authorize(t, "local"), "system_log_list")
			_, flagErr := os.Stat(flag)

			if released {
				if !strings.Contains(status, `"halted":false`) || isError || !errors.Is(flagErr, os.ErrNotExist) {
					t.Fatalf("released switch after a restart: status %s; tool error %t: %s; flag: %v", status, isError, text, flagErr)
				}
				return
			}
			if !strings.Contains(status, `"halted":true`) {
				t.Fatalf("status after the flag was lost: %s", status)
			}
			if !isError || !strings.Contains(text, "halted") {
				t.Fatalf("tool result after the flag was lost: isError = %t, %s", isError, text)
			}
			if flagErr != nil {
				t.Fatalf("the flag was not stored again: %v", flagErr)
			}
		})
	}
}

// failingListener is a listener whose Accept fails once fail is closed.
type failingListener struct {
	net.Listener
	fail <-chan struct{}
}

func (l failingListener) Accept() (net.Conn, error) {
	type accepted struct {
		conn net.Conn
		err  error
	}
	got := make(chan accepted, 1)
	go func() {
		c, err := l.Listener.Accept()
		got <- accepted{c, err}
	}()
	select {
	case a := <-got:
		return a.conn, a.err
	case <-l.fail:
		_ = l.Close()
		return nil, errors.New("accept failed on purpose")
	}
}

// A listener that fails ends the server: run returns a failure, the log
// says which listener, and the data directory's lock is released. The
// control is the same server without the failure: it serves on.
func TestAListenerThatFailsEndsTheServer(t *testing.T) {
	t.Parallel()
	for _, fails := range []bool{false, true} {
		t.Run(fmt.Sprintf("fails=%t", fails), func(t *testing.T) {
			t.Parallel()
			fail := make(chan struct{})
			r := launch(t, launchSpec{change: func(env *environment) {
				env.listen = func(ctx context.Context, network, addr string) (net.Listener, error) {
					ln, err := (&net.ListenConfig{}).Listen(ctx, network, addr)
					if err != nil {
						return nil, err
					}
					return failingListener{ln, fail}, nil
				}
			}})
			if fails {
				close(fail)
			}
			select {
			case <-r.exited:
				if !fails {
					t.Fatalf("the server ended without a failure; log:\n%s", r.log.String())
				}
			case <-time.After(5 * time.Second):
				if fails {
					t.Fatalf("the server did not end after its listener failed; log:\n%s", r.log.String())
				}
				return
			}
			if r.code != exitFailed || !regexp.MustCompile(`(ingress|public) listener: accept failed on purpose`).MatchString(r.log.String()) {
				t.Fatalf("exit %d; log:\n%s", r.code, r.log.String())
			}
			log, err := audit.Open(filepath.Join(r.dataDir, "audit.jsonl"))
			if err != nil {
				t.Fatalf("the audit log is still locked: %v", err)
			}
			_ = log.Close()
		})
	}
}

// A request still running when the shutdown grace ends is cut: once run
// has returned, its connection is closed. The request sends its headers
// and half its body, so that either its handler or the server, draining
// the body after it, waits for the rest; the log line says the grace
// ended with it still running. The control is an idle connection, which
// the graceful shutdown closes on its own.
func TestARequestThatOutlivesTheShutdownIsCutBeforeTheServerReturns(t *testing.T) {
	t.Parallel()
	for _, busy := range []bool{false, true} {
		t.Run(fmt.Sprintf("busy=%t", busy), func(t *testing.T) {
			t.Parallel()
			r := launch(t, launchSpec{change: func(env *environment) { env.shutdownGrace = 50 * time.Millisecond }})
			token := r.pageToken(t)
			conn, err := (&net.Dialer{}).DialContext(context.Background(), "tcp", strings.TrimPrefix(r.ingress, "http://"))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = conn.Close() }()
			if busy {
				body := `{"engage":true}`
				_, err = fmt.Fprintf(conn, "POST /api/v1/halt HTTP/1.1\r\nHost: airlock\r\nContent-Type: application/json\r\n"+
					"X-Remote-User-Id: admin-user-id\r\nX-Remote-User-Display-Name: Ada Admin\r\nX-Remote-User-Groups: system-admin\r\n"+
					"X-Airlock-Token: %s\r\nContent-Length: %d\r\n\r\n%s", token, len(body), body[:len(body)/2])
			} else {
				_, err = fmt.Fprint(conn, "GET /api/v1/status HTTP/1.1\r\nHost: airlock\r\n\r\n")
				if err == nil {
					var resp *http.Response
					if resp, err = http.ReadResponse(bufio.NewReader(conn), nil); err == nil {
						_ = resp.Body.Close()
					}
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			time.Sleep(100 * time.Millisecond) // the handler reads the body
			r.stop()

			if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
				t.Fatal(err)
			}
			var ne net.Error
			if _, err := io.ReadAll(conn); errors.As(err, &ne) && ne.Timeout() {
				t.Fatalf("the connection is still open after the server returned; log:\n%s", r.log.String())
			}
			if busy && !strings.Contains(r.log.String(), "requests still ran after the shutdown grace") {
				t.Fatalf("the cut is not logged; log:\n%s", r.log.String())
			}
		})
	}
}

// callInBackground calls the tool through the public listener on a
// goroutine of its own and closes the returned channel once the call has
// returned, whatever it returned: a call cut by the stop has no answer.
func (r *running) callInBackground(accessToken, name string, args any) <-chan struct{} {
	called := make(chan struct{})
	go func() {
		defer close(called)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		client := mcp.NewClient(&mcp.Implementation{Name: "wiring-test", Version: "1"}, nil)
		session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
			Endpoint:             publicURL + oauth.PathMCP,
			HTTPClient:           &http.Client{Transport: throughProxy{addr: r.public, bearer: accessToken}},
			DisableStandaloneSSE: true,
		}, nil)
		if err != nil {
			return
		}
		defer func() { _ = session.Close() }()
		params := &mcp.CallToolParams{Name: name}
		if args != nil {
			params.Arguments = args
		}
		_, _ = session.CallTool(ctx, params)
	}()
	return called
}

// replaceHandler serves the catalogue with the handler of the named tool
// replaced.
func replaceHandler(env *environment, name string, handler catalog.Handler) {
	env.tools = catalog.All()
	for i := range env.tools {
		if tool := &env.tools[i]; tool.Name == name {
			tool.Handler = handler
		}
	}
}

// auditRecord is what a test reads of one line of the audit log.
type auditRecord struct {
	Seq    uint64 `json:"seq"`
	Event  string `json:"event"`
	Tool   string `json:"tool"`
	Result string `json:"result"`
	Phase  string `json:"phase"`
	Intent uint64 `json:"intent"`
}

// auditRecords reads the data directory's audit log once its chain has
// verified, with what the verification found.
func auditRecords(t *testing.T, dataDir string) ([]auditRecord, audit.Summary) {
	t.Helper()
	path := filepath.Join(dataDir, "audit.jsonl")
	summary, err := audit.VerifyFile(path)
	if err != nil {
		t.Fatalf("audit log does not verify: %v", err)
	}
	data, err := os.ReadFile(path) //nolint:gosec // test file below t.TempDir
	if err != nil {
		t.Fatal(err)
	}
	var records []auditRecord
	for line := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
		var stored struct {
			Entry auditRecord `json:"entry"`
		}
		if err := json.Unmarshal([]byte(line), &stored); err != nil {
			t.Fatalf("audit line %q: %v", line, err)
		}
		records = append(records, stored.Entry)
	}
	return records, summary
}

// The MCP SDK hands a tool call a context that the end of its HTTP request
// does not cancel; the server's cut reaches the call all the same, through
// the requests' context the composition root hands mcpserver. A call that
// honours its context ends inside the second grace: nothing is logged as
// outliving the closed connection, and its audit record says it ended in
// an error, for the audit covers every call, also at the cut. The control
// is a call that ignores its context: it outlives the cut, and the server
// waits one grace for it, says so in the log and returns.
func TestAToolCallIsEndedAtTheCut(t *testing.T) {
	t.Parallel()
	for _, honours := range []bool{true, false} {
		name := map[bool]string{true: "honours", false: "ignores"}[honours]
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			entered, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			t.Cleanup(func() { once.Do(func() { close(release) }) })
			r := launch(t, launchSpec{options: `{"public_url":"` + publicURL + `"}`, change: func(env *environment) {
				env.shutdownGrace = 500 * time.Millisecond
				replaceHandler(env, "system_log_list", func(ctx context.Context, _ catalog.Core, _ json.RawMessage) (json.RawMessage, error) {
					close(entered)
					if honours {
						<-ctx.Done()
						return nil, ctx.Err()
					}
					<-release // the context is ignored on purpose
					return json.RawMessage(`[]`), nil
				})
			}})
			r.callInBackground(r.authorize(t, "local"), "system_log_list", nil)
			select {
			case <-entered:
			case <-time.After(10 * time.Second):
				t.Fatalf("the tool was not called; log:\n%s", r.log.String())
			}
			r.stop()

			log := r.log.String()
			if !strings.Contains(log, "requests still ran after the shutdown grace") {
				t.Fatalf("the call did not run into the cut; log:\n%s", log)
			}
			outlived := strings.Contains(log, "a request outlived its closed connection")
			if !honours {
				if !outlived {
					t.Fatalf("a call that ignores its context is not logged as outliving the cut; log:\n%s", log)
				}
				return
			}
			if outlived {
				t.Fatalf("a call that honours its context outlived the cut: the cut did not reach it; log:\n%s", log)
			}
			records, _ := auditRecords(t, r.dataDir)
			var results []string
			for _, rec := range records {
				if rec.Event == "tool_call" && rec.Tool == "system_log_list" {
					results = append(results, rec.Result)
				}
			}
			if len(results) != 1 || !strings.HasPrefix(results[0], "error:") {
				t.Fatalf("records of the cut call: %q, want one whose result is an error", results)
			}
		})
	}
}

// A write cut at the stop has its outcome on record. One whose handler
// honours its context ends inside the second grace: the gate records its
// outcome, naming the intent, while the audit log is still open, and no
// intent is left open. One whose handler ignores its context outlives the
// stop: its intent stays open, and the next start closes it as
// outcome_unknown. That second case is the first crossing of the seam
// auditLog.CloseLeftOpen in serve, which ADR 0012's tests guard, through
// a stop: it adds no guard of its own.
//
// The handler of switch_turn_on is replaced: the stand-in Home Assistant
// answers its WebSocket commands with a responder of its own, which a
// test cannot hold, so the call is held in the handler instead.
func TestAWriteCutAtTheStopHasItsOutcome(t *testing.T) {
	t.Parallel()
	for _, honours := range []bool{true, false} {
		name := map[bool]string{true: "honours", false: "ignores"}[honours]
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			entered, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			t.Cleanup(func() { once.Do(func() { close(release) }) })
			options := `{"public_url":"` + publicURL + `"}`
			r := launch(t, launchSpec{options: options, change: func(env *environment) {
				env.shutdownGrace = 500 * time.Millisecond
				replaceHandler(env, "switch_turn_on", func(ctx context.Context, _ catalog.Core, _ json.RawMessage) (json.RawMessage, error) {
					close(entered)
					if honours {
						<-ctx.Done()
						return nil, ctx.Err()
					}
					<-release // the context is ignored on purpose
					return json.RawMessage(`null`), nil
				})
			}})
			r.home.Mu.Lock()
			r.home.CoreResults["config/entity_registry/get"] = `{"labels":[],"platform":"demo","name":null,"original_name":"Test",` +
				`"device_id":null,"area_id":null,"device_class":null,"original_device_class":null,"entity_category":null}`
			r.home.CoreResults["get_states"] = `[{"entity_id":"switch.guests","state":"off","attributes":{}}]`
			r.home.Mu.Unlock()
			r.setRules(t, readEverything, controlEverything)
			r.callInBackground(r.authorize(t, "local"), "switch_turn_on", map[string]any{"entity_id": "switch.guests"})
			select {
			case <-entered:
			case <-time.After(10 * time.Second):
				t.Fatalf("the tool was not called; log:\n%s", r.log.String())
			}
			r.stop()

			records, summary := auditRecords(t, r.dataDir)
			var intent uint64
			for _, rec := range records {
				if rec.Phase == audit.PhaseIntent && rec.Tool == "switch_turn_on" {
					intent = rec.Seq
				}
			}
			if intent == 0 {
				t.Fatalf("the write was not announced: %+v", records)
			}
			if honours {
				var outcomes []string
				for _, rec := range records {
					if rec.Intent == intent {
						outcomes = append(outcomes, rec.Result)
					}
				}
				if len(summary.Open) != 0 || len(outcomes) != 1 || !strings.HasPrefix(outcomes[0], "error:") {
					t.Fatalf("open intents %+v, outcomes of intent %d: %q, want none open and one error; log:\n%s",
						summary.Open, intent, outcomes, r.log.String())
				}
				return
			}
			if len(summary.Open) != 1 || summary.Open[0].Seq != intent {
				t.Fatalf("open intents %+v, want intent %d open after the stop", summary.Open, intent)
			}

			restarted := launch(t, launchSpec{home: r.home, dataDir: r.dataDir, options: options})
			restarted.stop()
			records, summary = auditRecords(t, r.dataDir)
			var unknown []string
			for _, rec := range records {
				if rec.Intent == intent {
					unknown = append(unknown, rec.Event)
				}
			}
			if len(summary.Open) != 0 || len(unknown) != 1 || unknown[0] != audit.EventOutcomeUnknown {
				t.Fatalf("after the restart: open intents %+v, records naming intent %d: %q, want one %s",
					summary.Open, intent, unknown, audit.EventOutcomeUnknown)
			}
		})
	}
}

// watchedListener closes accepted at the first call of Accept.
type watchedListener struct {
	net.Listener
	accepted chan struct{}
	once     sync.Once
}

func (l *watchedListener) Accept() (net.Conn, error) {
	l.once.Do(func() { close(l.accepted) })
	return l.Listener.Accept()
}

// Every listener is opened before any is served: when the second cannot be
// opened, the first has never accepted a connection, it is closed, run
// fails and the data directory's lock is released. The second listener
// waits for the first's Accept, for a while, before it fails, so that a
// server started early is seen. The control is the same server without the
// failure: both listeners serve.
func TestAListenerThatCannotBeOpenedStartsNoServer(t *testing.T) {
	t.Parallel()
	for _, fails := range []bool{true, false} {
		t.Run(fmt.Sprintf("fails=%t", fails), func(t *testing.T) {
			t.Parallel()
			var (
				mu    sync.Mutex
				first *watchedListener
			)
			change := func(env *environment) {
				env.listen = func(ctx context.Context, network, addr string) (net.Listener, error) {
					mu.Lock()
					opened := first
					mu.Unlock()
					if opened != nil && fails {
						select {
						case <-opened.accepted:
						case <-time.After(200 * time.Millisecond):
						}
						return nil, errors.New("listen failed on purpose")
					}
					ln, err := (&net.ListenConfig{}).Listen(ctx, network, addr)
					if err != nil || opened != nil {
						return ln, err
					}
					w := &watchedListener{Listener: ln, accepted: make(chan struct{})}
					mu.Lock()
					first = w
					mu.Unlock()
					return w, nil
				}
			}
			options := `{"public_url":"` + publicURL + `"}`
			if !fails {
				r := launch(t, launchSpec{options: options, change: change})
				if r.public == "" {
					t.Fatalf("the public listener is not served; log:\n%s", r.log.String())
				}
				getPage(t, &http.Client{}, r.ingress+"/api/v1/status") // fails the test unless it is answered
				return
			}
			var code int
			r := launch(t, launchSpec{options: options, change: change, exited: &code})
			if code != exitFailed || !strings.Contains(r.log.String(), "listen failed on purpose") {
				t.Fatalf("exit %d; log:\n%s", code, r.log.String())
			}
			select {
			case <-first.accepted:
				t.Fatalf("the first listener accepted before every listener was open; log:\n%s", r.log.String())
			default:
			}
			if conn, err := (&net.Dialer{Timeout: time.Second}).DialContext(t.Context(), "tcp", first.Addr().String()); err == nil {
				_ = conn.Close()
				t.Fatalf("the first listener is still open after run returned")
			}
			log, err := audit.Open(filepath.Join(r.dataDir, "audit.jsonl"))
			if err != nil {
				t.Fatalf("the audit log is still locked: %v", err)
			}
			_ = log.Close()
		})
	}
}
