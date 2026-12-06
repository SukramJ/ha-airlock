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

// A tool call that ignores its context outlives even the cut connection,
// because the MCP SDK runs it detached from its request; the server waits
// one grace for it, says so in the log, and returns. The control is the
// same call let go before the stop: nothing outlives, nothing is logged.
func TestAToolCallThatOutlivesTheCutIsLogged(t *testing.T) {
	t.Parallel()
	for _, outlives := range []bool{false, true} {
		t.Run(fmt.Sprintf("outlives=%t", outlives), func(t *testing.T) {
			t.Parallel()
			entered, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			t.Cleanup(func() { once.Do(func() { close(release) }) })
			r := launch(t, launchSpec{options: `{"public_url":"` + publicURL + `"}`, change: func(env *environment) {
				env.shutdownGrace = 50 * time.Millisecond
				env.tools = catalog.All()
				for i := range env.tools {
					if tool := &env.tools[i]; tool.Name == "system_log_list" {
						tool.Handler = func(context.Context, catalog.Core, json.RawMessage) (json.RawMessage, error) {
							close(entered)
							<-release // the context is ignored on purpose
							return json.RawMessage(`[]`), nil
						}
					}
				}
			}})
			accessToken := r.authorize(t, "local")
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
				_, _ = session.CallTool(ctx, &mcp.CallToolParams{Name: "system_log_list"})
			}()
			select {
			case <-entered:
			case <-time.After(10 * time.Second):
				t.Fatalf("the tool was not called; log:\n%s", r.log.String())
			}
			if !outlives {
				once.Do(func() { close(release) })
				<-called
			}
			r.stop()

			logged := strings.Contains(r.log.String(), "a request outlived its closed connection")
			if logged != outlives {
				t.Fatalf("outlives %t, logged %t; log:\n%s", outlives, logged, r.log.String())
			}
		})
	}
}
