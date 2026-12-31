// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// lastToolRecord is the last audit entry of a call of the tool.
func (r *running) lastToolRecord(t *testing.T, tool string) map[string]json.RawMessage {
	t.Helper()
	var last map[string]json.RawMessage
	for _, e := range r.auditEvents(t, "tool_call") {
		var name string
		_ = json.Unmarshal(e["tool"], &name)
		if name == tool {
			last = e
		}
	}
	if last == nil {
		t.Fatalf("no record of %s", tool)
	}
	return last
}

// ADR 0036: the audit record counts the items a list left out by why
// each was, the owner's rules or a floor no rule opens, and names none of
// them. A states read under a rule that hides the lights leaves out the
// lamp for the rules and the text in password mode for its secret state;
// a remote logbook leaves out its entries about the text, and the record
// holds the count, never the entity.
func TestServedAFilteredItemsCauseIsCountedNeverNamed(t *testing.T) {
	t.Parallel()
	noLights := `{"id":"no-lights","name":"No lights","enabled":true,"clients":{},` +
		`"subject":{"domains":["light"]},"except":{},"classes":["read"],"effect":"deny"}`
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	secretHome(t, r)
	r.setRules(t, readEverything, readEverythingRemote, noLights)

	local := r.authorize(t, rules.ProfileLocal)
	if text, isError := r.callToolWith(t, local, "states_get", map[string]any{"entity_ids": []string{"text.vault", "text.name", "light.desk"}}); isError {
		t.Fatalf("states_get: %s", text)
	}
	// The control: a read that leaves nothing out records no count.
	if text, isError := r.callToolWith(t, local, "states_get", map[string]any{"entity_ids": []string{"text.name"}}); isError {
		t.Fatalf("states_get: %s", text)
	}
	if rec := r.lastToolRecord(t, "states_get"); rec["omitted"] != nil || rec["omitted_by"] != nil {
		t.Errorf("nothing left out, recorded omitted %s by %s", rec["omitted"], rec["omitted_by"])
	}
	if text, isError := r.callToolWith(t, local, "states_get", map[string]any{"entity_ids": []string{"text.vault", "text.name", "light.desk"}}); isError {
		t.Fatalf("states_get: %s", text)
	}
	rec := r.lastToolRecord(t, "states_get")
	if string(rec["omitted"]) != "2" || string(rec["omitted_by"]) != `{"rules":1,"secret_state":1}` {
		t.Errorf("states_get recorded omitted %s by %s", rec["omitted"], rec["omitted_by"])
	}

	// A whole list is decided before it runs: under a rule that leaves
	// something out it is not read at all, so the logbook is read on a
	// server without one.
	r = startServer(t, `{"public_url":"`+publicURL+`"}`)
	secretHome(t, r)
	r.setRules(t, readEverything, readEverythingRemote)
	remote := r.authorize(t, rules.ProfileRemote)
	if text, isError := r.callToolWith(t, remote, "logbook_events", map[string]any{"start_time": "2026-12-01T00:00:00Z", "end_time": "2026-12-02T00:00:00Z"}); isError {
		t.Fatalf("logbook_events: %s", text)
	}
	rec = r.lastToolRecord(t, "logbook_events")
	var by map[string]int
	if err := json.Unmarshal(rec["omitted_by"], &by); err != nil || by["secret_state"] == 0 {
		t.Fatalf("logbook_events recorded omitted by %s", rec["omitted_by"])
	}
	total := 0
	for cause, n := range by {
		if !slices.Contains([]string{"rules", "removed", "secret_state", "presence", "unregistered", "no_entity", "own_app"}, cause) {
			t.Errorf("omitted_by holds %q, which is no cause", cause)
		}
		total += n
	}
	if string(rec["omitted"]) != strconv.Itoa(total) {
		t.Errorf("omitted %s, the causes count %d", rec["omitted"], total)
	}
	whole, _ := json.Marshal(rec)
	if strings.Contains(string(whole), "text.vault") {
		t.Errorf("the record names the entity left out: %s", whole)
	}
}
