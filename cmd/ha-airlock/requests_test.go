// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/oauth"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

const listTools = `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`

// post sends the MCP endpoint a body as it stands.
func (r *running) post(t *testing.T, token, body string) page {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, publicURL+oauth.PathMCP, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+token)
	return fetchPage(t, r.browser(), req)
}

// One request is one message, and no larger than the largest write needs. A
// batch is refused whatever stands before it and however few it holds. The
// control is one message alone, also a large one.
func TestServedRequestHoldsOneMessageOfABoundedSize(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	token := r.authorize(t, rules.ProfileLocal)
	call := func(text string) string {
		return `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"no_such_tool","arguments":{"text":"` + text + `"}}}`
	}
	for name, c := range map[string]struct {
		body   string
		status int
	}{
		"one list":        {listTools, http.StatusOK},
		"a large call":    {call(strings.Repeat("x", 1000<<10)), http.StatusOK},
		"a batch of one":  {"[" + listTools + "]", http.StatusBadRequest},
		"a batch":         {" \r\n\t[" + listTools + "," + call("x") + "]", http.StatusBadRequest},
		"a call too long": {call(strings.Repeat("x", 1<<20)), http.StatusRequestEntityTooLarge},
		"spaces too long": {strings.Repeat(" ", 1<<20) + listTools, http.StatusRequestEntityTooLarge},
		"nothing":         {"", http.StatusBadRequest},
	} {
		if got := r.post(t, token, c.body); got.status != c.status {
			t.Errorf("%s: status %d, want %d: %.200s", name, got.status, c.status, got.body)
		}
	}
	if n := len(r.auditEvents(t, "tool_call")); n != 1 {
		t.Errorf("%d calls are on record, want the large one", n)
	}
}

// A request for a list counts against the same allowance as a call: the
// client is refused once it is spent and ended when it goes on, on record.
func TestServedListsCountAgainstTheAllowance(t *testing.T) {
	t.Parallel()
	r, _ := startStill(t)
	token := r.authorize(t, rules.ProfileRemote)
	for n := range 61 {
		got := r.post(t, token, listTools)
		if listed := strings.Contains(got.body, `"tools":[`); got.status != http.StatusOK || listed != (n < 30) {
			t.Fatalf("list %d: status %d, listed %t: %.200s", n+1, got.status, listed, got.body)
		}
		if n == 30 && !strings.Contains(got.body, "too many") {
			t.Errorf("the refusal does not say why: %s", got.body)
		}
	}
	if got := r.post(t, token, listTools); got.status != http.StatusUnauthorized {
		t.Errorf("the client was not ended: status %d", got.status)
	}
	if ended := r.auditEvents(t, "grant_revoked"); len(ended) != 1 || !strings.Contains(string(ended[0]["result"]), "kept calling") {
		t.Errorf("the end is recorded as %v", ended)
	}
}
