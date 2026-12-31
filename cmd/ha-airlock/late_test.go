// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/oauth"
)

// slowRequest is a request to the public listener whose body the test sends
// in parts.
type slowRequest struct {
	conn net.Conn
}

// begin sends the headers of a POST that announces a body of size bytes.
func (r *running) begin(t *testing.T, addr, path, token string, size int) slowRequest {
	t.Helper()
	conn, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	public, err := url.Parse(publicURL)
	if err != nil {
		t.Fatal(err)
	}
	s := slowRequest{conn}
	s.send(t, fmt.Sprintf("POST %s HTTP/1.1\r\nHost: %s\r\nAuthorization: Bearer %s\r\nContent-Type: application/json\r\n"+
		"Accept: application/json, text/event-stream\r\nContent-Length: %d\r\n\r\n", path, public.Host, token, size))
	return s
}

func (s slowRequest) send(t *testing.T, part string) {
	t.Helper()
	if _, err := io.WriteString(s.conn, part); err != nil {
		t.Fatalf("send: %v", err)
	}
}

// answer reads the response.
func (s slowRequest) answer(t *testing.T) page {
	t.Helper()
	_ = s.conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	resp, err := http.ReadResponse(bufio.NewReader(s.conn), nil)
	if err != nil {
		t.Fatalf("read the answer: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read the answer: %v", err)
	}
	return page{status: resp.StatusCode, body: string(body), header: resp.Header}
}

// called counts the calls of the service Home Assistant received.
func (r *running) called(service string) int {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	n := 0
	for _, c := range r.home.Services {
		if c == service {
			n++
		}
	}
	return n
}

const lightCall = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"light_turn_on","arguments":{"entity_id":"light.desk"}}}`

// A request whose token was good when its headers came runs nothing once the
// access ended, however late its body arrives. The control is the same
// request with nothing revoked.
func TestServedRequestOpenedBeforeARevocationRunsNothingAfterIt(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]func(*testing.T, *working){
		"still approved": func(*testing.T, *working) {},
		"revoked":        func(t *testing.T, w *working) { t.Helper(); w.revokeAll(t) },
		"approved again": func(t *testing.T, w *working) { t.Helper(); w.revokeAll(t); w.authorize(t, "remote") },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := startWorking(t, nil)
			req := w.begin(t, w.public, oauth.PathMCP, w.token, len(lightCall))
			req.send(t, lightCall[:20])
			time.Sleep(300 * time.Millisecond) // the first check of the token
			end(t, w)
			req.send(t, lightCall[20:])
			got := req.answer(t)
			if got.status != http.StatusOK {
				t.Fatalf("status %d, so the token was not checked before the end: %s", got.status, got.body)
			}
			runs := name == "still approved"
			if sent := w.called("light.turn_on"); (sent != 0) != runs || strings.Contains(got.body, `"isError":true`) == runs {
				t.Fatalf("%d services were called: %s", sent, got.body)
			}
		})
	}
}

// What an administrator presses on the page reaches a call that is already
// under way: nothing is sent once tool calls are halted, the access is
// revoked or other rules are in force. The control presses nothing.
func TestServedCallUnderWayWritesNothingAfterThePageStoppedIt(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		press  func(*testing.T, *working)
		result string
	}{
		"nothing": {func(*testing.T, *working) {}, "ok"},
		"halted": {func(t *testing.T, w *working) {
			t.Helper()
			if got := w.setHalt(t, true); got.status != http.StatusOK {
				t.Errorf("halt: %d", got.status)
			}
		}, "refused: tool calls were halted"},
		"revoked":     {func(t *testing.T, w *working) { t.Helper(); w.revokeAll(t) }, "refused: the client's access ended"},
		"other rules": {func(t *testing.T, w *working) { t.Helper(); w.setRules(t, readEverything) }, "refused: the rules changed"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var w *working
			w = startWorking(t, func(env *environment) {
				env.tools = slices.Clone(env.tools)
				i := slices.IndexFunc(env.tools, func(tool catalog.Tool) bool { return tool.Name == "light_turn_on" })
				handler := env.tools[i].Handler
				env.tools[i].Handler = func(ctx context.Context, core catalog.Core, args json.RawMessage) (json.RawMessage, error) {
					return handler(ctx, ending{core, "call_service", false, func() { c.press(t, w) }}, args)
				}
			})
			text, isError := w.callToolWith(t, w.token, "light_turn_on", named("entity_id", "light.desk"))
			if sent := w.called("light.turn_on"); (sent != 0) != (c.result == "ok") || isError != (c.result != "ok") {
				t.Errorf("%d services were called: %s", sent, text)
			}
			if records, _ := w.callRecords(t, "light_turn_on"); len(records) != 2 || !strings.HasPrefix(records[1].Result, c.result) {
				t.Errorf("records: %+v", records)
			}
		})
	}
}
