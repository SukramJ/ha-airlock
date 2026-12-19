// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// readFor is a rule that allows reads to the clients the JSON value of
// clients names.
func readFor(id, clients string) string {
	return `{"id":"` + id + `","name":"Read","enabled":true,"clients":` + clients + `,` +
		`"subject":{"all":true},"except":{},"classes":["read"],"effect":"allow"}`
}

// listServer is a running server with one light to read, on which the
// remote profile can be given.
func listServer(t *testing.T) *running {
	t.Helper()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	presenceHome(t, r)
	r.put(map[string]string{
		"config_entries/get":         `[]`,
		"config/entity_registry/get": presenceEntry("light.desk", "demo"),
	})
	return r
}

// readsLight calls states_get for the light with the token and says
// whether it was served; a refusal must be recorded as a denial by no
// rule.
func readsLight(t *testing.T, r *running, token string) bool {
	t.Helper()
	text, isError := r.callToolWith(t, token, "states_get", map[string]any{"entity_ids": []string{"light.desk"}})
	decision, ruleIDs, result := r.lastRecord(t, "states_get")
	switch {
	case !isError && decision == "allow":
		return true
	case isError && decision == "deny" && len(ruleIDs) == 0 && result == "refused: no rule allows it":
		return false
	}
	t.Fatalf("states_get: isError %t, recorded %q by %v, %q: %s", isError, decision, ruleIDs, result, text)
	return false
}

// unopened is the page's mark of each grant, by client id and profile.
func unopened(t *testing.T, r *running) map[string]bool {
	t.Helper()
	got := r.apiRequest(t, http.MethodGet, "/api/v1/clients", "admin-user-id", "system-admin", r.pageToken(t))
	var out struct {
		Clients []struct {
			ID, Profile string
			Unopened    bool
		}
	}
	if err := json.Unmarshal([]byte(got.body), &out); err != nil || got.status != http.StatusOK {
		t.Fatalf("clients: %d %v: %s", got.status, err, got.body)
	}
	m := map[string]bool{}
	for _, c := range out.Clients {
		m[c.ID+" "+c.Profile] = c.Unopened
	}
	return m
}

// A rule naming a list of clients opens to each remote client it names
// and to no other: a third remote client is refused by no rule (ADR 0040,
// ADR 0023 decision 7).
func TestServedRuleForAListOfClientsOpensToEachNamedRemoteClientAndToNoOther(t *testing.T) {
	t.Parallel()
	r := listServer(t)
	a, b, c := otherClientID("a"), otherClientID("b"), otherClientID("c")
	tokens := map[string]string{
		a: r.authorizeAs(t, a, rules.ProfileRemote),
		b: r.authorizeAs(t, b, rules.ProfileRemote),
		c: r.authorizeAs(t, c, rules.ProfileRemote),
	}
	r.setRules(t, readFor("ab", `{"client":["`+a+`","`+b+`"]}`))
	for id, want := range map[string]bool{a: true, b: true, c: false} {
		if got := readsLight(t, r, tokens[id]); got != want {
			t.Errorf("%s: served %t, want %t", id, got, want)
		}
	}
}

// A list naming only a local client opens nothing to a remote client of
// another id: it is refused, and the page marks its grant until a list
// names it.
func TestServedListNamingOnlyALocalClientOpensNothingToARemoteClientOfAnotherId(t *testing.T) {
	t.Parallel()
	r := listServer(t)
	l, o, far := otherClientID("local"), otherClientID("other"), otherClientID("far")
	local := r.authorizeAs(t, l, rules.ProfileLocal)
	r.authorizeAs(t, o, rules.ProfileLocal)
	remote := r.authorizeAs(t, far, rules.ProfileRemote)
	r.setRules(t, readFor("local-two", `{"client":["`+l+`","`+o+`"]}`))
	if !readsLight(t, r, local) || readsLight(t, r, remote) {
		t.Fatal("want the named local client served, the remote one refused")
	}
	if m := unopened(t, r); !m[far+" remote"] || m[l+" local"] {
		t.Fatalf("marks %v: want the remote grant marked, the local one not", m)
	}
	r.setRules(t, readFor("three", `{"client":["`+l+`","`+o+`","`+far+`"]}`))
	if !readsLight(t, r, remote) {
		t.Fatal("the remote client, named in the list now, is refused")
	}
	if m := unopened(t, r); m[far+" remote"] {
		t.Fatalf("marks %v: the remote grant a list names is still marked", m)
	}
}

// A rule names a client by its id, so it counts for each profile the
// client holds a grant in (the owner's choice of 2026-12-19, ADR 0040);
// the page labels a remote grant for that reason.
func TestServedRuleNamingAClientCountsForEachProfileItHoldsAGrantIn(t *testing.T) {
	t.Parallel()
	r := listServer(t)
	local, remote := r.authorize(t, rules.ProfileLocal), r.authorize(t, rules.ProfileRemote)
	other := r.authorizeAs(t, otherClientID("x"), rules.ProfileRemote)
	r.setRules(t, readFor("one", `{"client":["`+testClientID+`","`+otherClientID("y")+`"]}`))
	if !readsLight(t, r, local) || !readsLight(t, r, remote) || readsLight(t, r, other) {
		t.Fatal("want the named client served in both profiles, the other client refused")
	}
}

// A list the page checks is applied under the hash the check answered,
// stored as a list and read back as written; a single name stays a
// string.
func TestServedListRuleCheckedByThePageIsAppliedUnderTheSameHashAndReadBackAsWritten(t *testing.T) {
	t.Parallel()
	r := listServer(t)
	a, b := otherClientID("a"), otherClientID("b")
	text := ruleText(readFor("ab", `{"client":["`+a+`","`+b+`"]}`), readFor("remote", `{"profile":["remote"]}`))
	base := r.ruleSet(t).Hash
	checked := r.checkRules(t, base, text)
	if !checked.Valid {
		t.Fatalf("the draft is not valid: %s", checked.Error)
	}
	if got := r.applyRules(t, base, text, checked.Shown); got.status != http.StatusOK {
		t.Fatalf("apply: %d %s", got.status, got.body)
	}
	shown := r.ruleSet(t)
	if shown.Hash != checked.Hash {
		t.Fatalf("applied hash %s, checked hash %s", shown.Hash, checked.Hash)
	}
	stored := r.storedRules(t)
	list := "\"client\": [\n          \"" + a + "\",\n          \"" + b + "\"\n        ]"
	if !strings.Contains(stored, list) || !strings.Contains(stored, `"profile": "remote"`) || shown.Text != stored {
		t.Fatalf("stored:\n%s\nshown:\n%s", stored, shown.Text)
	}
}
