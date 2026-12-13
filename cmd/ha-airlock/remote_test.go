// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
)

// presetText is the named preset's rules as the page adds them to a draft.
func presetText(t *testing.T, id string) []string {
	t.Helper()
	for _, p := range rulestore.Presets() {
		if p.ID != id {
			continue
		}
		var out []string
		for i := range p.Rules {
			text, err := json.Marshal(&p.Rules[i])
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, string(text))
		}
		return out
	}
	t.Fatalf("no preset %q", id)
	return nil
}

// G1 of ADR 0023, D1: a client of the remote profile is decided only by a
// rule that names it or its profile. On the server as main builds it,
// under the rule set the first start creates, a remote client is refused
// a named read, a list and a diagnosis by no rule, each recorded as a
// denial; under the presets that read everything and control lights, a
// light's control as well. The control is a local client, served every
// call under the same sets.
func TestThePresetOpensNothingToARemoteClient(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	presenceHome(t, r)
	r.put(map[string]string{
		"config_entries/get":         `[]`,
		"config/entity_registry/get": presenceEntry("light.desk", "demo"),
	})
	remote, local := r.authorize(t, rules.ProfileRemote), r.authorize(t, rules.ProfileLocal)
	calls := []struct {
		tool string
		args map[string]any
	}{
		{"states_get", map[string]any{"entity_ids": []string{"light.desk"}}},
		{"entities_list", map[string]any{}},
		{"config_entries_list", map[string]any{}},
	}
	check := func(t *testing.T, tool string, args map[string]any) {
		t.Helper()
		text, isError := r.callToolWith(t, remote, tool, args)
		if decision, ruleIDs, result := r.lastRecord(t, tool); !isError || decision != "deny" || len(ruleIDs) != 0 ||
			result != "refused: no rule allows it" {
			t.Errorf("%s for a remote client: isError %t, recorded %q by %v, %q: %s", tool, isError, decision, ruleIDs, result, text)
		}
		text, isError = r.callToolWith(t, local, tool, args)
		if decision, _, _ := r.lastRecord(t, tool); isError || decision != "allow" {
			t.Errorf("%s for a local client: isError %t, recorded %q: %s", tool, isError, decision, text)
		}
	}
	for _, c := range calls {
		check(t, c.tool, c.args)
	}

	r.setRules(t, append(presetText(t, "read-everything"), presetText(t, "control-lights-and-switches")...)...)
	for _, c := range calls {
		check(t, c.tool, c.args)
	}
	check(t, "light_turn_on", map[string]any{"entity_id": "light.desk"})
	if sent := len(serviceCalls(r.home, "light.turn_on")); sent != 1 {
		t.Errorf("light.turn_on sent %d times, want once, for the local client", sent)
	}
}

// G2 of ADR 0023, D2: a client of the remote profile is refused a change
// of configuration before the rules, under a rule that names its profile
// and would ask, and nothing waits for the owner and Home Assistant is not
// asked. The control is the same creation of a local client, which waits.
func TestARemoteClientIsRefusedR2WhateverTheRules(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.home.Mu.Lock()
	r.home.Helpers = map[string]map[string]string{"input_boolean": {}}
	r.home.CoreResults["config/entity_registry/list"] = "[]"
	r.home.Mu.Unlock()
	r.setRules(t, readEverything, readEverythingRemote, opens("helper", everything),
		rule("open-helper-remote", `{"profile":"remote"}`, everything, "configure:helper", "ask"))
	remote, local := r.authorize(t, rules.ProfileRemote), r.authorize(t, rules.ProfileLocal)
	args := map[string]any{"name": "Guests"}

	sent := commandsSent(r)
	text, isError := r.callToolWith(t, remote, "input_boolean_create", args)
	if !isError || len(r.approvals(t)) != 0 || commandsSent(r) != sent {
		t.Fatalf("remote: isError %t, waiting %d, Home Assistant asked %t: %s", isError, len(r.approvals(t)), commandsSent(r) != sent, text)
	}
	if decision, _, result := r.lastRecord(t, "input_boolean_create"); decision != "remote_profile" || result != "refused: a change of configuration" {
		t.Fatalf("remote recorded %q, %q", decision, result)
	}

	if text, _ := r.callToolWith(t, local, "input_boolean_create", args); !strings.HasPrefix(text, "NOT RUN YET") || len(r.approvals(t)) != 1 {
		t.Fatalf("control: the local creation does not wait (waiting %d): %s", len(r.approvals(t)), text)
	}
}

// G3 of ADR 0023, D8: what waits for an approval whatever the rules say
// when a local client controls it is not controlled by a remote client at
// all. On the server as main builds it, under a rule that allows a remote
// client to control covers, a garage cover is refused to it after the
// rules, nothing waits and nothing is sent; a blind runs for it. The
// control is the local client under the same kind of rule, whose garage
// waits for the owner.
func TestRemoteControlOfAGarageIsRefused(t *testing.T) {
	t.Parallel()
	covers := `{"domains":["cover"]}`
	entry := func(class string) string {
		return `{"labels":[],"platform":"demo","name":null,"original_name":"Test","device_id":null,"area_id":null,` +
			`"device_class":null,"original_device_class":"` + class + `","entity_category":null}`
	}
	for name, c := range map[string]struct {
		class, entity string
		guarded       bool
	}{
		"garage": {class: "garage", entity: "cover.garage_door", guarded: true},
		"blind":  {class: "blind", entity: "cover.office"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.put(map[string]string{"config/entity_registry/get": entry(c.class)})
			r.setRules(t, readEverything, readEverythingRemote,
				rule("covers-local", `{"profile":"local"}`, covers, "control", "allow"),
				rule("covers-remote", `{"profile":"remote"}`, covers, "control", "allow"))
			remote, local := r.authorize(t, rules.ProfileRemote), r.authorize(t, rules.ProfileLocal)
			args := map[string]any{"entity_id": c.entity}

			text, isError := r.callToolWith(t, remote, "cover_open_cover", args)
			ran := len(serviceCalls(r.home, "cover.open_cover")) == 1
			decision, _, _ := r.lastRecord(t, "cover_open_cover")
			switch {
			case c.guarded && (!isError || ran || len(r.approvals(t)) != 0 || decision != "remote_profile"):
				t.Fatalf("remote %s: isError %t, ran %t, waiting %d, recorded %q: %s", name, isError, ran, len(r.approvals(t)), decision, text)
			case !c.guarded && (isError || !ran || decision != "allow"):
				t.Fatalf("remote %s: isError %t, ran %t, recorded %q: %s", name, isError, ran, decision, text)
			}
			if !c.guarded {
				return
			}
			if text, _ := r.callToolWith(t, local, "cover_open_cover", args); !strings.HasPrefix(text, "NOT RUN YET") || len(r.approvals(t)) != 1 {
				t.Fatalf("control: the local garage does not wait (waiting %d): %s", len(r.approvals(t)), text)
			}
		})
	}
}

// The page marks a remote grant that no rule in force opens anything to,
// read from the rule store the server runs on: under rules written for
// every client it is refused every call, and the mark goes when a rule
// names its profile. A local grant is never marked (ADR 0023, decision 7).
func TestThePageMarksARemoteGrantNoRuleOpensTo(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.setRules(t, readEverything)
	r.authorize(t, rules.ProfileRemote)
	r.authorize(t, rules.ProfileLocal)
	marked := func() map[string]bool {
		t.Helper()
		got := r.apiRequest(t, http.MethodGet, "/api/v1/clients", "admin-user-id", "system-admin", r.pageToken(t))
		var out struct {
			Clients []struct {
				Profile  string
				Unopened bool
			}
		}
		if err := json.Unmarshal([]byte(got.body), &out); err != nil || got.status != http.StatusOK || len(out.Clients) != 2 {
			t.Fatalf("clients: %d %v: %s", got.status, err, got.body)
		}
		m := map[string]bool{}
		for _, c := range out.Clients {
			m[c.Profile] = c.Unopened
		}
		return m
	}
	if m := marked(); !m[rules.ProfileRemote] || m[rules.ProfileLocal] {
		t.Fatalf("under rules for every client: %v, want the remote grant marked only", m)
	}
	r.setRules(t, readEverything, readEverythingRemote)
	if m := marked(); m[rules.ProfileRemote] || m[rules.ProfileLocal] {
		t.Fatalf("under a rule naming the remote profile: %v, want no grant marked", m)
	}
}
