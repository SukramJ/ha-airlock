// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package supervisor_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/supervisor"
)

func serve(t *testing.T, path, body string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path || r.Header.Get("Authorization") != "Bearer token" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestTheAppsSlugIsWhatTheSupervisorAnswersForSelf(t *testing.T) {
	url := serve(t, "/addons/self/info", `{"result":"ok","data":{"slug":"816cd011_ha_airlock","name":"ha-airlock"}}`)
	slug, err := supervisor.AppSlug(context.Background(), supervisor.API{URL: url, Token: "token"})
	if err != nil || slug != "816cd011_ha_airlock" {
		t.Fatalf("slug %q, %v", slug, err)
	}
}

func TestAnAnswerWithoutASlugIsAnError(t *testing.T) {
	for _, body := range []string{`{"result":"ok","data":{}}`, `{"result":"error","data":{"slug":"x"}}`, `not json`} {
		url := serve(t, "/addons/self/info", body)
		if slug, err := supervisor.AppSlug(context.Background(), supervisor.API{URL: url, Token: "token"}); err == nil {
			t.Errorf("%s: slug %q without an error", body, slug)
		}
	}
	if _, err := supervisor.AppSlug(context.Background(), supervisor.API{URL: serve(t, "/elsewhere", "{}"), Token: "token"}); err == nil {
		t.Error("a refused request gave a slug")
	}
}

func TestCoreURLTakesSchemeAndPortFromTheSupervisor(t *testing.T) {
	url := serve(t, "/core/info", `{"result":"ok","data":{"port":8123,"ssl":true}}`)
	got, err := supervisor.CoreURL(context.Background(), supervisor.API{URL: url, Token: "token"}, "homeassistant")
	if err != nil || got != "https://homeassistant:8123" {
		t.Fatalf("%q, %v", got, err)
	}
}

// G10: where the Supervisor names its socket, every request goes over it
// and carries no token. The URL's host is one no resolver knows, so a
// request that went over TCP would fail.
func TestTheSocketIsUsedWhenGiven(t *testing.T) {
	dir, err := os.MkdirTemp("", "sup")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "api.sock")
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	var tokens []string
	var mu sync.Mutex
	srv := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		tokens = append(tokens, r.Header.Get("Authorization"))
		mu.Unlock()
		_, _ = w.Write([]byte(`{"result":"ok","data":{"slug":"816cd011_ha_airlock","port":8123}}`))
	})}
	go func() { _ = srv.Serve(listener) }()
	t.Cleanup(func() { _ = srv.Close() })

	api := supervisor.API{URL: "http://supervisor.invalid", Token: "token", Socket: path}
	if slug, err := supervisor.AppSlug(context.Background(), api); err != nil || slug != "816cd011_ha_airlock" {
		t.Fatalf("slug %q, %v", slug, err)
	}
	if core, err := supervisor.CoreURL(context.Background(), api, "homeassistant"); err != nil || core != "http://homeassistant:8123" {
		t.Fatalf("core %q, %v", core, err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(tokens) != 2 || tokens[0] != "" || tokens[1] != "" {
		t.Fatalf("authorization headers on the socket: %q", tokens)
	}
}

func TestWithoutASocketTheTokenGoesOverTCP(t *testing.T) {
	url := serve(t, "/addons/self/info", `{"result":"ok","data":{"slug":"s"}}`)
	api := supervisor.API{URL: url, Token: "token"}
	if api.NetDial() != nil || api.Way() != "tcp" {
		t.Fatal("TCP without a socket is not the network's own dial")
	}
	if slug, err := supervisor.AppSlug(context.Background(), api); err != nil || slug != "s" {
		t.Fatalf("slug %q, %v", slug, err)
	}
}

func TestTheEnvironmentNamesTheWay(t *testing.T) {
	env := map[string]string{"SUPERVISOR_SOCKET": "/run/supervisor/api/supervisor.sock"}
	api := supervisor.FromEnvironment(func(k string) string { return env[k] })
	if !api.Reachable() || api.Way() != "socket" || api.Token != "" {
		t.Fatalf("socket only: %+v", api)
	}
	if supervisor.FromEnvironment(func(string) string { return "" }).Reachable() {
		t.Fatal("an empty environment is reachable")
	}
}
