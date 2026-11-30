// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/panel"
)

// apiRequest sends a request to the sidebar page's API on the ingress
// listener, with the user headers the Supervisor sets and the token.
func (r *running) apiRequest(t *testing.T, method, path, userID, groups, token string) page {
	t.Helper()
	var body io.Reader = http.NoBody
	if method != http.MethodGet {
		body = strings.NewReader(`{}`)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, r.ingress+path, body)
	if err != nil {
		t.Fatal(err)
	}
	if method != http.MethodGet {
		req.Header.Set("Content-Type", "application/json")
	}
	if userID != "" {
		req.Header.Set("X-Remote-User-Id", userID)
		req.Header.Set("X-Remote-User-Groups", groups)
	}
	if token != "" {
		req.Header.Set("X-Airlock-Token", token)
	}
	return fetchPage(t, http.DefaultClient, req)
}

// pageToken is the token the sidebar page hands an administrator.
func (r *running) pageToken(t *testing.T) string {
	t.Helper()
	token := formTokenRE.FindStringSubmatch(r.asAdmin(t, http.MethodGet, "/", nil).body)
	if token == nil {
		t.Fatal("the sidebar page carries no token")
	}
	return token[1]
}

// The server as main builds it mounts every route of the page's API, and
// each refuses a request without an administrator or without the token
// the page hands out. The control is the same route with both.
func TestServedPanelRoutesNeedTheAdministratorAndTheToken(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")
	token := r.pageToken(t)
	for _, route := range panel.Routes() {
		for name, c := range map[string]struct {
			user, groups, token string
			want                int
		}{
			"nobody":                       {"", "", "", http.StatusForbidden},
			"administrator, no token":      {"admin-user-id", "system-admin", "", http.StatusForbidden},
			"administrator, wrong token":   {"admin-user-id", "system-admin", token + "x", http.StatusForbidden},
			"user with the token":          {"some-user", "system-users", token, http.StatusForbidden},
			"administrator with the token": {"admin-user-id", "system-admin", token, http.StatusOK},
		} {
			if got := r.apiRequest(t, route.Method, route.Path, c.user, c.groups, c.token); got.status != c.want {
				t.Errorf("%s %s, %s: status %d, want %d: %s", route.Method, route.Path, name, got.status, c.want, got.body)
			}
		}
	}
}

// The status the API reports is the running server's.
func TestServedPanelStatusIsTheServers(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")
	got := r.apiRequest(t, http.MethodGet, "/api/v1/status", "admin-user-id", "system-admin", r.pageToken(t))
	if got.status != http.StatusOK || !strings.Contains(got.body, `"halted":false`) || !strings.Contains(got.body, `"rules_hash":"`) {
		t.Fatalf("status %d: %s", got.status, got.body)
	}
}
