// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/oauth"
)

// closedWithin reads from the connection until the server ends it and fails
// the test if it is still open after d.
func closedWithin(t *testing.T, conn net.Conn, d time.Duration) string {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(d))
	got, err := io.ReadAll(conn)
	if errors.Is(err, os.ErrDeadlineExceeded) {
		t.Errorf("the connection is still open after %s", d)
	}
	return string(got)
}

// A request that does not arrive whole is ended after the time a request may
// take, on both listeners, whether or not anything of it is read: with and
// without a token, and on a path nobody serves.
func TestServedRequestThatDoesNotArriveIsEnded(t *testing.T) {
	t.Parallel()
	r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, func(env *environment) { env.readTimeout = 500 * time.Millisecond })
	token := r.authorize(t, "local")
	ingress := strings.TrimPrefix(r.ingress, "http://")
	for name, c := range map[string]struct{ addr, path, token string }{
		"token endpoint":      {r.public, oauth.PathToken, "none"},
		"MCP without a token": {r.public, oauth.PathMCP, "none"},
		"MCP":                 {r.public, oauth.PathMCP, token},
		"no such path":        {r.public, "/nowhere", "none"},
		"sidebar":             {ingress, "/api/v1/halt", "none"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := r.begin(t, c.addr, c.path, c.token, 1000)
			req.send(t, "{")
			closedWithin(t, req.conn, 5*time.Second)
		})
	}
}

// The time a request may take to arrive does not end one that has: a call
// held for the owner far longer is answered on the same connection.
func TestServedHeldCallOutlastsTheTimeARequestMayTake(t *testing.T) {
	t.Parallel()
	r, token := startScriptServer(t, map[string]string{"evening": scriptConfig(t, turnOn("light.allowed"))}, func(env *environment) {
		env.holdFor, env.readTimeout = 15*time.Second, 300*time.Millisecond
	})
	answered, id := r.callHeld(t.Context(), t, token)
	time.Sleep(time.Second)
	r.approve(t, id)
	if got := within(t, answered, 10*time.Second); got.err != nil || got.isError || strings.HasPrefix(got.text, "NOT RUN YET") || len(r.scriptPosts()) != 1 {
		t.Fatalf("%+v, %d scripts written", got, len(r.scriptPosts()))
	}
}

// A peer that is not the Supervisor is turned away as it connects: nothing it
// sends is read, nothing is answered, and however often it comes, the log
// gets a bounded number of lines that hold nothing it wrote.
func TestSidebarListenerTurnsAwayAForeignPeerAsItConnects(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`, netip.MustParseAddr("172.30.32.2"))
	for range 50 {
		conn, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", strings.TrimPrefix(r.ingress, "http://"))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.WriteString(conn, "GET /chosen-by-the-peer HTTP/1.1\r\nHost: x\r\n\r\n")
		if got := closedWithin(t, conn, 5*time.Second); got != "" {
			t.Fatalf("the peer was answered: %.200s", got)
		}
		_ = conn.Close()
	}
	log := r.log.String()
	if n := strings.Count(log, "that is not the Supervisor"); n == 0 || n > 12 || strings.Contains(log, "chosen-by-the-peer") {
		t.Fatalf("%d lines:\n%s", n, log)
	}
	if !strings.Contains(log, "peer=127.0.0.1") {
		t.Errorf("the log does not name the peer:\n%s", log)
	}
}

// Behind the listener the handler looks at the peer once more.
func TestSidebarHandlerAnswersTheSupervisorOnly(t *testing.T) {
	t.Parallel()
	served := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	h := onlyFrom([]netip.Addr{netip.MustParseAddr("172.30.32.2")}, served, slog.New(slog.DiscardHandler))
	for peer, want := range map[string]int{
		"172.30.32.2:4000": http.StatusNoContent, "[::ffff:172.30.32.2]:4000": http.StatusNoContent,
		"172.30.33.7:4000": http.StatusForbidden, "": http.StatusForbidden,
	} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody)
		req.RemoteAddr = peer
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("%q: status %d, want %d", peer, rec.Code, want)
		}
	}
}
