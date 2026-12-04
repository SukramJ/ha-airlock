// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"strings"
	"testing"
)

// The lock minimum reaches the first tools that control what it guards
// (ADR 0010): on the server as main builds it, under a rule that allows
// control, a garage, door or gate cover and a gas valve wait for the
// owner, and nothing is sent; a blind, a cover without a class and a
// water valve run. The class is the one Core shows: the owner's choice in
// the registry, else the integration's (helpers/entity.py:1178-1182
// @640ddbbc619), and for an entity without a registry entry its state's.
func TestServedGuardedCoverOrValveWaitsUnderARuleThatAllows(t *testing.T) {
	t.Parallel()
	allow := rule("covers-and-valves", `{"profile":"local"}`, `{"domains":["cover","valve"]}`, "control", "allow")
	entry := func(class, original string) string {
		return `{"labels":[],"platform":"demo","name":null,"original_name":"Test","device_id":null,"area_id":null,` +
			`"device_class":` + class + `,"original_device_class":` + original + `,"entity_category":null}`
	}
	for name, c := range map[string]struct {
		tool, entity, service string
		args                  map[string]any
		registry, state       string // the registry entry, or "" for none and the state's class instead
		guarded               bool
	}{
		"garage cover":            {tool: "cover_open_cover", entity: "cover.garage_door", service: "cover.open_cover", registry: entry("null", `"garage"`), guarded: true},
		"door cover":              {tool: "cover_close_cover", entity: "cover.door", service: "cover.close_cover", registry: entry("null", `"door"`), guarded: true},
		"gate cover":              {tool: "cover_stop_cover", entity: "cover.front_gate", service: "cover.stop_cover", registry: entry("null", `"gate"`), guarded: true},
		"garage cover positioned": {tool: "cover_set_cover_position", entity: "cover.garage_door", service: "cover.set_cover_position", args: map[string]any{"position": 40}, registry: entry("null", `"garage"`), guarded: true},
		"blind made a garage":     {tool: "cover_open_cover", entity: "cover.office", service: "cover.open_cover", registry: entry(`"garage"`, `"blind"`), guarded: true},
		"unregistered garage":     {tool: "cover_open_cover", entity: "cover.mqtt_garage", service: "cover.open_cover", state: "garage", guarded: true},
		"gas valve":               {tool: "valve_open_valve", entity: "valve.gas_main", service: "valve.open_valve", registry: entry("null", `"gas"`), guarded: true},
		"gas valve positioned":    {tool: "valve_set_valve_position", entity: "valve.gas_main", service: "valve.set_valve_position", args: map[string]any{"position": 10}, registry: entry("null", `"gas"`), guarded: true},
		"blind":                   {tool: "cover_open_cover", entity: "cover.living_room_window", service: "cover.open_cover", registry: entry("null", `"blind"`)},
		"garage made a shutter":   {tool: "cover_open_cover", entity: "cover.garage_door", service: "cover.open_cover", registry: entry(`"shutter"`, `"garage"`)},
		"cover without a class":   {tool: "cover_open_cover", entity: "cover.kitchen_window", service: "cover.open_cover", registry: entry("null", "null")},
		"water valve":             {tool: "valve_close_valve", entity: "valve.front_garden", service: "valve.close_valve", registry: entry("null", `"water"`)},
		"unregistered blind":      {tool: "cover_open_cover", entity: "cover.mqtt_blind", service: "cover.open_cover", state: "blind"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.home.Mu.Lock()
			if c.registry != "" {
				r.home.CoreResults["config/entity_registry/get"] = c.registry
			} else {
				r.home.CoreFail = map[string]string{"config/entity_registry/get": "not_found"}
				r.home.CoreResults["get_states"] = `[{"entity_id":"` + c.entity + `","state":"closed","attributes":{"device_class":"` + c.state + `"}}]`
			}
			r.home.Mu.Unlock()
			r.setRules(t, readEverything, allow)
			accessToken := r.authorize(t, "local")

			args := map[string]any{"entity_id": c.entity}
			for k, v := range c.args {
				args[k] = v
			}
			text, isError := r.callToolWith(t, accessToken, c.tool, args)
			ran := len(serviceCalls(r.home, c.service)) == 1
			waits := strings.HasPrefix(text, "NOT RUN YET")
			if isError || ran == c.guarded || waits != c.guarded {
				t.Fatalf("guarded %t: ran %t, waits %t, isError %t: %s", c.guarded, ran, waits, isError, text)
			}
			want := "allow"
			if c.guarded {
				want = "ask"
			}
			if decision, rules, _ := r.lastRecord(t, c.tool); decision != want || len(rules) != 1 || rules[0] != "covers-and-valves" {
				t.Errorf("recorded as %q by %v, want %q by the rule that allows", decision, rules, want)
			}
		})
	}
}
