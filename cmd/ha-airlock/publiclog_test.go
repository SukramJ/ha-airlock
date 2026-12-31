// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/oauth"
)

// publicRequest sends one request to the public listener through the proxy
// and returns the status.
func (r *running) publicRequest(t *testing.T, method, path string, change func(*http.Request)) int {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, publicURL+path, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	if change != nil {
		change(req)
	}
	return fetchPage(t, r.browser(), req).status
}

func TestPublicRequestsAreLoggedWithTheirAnswer(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	for _, tc := range []struct {
		method, path string
		status       int
		line         string
	}{
		{http.MethodPost, oauth.PathMCP, 401, `level=WARN msg="public request" method=POST path=/mcp status=401`},
		{http.MethodGet, oauth.PathServerMetadata, 200, `level=INFO msg="public request" method=GET path=/.well-known/oauth-authorization-server status=200`},
		{http.MethodPost, oauth.PathToken, 400, `level=WARN msg="public request" method=POST path=/oauth/token status=400`},
	} {
		if got := r.publicRequest(t, tc.method, tc.path, nil); got != tc.status {
			t.Fatalf("%s %s: status %d, want %d", tc.method, tc.path, got, tc.status)
		}
		if log := r.log.String(); !strings.Contains(log, tc.line) {
			t.Fatalf("%s %s left no line %q:\n%s", tc.method, tc.path, tc.line, log)
		}
	}
}

func TestEveryPublicPathIsServedAndLoggedByItsName(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	for _, path := range oauth.PublicPaths() {
		// No path serves PUT: each answers a refusal, and none a 404.
		if got := r.publicRequest(t, http.MethodPut, path, nil); got == http.StatusNotFound {
			t.Errorf("%s is not served", path)
		}
		if log := r.log.String(); !strings.Contains(log, "method=PUT path="+path+" status=") {
			t.Errorf("%s left no line of its name:\n%s", path, log)
		}
	}
}

func TestPublicRequestUnderAnotherHostIsLogged(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	// Not through the proxy's transport, which sets the public host.
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://"+r.public+oauth.PathMCP, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "marker-host.example"
	if got := fetchPage(t, http.DefaultClient, req).status; got != http.StatusMisdirectedRequest {
		t.Fatalf("status %d, want 421", got)
	}
	log := r.log.String()
	if !strings.Contains(log, `level=WARN msg="public request" method=POST path=/mcp status=421`) {
		t.Fatalf("the refused host left no line:\n%s", log)
	}
	if strings.Contains(log, "marker-host") {
		t.Fatalf("the log names the peer's host:\n%s", log)
	}
}

func TestPublicLogCarriesNothingThePeerWrote(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.publicRequest(t, "MARKERMETHOD", "/marker-path?marker-query=1", func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer marker-bearer")
		req.Header.Set("User-Agent", "marker-agent")
	})
	r.publicRequest(t, http.MethodPost, oauth.PathMCP+"?marker-query=1", func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer marker-bearer")
	})
	log := r.log.String()
	for _, line := range []string{`msg="public request" method=other path=other status=404`, `msg="public request" method=POST path=/mcp status=401`} {
		if !strings.Contains(log, line) {
			t.Errorf("no line %q:\n%s", line, log)
		}
	}
	if strings.Contains(strings.ToLower(log), "marker") {
		t.Errorf("the log holds what the peer wrote:\n%s", log)
	}
}

// A refused authorization request says why in ha-airlock's words and names
// the client's host, cut short; nothing else of it is written, and the lines
// are counted with the others.
func TestRefusedAuthorizationRequestsAreLoggedBoundedAndByHostOnly(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	host := strings.Repeat("a", 90) + ".example." + strings.Repeat("b", 5000)
	for range 50 {
		q := url.Values{"client_id": {"https://" + host + "/marker-path"}, "state": {"marker-state"}, "redirect_uri": {"https://marker.example/cb"}}
		if got := r.publicRequest(t, http.MethodGet, oauth.PathAuthorize+"?"+q.Encode(), nil); got != http.StatusBadRequest {
			t.Fatalf("status %d, want 400", got)
		}
	}
	log := r.log.String()
	line := `msg="public request" method=GET path=/oauth/authorize status=400 reason="the client could not be identified" client_host=` + host[:100] + "\n"
	if got := strings.Count(log, line); got != publicLogLines {
		t.Errorf("%d lines %q, want %d:\n%.3000s", got, line, publicLogLines, log)
	}
	if strings.Contains(log, "marker") || strings.Contains(log, "authorization request refused") {
		t.Errorf("the log holds more of the request:\n%.3000s", log)
	}
}

func TestPublicLogOfOnePathIsBounded(t *testing.T) {
	t.Parallel()
	var ahead atomic.Int64
	at := time.Now()
	r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, func(env *environment) {
		env.now = func() time.Time { return at.Add(time.Duration(ahead.Load())) }
	})
	const line = `msg="public request" method=POST path=/mcp status=401`
	for range 50 {
		r.publicRequest(t, http.MethodPost, oauth.PathMCP, nil)
	}
	if got := strings.Count(r.log.String(), line); got != publicLogLines {
		t.Fatalf("50 refusals left %d lines, want %d", got, publicLogLines)
	}
	if got := strings.Count(r.log.String(), `msg="further public requests answered like this are not logged for now" path=/mcp status=401`); got != 1 {
		t.Fatalf("the end of the lines was said %d times, want once:\n%s", got, r.log.String())
	}
	r.publicRequest(t, http.MethodPost, oauth.PathToken, nil)
	if log := r.log.String(); !strings.Contains(log, `path=/oauth/token status=400`) {
		t.Fatalf("a flood on /mcp hid the token endpoint:\n%s", log)
	}
	other, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://"+r.public+oauth.PathMCP, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	fetchPage(t, http.DefaultClient, other)
	if log := r.log.String(); !strings.Contains(log, `path=/mcp status=421`) {
		t.Fatalf("a flood of 401 hid another answer on the same path:\n%s", log)
	}
	ahead.Store(int64(publicLogWindow))
	r.publicRequest(t, http.MethodPost, oauth.PathMCP, nil)
	log := r.log.String()
	if !strings.Contains(log, `msg="public requests were not logged" path=/mcp status=401 count=40`) {
		t.Errorf("the next window does not say how many were left out:\n%s", log)
	}
	if got := strings.Count(log, line); got != publicLogLines+1 {
		t.Errorf("%d lines after the window, want %d", got, publicLogLines+1)
	}
}

func TestSuccessfulMCPRequestAndWaitingPageLeaveNoPublicLine(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		path   string
		status int
		line   string // empty: none
	}{
		{oauth.PathMCP, http.StatusOK, ""},
		{oauth.PathMCP, http.StatusAccepted, ""},
		{oauth.PathWait, http.StatusOK, ""},
		{oauth.PathWait, http.StatusFound, `level=INFO msg="public request" method=POST path=/oauth/authorize/wait status=302`},
		{oauth.PathMCP, http.StatusForbidden, `level=WARN msg="public request" method=POST path=/mcp status=403`},
		{oauth.PathMCP, http.StatusInternalServerError, `level=ERROR msg="public request" method=POST path=/mcp status=500`},
	} {
		log := &safeBuffer{}
		h := loggedPublic(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(tc.status) }), time.Now, slog.New(slog.NewTextHandler(log, nil)))
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodPost, tc.path, nil))
		if got := log.String(); (tc.line == "" && got != "") || !strings.Contains(got, tc.line) {
			t.Errorf("%s status %d: log %q, want %q", tc.path, tc.status, got, tc.line)
		}
	}
}

func TestPublicLogKeepsFlushReachable(t *testing.T) {
	t.Parallel()
	var flushed error
	h := loggedPublic(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		flushed = http.NewResponseController(w).Flush()
	}), time.Now, slog.New(slog.NewTextHandler(&safeBuffer{}, nil)))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, oauth.PathMCP, nil))
	if flushed != nil {
		t.Fatalf("a handler cannot flush through the log: %v", flushed)
	}
}
