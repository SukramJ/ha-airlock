// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

// The server as main builds it answers the page's audit list over the whole
// log: a page of one record still carries the total and the facet counts of
// every record the filter selects, a facet's counts leave out its own
// selection, and the search finds a record by its arguments. The control is
// the page itself, which holds one record only.
func TestServedAuditFacetsCountTheWholeLog(t *testing.T) {
	t.Parallel()
	const hideCellar = `{"id":"hide-cellar","name":"Hide the cellar","enabled":true,"clients":{},"subject":{"areas":["cellar"]},` +
		`"except":{},"classes":["read"],"effect":"deny"}`
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/list"] = `[]`
	r.home.Mu.Unlock()
	r.setRules(t, readEverything)
	accessToken := r.authorize(t, "local")
	for range 2 {
		if text, isError := r.callTool(t, accessToken, "entities_list"); isError {
			t.Fatalf("allowed call refused: %s", text)
		}
	}
	r.setRules(t, hideCellar)
	if text, isError := r.callToolWith(t, accessToken, "entities_list", map[string]any{"domain": "light"}); !isError {
		t.Fatalf("call without a rule allowing read was not refused: %s", text)
	}

	type answer struct {
		Items  []map[string]any `json:"items"` // wire-decoded JSON
		Total  int              `json:"total"`
		Next   string           `json:"next"`
		Facets map[string][]struct {
			Value string `json:"value"`
			Count int    `json:"count"`
		} `json:"facets"`
		Verified uint64 `json:"verified"`
		Broken   string `json:"broken"`
	}
	read := func(query string) answer {
		t.Helper()
		served := r.apiRequest(t, http.MethodGet, "/api/v1/audit?"+query, "admin-user-id", "system-admin", r.pageToken(t))
		if served.status != http.StatusOK {
			t.Fatalf("%s: status %d: %s", query, served.status, served.body)
		}
		var got answer
		if err := json.Unmarshal([]byte(served.body), &got); err != nil {
			t.Fatalf("%s: %v: %s", query, err, served.body)
		}
		return got
	}
	counts := func(a answer, facet string) map[string]int {
		out := map[string]int{}
		for _, v := range a.Facets[facet] {
			out[v.Value] = v.Count
		}
		return out
	}

	calls := read("event=tool_call&tool=entities_list&limit=1")
	if len(calls.Items) != 1 || calls.Total != 3 || calls.Next == "" || calls.Broken != "" {
		t.Fatalf("a page of one: %d items, total %d, next %q, broken %q; want 1, 3, a next page", len(calls.Items), calls.Total, calls.Next, calls.Broken)
	}
	if got := counts(calls, "decision"); got["allow"] != 2 || got["deny"] != 1 {
		t.Errorf("decision counts over the whole log: %v, want allow 2, deny 1", got)
	}

	denied := read("event=tool_call&tool=entities_list&decision=deny&limit=1")
	if denied.Total != 1 || denied.Next != "" {
		t.Errorf("deny: total %d, next %q; want 1 and no next page", denied.Total, denied.Next)
	}
	if got := counts(denied, "decision"); got["allow"] != 2 {
		t.Errorf("the decision facet leaves out its own selection: %v, want allow 2 still offered", got)
	}

	found := read("q=%22domain%22")
	if found.Total != 1 || len(found.Items) != 1 || found.Items[0]["decision"] != "deny" {
		t.Errorf("the search reads the arguments: total %d, %v; want the one call with a domain", found.Total, found.Items)
	}
}
