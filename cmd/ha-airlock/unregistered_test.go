// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"testing"
)

// An entity that Home Assistant's entity registry does not hold is not
// controlled (ADR 0011): a template switch or a generic thermostat written
// in YAML without a unique_id has no entry, and its state lists no
// members, so nothing tells that it acts on further entities. On the
// server as main builds it, under a rule that allows control of
// everything, such an entity is refused with the decision unregistered
// and Home Assistant receives nothing, nor does the owner get an approval
// to give; the same entity with a registry entry runs. A refusal by the
// rules stays a refusal by the rules (TestOnlyEntitiesARuleSelectsAreControlled).
func TestServedEntityWithoutARegistryEntryIsNotControlled(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		tool, entity, service string
		class                 string // the device class the state shows
		registered            bool
	}{
		"template switch":    {tool: "switch_turn_on", entity: "switch.yaml_template", service: "switch.turn_on"},
		"unregistered blind": {tool: "cover_open_cover", entity: "cover.yaml_blind", service: "cover.open_cover", class: "blind"},
		// Under the lock minimum the rules ask; the stop still comes first.
		"unregistered garage": {tool: "cover_open_cover", entity: "cover.yaml_garage", service: "cover.open_cover", class: "garage"},
		"registered switch":   {tool: "switch_turn_on", entity: "switch.yaml_template", service: "switch.turn_on", registered: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.home.Mu.Lock()
			if c.registered {
				r.home.CoreResults["config/entity_registry/get"] = `{"labels":[],"platform":"demo","name":null,"original_name":"Test",` +
					`"device_id":null,"area_id":null,"device_class":null,"original_device_class":null,"entity_category":null}`
			} else {
				r.home.CoreFail = map[string]string{"config/entity_registry/get": "not_found"}
			}
			r.home.CoreResults["get_states"] = `[{"entity_id":"` + c.entity + `","state":"off","attributes":{"device_class":"` + c.class + `"}}]`
			r.home.Mu.Unlock()
			r.setRules(t, readEverything, controlEverything)
			accessToken := r.authorize(t, "local")

			text, isError := r.callToolWith(t, accessToken, c.tool, map[string]any{"entity_id": c.entity})
			sent := len(serviceCalls(r.home, c.service))
			decision, _, _ := r.lastRecord(t, c.tool)
			if c.registered {
				if isError || sent != 1 || decision != "allow" {
					t.Fatalf("the registered entity: isError %t, sent %d, decision %q: %s", isError, sent, decision, text)
				}
				return
			}
			if waiting := r.approvals(t); len(waiting) != 0 {
				t.Errorf("the owner is asked about it: %+v", waiting)
			}
			if !isError || sent != 0 || decision != "unregistered" {
				t.Fatalf("isError %t, sent %d, decision %q, want refused as unregistered with nothing sent: %s", isError, sent, decision, text)
			}
		})
	}
}
