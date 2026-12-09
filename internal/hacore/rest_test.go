// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hacore_test

import (
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/hacore"
)

// restCore records what it received and answers with status and body.
type restCore struct {
	mu       sync.Mutex
	requests []string
	auth     []string
	bodies   []string
}

func newRESTCore(t *testing.T, status int, body string) (*restCore, *httptest.Server) {
	t.Helper()
	c := &restCore{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent, _ := io.ReadAll(r.Body)
		c.mu.Lock()
		c.requests = append(c.requests, r.Method+" "+r.URL.EscapedPath()+"?"+r.URL.RawQuery)
		c.auth = append(c.auth, r.Header.Get("Authorization"))
		c.bodies = append(c.bodies, r.Header.Get("Content-Type")+" "+string(sent))
		c.mu.Unlock()
		if strings.HasSuffix(r.URL.Path, "/moved") {
			http.Redirect(w, r, "http://elsewhere.test/", http.StatusFound)
			return
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	return c, server
}

func TestRESTSendsTheTokenAndTheBodyAndDecodesTheAnswer(t *testing.T) {
	t.Parallel()
	core, server := newRESTCore(t, http.StatusOK, `{"result":"ok"}`)
	var got struct {
		Result string `json:"result"`
	}
	err := hacore.NewREST(server.URL, "tok").Do(context.Background(), http.MethodPost, "/api/config/scene/config/{key}", "17",
		map[string]string{"name": "Evening"}, &got)
	if err != nil || got.Result != "ok" {
		t.Fatalf("do = %+v, %v", got, err)
	}
	core.mu.Lock()
	defer core.mu.Unlock()
	if len(core.requests) != 1 || core.requests[0] != "POST /api/config/scene/config/17?" || core.auth[0] != "Bearer tok" ||
		core.bodies[0] != `application/json {"name":"Evening"}` {
		t.Fatalf("core received %v %v %v", core.requests, core.auth, core.bodies)
	}
}

// A key is one path segment, whatever it holds: escaped, it cannot add a
// segment, a query or a fragment.
func TestRESTKeepsAKeyInItsSegment(t *testing.T) {
	t.Parallel()
	core, server := newRESTCore(t, http.StatusOK, `null`)
	if err := hacore.NewREST(server.URL, "tok").Do(context.Background(), http.MethodGet, "/api/config/scene/config/{key}", "../../auth?x=1#y", nil, nil); err != nil {
		t.Fatalf("do: %v", err)
	}
	core.mu.Lock()
	defer core.mu.Unlock()
	if core.requests[0] != "GET /api/config/scene/config/..%2F..%2Fauth%3Fx=1%23y?" {
		t.Fatalf("core received %v", core.requests)
	}
}

func TestRESTReportsTheStatusAndCoresMessage(t *testing.T) {
	t.Parallel()
	_, server := newRESTCore(t, http.StatusNotFound, `{"message":"Resource not found"}`)
	err := hacore.NewREST(server.URL, "tok").Do(context.Background(), http.MethodGet, "/api/config/scene/config/{key}", "9", nil, nil)
	var status *hacore.StatusError
	if !errors.As(err, &status) || status.Status != http.StatusNotFound || status.Message != "Resource not found" {
		t.Fatalf("err = %v", err)
	}
	if strings.Contains(err.Error(), "tok") {
		t.Errorf("the error repeats the token: %v", err)
	}
}

// The token goes to Core's address only: a redirect is not followed.
func TestRESTFollowsNoRedirect(t *testing.T) {
	t.Parallel()
	core, server := newRESTCore(t, http.StatusOK, `null`)
	err := hacore.NewREST(server.URL, "tok").Do(context.Background(), http.MethodGet, "/api/moved", "", nil, nil)
	var status *hacore.StatusError
	if !errors.As(err, &status) || status.Status != http.StatusFound {
		t.Fatalf("err = %v", err)
	}
	core.mu.Lock()
	defer core.mu.Unlock()
	if len(core.requests) != 1 {
		t.Fatalf("core received %v", core.requests)
	}
}

// A text read sends the one query key with its value and the token, reads
// text/plain to the limit and says when the answer went on beyond it.
func TestRESTTextSendsTheQueryAndReadsToTheLimit(t *testing.T) {
	t.Parallel()
	core, server := newTextCore(t, http.StatusOK, "text/plain; charset=utf-8", "a\nb\nc\n")
	rest := hacore.NewREST(server.URL, "tok")
	body, truncated, err := rest.Text(context.Background(), "/api/hassio/addons/{key}/logs", "core_ssh", "lines", 7, 6)
	if err != nil || body != "a\nb\nc\n" || truncated {
		t.Fatalf("text = %q, %t, %v", body, truncated, err)
	}
	body, truncated, err = rest.Text(context.Background(), "/api/hassio/host/logs", "", "", 0, 5)
	if err != nil || body != "a\nb\nc" || !truncated {
		t.Fatalf("cut text = %q, %t, %v", body, truncated, err)
	}
	core.mu.Lock()
	defer core.mu.Unlock()
	want := []string{"GET /api/hassio/addons/core_ssh/logs?lines=7", "GET /api/hassio/host/logs?"}
	if strings.Join(core.requests, "|") != strings.Join(want, "|") || core.auth[0] != "Bearer tok" {
		t.Errorf("requests %v, auth %v", core.requests, core.auth)
	}
}

// An answer that is not text/plain is not read as text, and a refusal is
// Core's status with its message.
func TestRESTTextRefusesAnotherContentTypeAndReportsTheStatus(t *testing.T) {
	t.Parallel()
	_, server := newTextCore(t, http.StatusOK, "application/json", `{"a":1}`)
	if _, _, err := hacore.NewREST(server.URL, "tok").Text(context.Background(), "/api/hassio/host/logs", "", "", 0, 100); err == nil {
		t.Error("a JSON answer is read as text")
	}
	_, server = newTextCore(t, http.StatusBadRequest, "application/json", `{"message":"Self is not an App"}`)
	_, _, err := hacore.NewREST(server.URL, "tok").Text(context.Background(), "/api/hassio/addons/{key}/logs", "self", "", 0, 100)
	var status *hacore.StatusError
	if !errors.As(err, &status) || status.Status != http.StatusBadRequest || status.Message != "Self is not an App" {
		t.Errorf("err = %v", err)
	}
	// The Supervisor's log routes may refuse in text: the status stands,
	// with no message.
	_, server = newTextCore(t, http.StatusBadRequest, "text/plain", "Self is not an App")
	_, _, err = hacore.NewREST(server.URL, "tok").Text(context.Background(), "/api/hassio/addons/{key}/logs", "self", "", 0, 100)
	if !errors.As(err, &status) || status.Status != http.StatusBadRequest || status.Message != "" {
		t.Errorf("text refusal: err = %v", err)
	}
}

// A compressed answer is decompressed by the transport, and the limit
// counts the bytes as decoded.
func TestRESTTextCountsTheLimitInDecodedBytes(t *testing.T) {
	t.Parallel()
	plain := strings.Repeat("line of the log\n", 1000)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			t.Errorf("Accept-Encoding = %q", r.Header.Get("Accept-Encoding"))
		}
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("Content-Encoding", "gzip")
		zw := gzip.NewWriter(w)
		_, _ = io.WriteString(zw, plain)
		_ = zw.Close()
	}))
	t.Cleanup(server.Close)
	body, truncated, err := hacore.NewREST(server.URL, "tok").Text(context.Background(), "/api/hassio/host/logs", "", "", 0, 8000)
	if err != nil || body != plain[:8000] || !truncated {
		t.Errorf("text = %d bytes, %t, %v", len(body), truncated, err)
	}
}

// A text read that never reached Core says so.
func TestRESTTextThatWasNotSentIsMarked(t *testing.T) {
	t.Parallel()
	_, server := newTextCore(t, http.StatusOK, "text/plain", "")
	url := server.URL
	server.Close()
	if _, _, err := hacore.NewREST(url, "tok").Text(context.Background(), "/api/hassio/host/logs", "", "", 0, 100); !errors.Is(err, hacore.ErrNotSent) {
		t.Errorf("err = %v, want ErrNotSent", err)
	}
}

func newTextCore(t *testing.T, status int, contentType, body string) (*restCore, *httptest.Server) {
	t.Helper()
	c := &restCore{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.mu.Lock()
		c.requests = append(c.requests, r.Method+" "+r.URL.EscapedPath()+"?"+r.URL.RawQuery)
		c.auth = append(c.auth, r.Header.Get("Authorization"))
		c.mu.Unlock()
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	return c, server
}
