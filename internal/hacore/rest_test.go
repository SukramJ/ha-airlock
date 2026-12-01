// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hacore_test

import (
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
