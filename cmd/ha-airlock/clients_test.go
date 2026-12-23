// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/oauth"
)

// shownClient is a grant as api/v1/clients lists it.
type shownClient struct {
	ID      string `json:"id"`
	Profile string `json:"profile"`
	Grant   string `json:"grant"`
}

// waitingClient is a client request as api/v1/clients/waiting lists it.
type waitingClient struct {
	Code         string `json:"code"`
	ClientID     string `json:"client_id"`
	RedirectHost string `json:"redirect_host"`
	Loopback     bool   `json:"loopback"`
}

// decideClient sends the administrator's decision on a waiting client
// through the page's API.
func (r *running) decideClient(t *testing.T, code string, approve bool, profile string) page {
	t.Helper()
	sent := fmt.Sprintf(`{"code":%q,"approve":%t,"profile":%q}`, code, approve, profile)
	return r.apiSend(t, http.MethodPost, "/api/v1/clients/decide", sent, "admin-user-id", "system-admin", r.pageToken(t))
}

// revoke asks the page's API, as the administrator, to end the grant.
func (r *running) revoke(t *testing.T, grant string) page {
	t.Helper()
	return r.apiSend(t, http.MethodPost, "/api/v1/clients/revoke", `{"grant":"`+grant+`"}`, "admin-user-id", "system-admin", r.pageToken(t))
}

// listed reads one of the page's client lists into out.
func (r *running) listed(t *testing.T, path string, out any) { // any: each list has its own shape
	t.Helper()
	got := r.apiRequest(t, http.MethodGet, path, "admin-user-id", "system-admin", r.pageToken(t))
	if got.status != http.StatusOK || json.Unmarshal([]byte(got.body), out) != nil {
		t.Fatalf("%s: status %d: %s", path, got.status, got.body)
	}
}

// mcpStatus is the status the MCP endpoint answers a request with the
// token.
func (r *running) mcpStatus(t *testing.T, accessToken string) int {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, publicURL+oauth.PathMCP,
		strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+accessToken)
	return fetchPage(t, r.browser(), req).status
}

// The server as main builds it lists a waiting client with the code its
// browser shows, and a denial on the page's API reaches that browser as
// access_denied and the audit log as client_denied by the administrator.
// The form that decided before answers 404 and decides nothing.
func TestServedClientRequestIsListedAndDeniedOnThePage(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	browser, waitURL, userCode := r.startAuthorization(t)

	var listed struct {
		Waiting []waitingClient `json:"waiting"`
	}
	r.listed(t, "/api/v1/clients/waiting", &listed)
	wait, err := url.Parse(waitURL)
	if err != nil || wait.Query().Get("request") == "" {
		t.Fatalf("wait address %q names no request", waitURL)
	}
	shown := r.apiRequest(t, http.MethodGet, "/api/v1/clients/waiting", "admin-user-id", "system-admin", r.pageToken(t))
	if strings.Contains(shown.body, wait.Query().Get("request")) {
		t.Fatalf("the waiting list carries the browser's secret request id: %s", shown.body)
	}
	if len(listed.Waiting) != 1 || listed.Waiting[0].Code != userCode || listed.Waiting[0].ClientID != testClientID {
		t.Fatalf("the page does not list the request with the browser's code %s: %+v", userCode, listed.Waiting)
	}
	if old := r.asAdmin(t, http.MethodPost, "/decide", url.Values{
		"csrf": {r.pageToken(t)}, "code": {userCode}, "action": {"approve"}, "profile": {"local"},
	}); old.status != http.StatusNotFound {
		t.Fatalf("the form page's decision: status %d, want 404", old.status)
	}

	if got := r.decideClient(t, userCode, false, ""); got.status != http.StatusOK {
		t.Fatalf("deny: status %d: %s", got.status, got.body)
	}
	if again := r.decideClient(t, userCode, true, "local"); again.status != http.StatusNotFound {
		t.Fatalf("a second decision: status %d, want 404", again.status)
	}

	finished := getPage(t, browser, waitURL)
	target, err := url.Parse(finished.location)
	if err != nil || finished.status != http.StatusFound || target.Query().Get("error") != "access_denied" || target.Query().Get("code") != "" {
		t.Fatalf("after the denial: status %d, location %q", finished.status, finished.location)
	}
	if audited := r.auditText(t); !strings.Contains(audited, `"event":"client_denied","client":"`+testClientID+`"`) ||
		!strings.Contains(audited, `"approver":"admin-user-id"`) {
		t.Fatalf("the denial is not recorded with the administrator:\n%s", audited)
	}
}

// A grant revoked on the page's API ends at once: the token that worked
// is refused, the grant is no longer listed, and the audit log says who
// revoked it. The form that revoked before answers 404 and revokes
// nothing.
func TestServedGrantRevokedOnThePageStopsItsToken(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	token := r.authorize(t, "local")
	var listed struct {
		Clients []shownClient `json:"clients"`
	}
	r.listed(t, "/api/v1/clients", &listed)
	if len(listed.Clients) != 1 || listed.Clients[0].ID != testClientID || listed.Clients[0].Profile != "local" || listed.Clients[0].Grant == "" {
		t.Fatalf("the page does not list the grant: %+v", listed.Clients)
	}
	grant := listed.Clients[0].Grant
	if old := r.asAdmin(t, http.MethodPost, "/revoke", url.Values{"csrf": {r.pageToken(t)}, "grant": {grant}}); old.status != http.StatusNotFound {
		t.Fatalf("the form page's revoke: status %d, want 404", old.status)
	}
	if status := r.mcpStatus(t, token); status != http.StatusOK {
		t.Fatalf("the token before the revoke: status %d, want 200", status)
	}

	if got := r.revoke(t, grant); got.status != http.StatusOK {
		t.Fatalf("revoke: status %d: %s", got.status, got.body)
	}

	if status := r.mcpStatus(t, token); status != http.StatusUnauthorized {
		t.Fatalf("the token after the revoke: status %d, want 401", status)
	}
	r.listed(t, "/api/v1/clients", &listed)
	if len(listed.Clients) != 0 {
		t.Fatalf("the revoked grant is still listed: %+v", listed.Clients)
	}
	if again := r.revoke(t, grant); again.status != http.StatusNotFound {
		t.Fatalf("a second revoke: status %d, want 404", again.status)
	}
	if audited := r.auditText(t); !strings.Contains(audited,
		`"event":"grant_revoked","client":"`+testClientID+`","arguments":{"grant":"`+grant+`"},"result":"revoked by user admin-user-id"`) {
		t.Fatalf("the revoke is not recorded with the administrator:\n%s", audited)
	}
}
