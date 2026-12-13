// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import "testing"

// The integrations whose switch or light acts on entities the owner named
// in YAML are stopped as forwarding: a light of the platform switch
// switches the switch it wraps (components/switch/light.py:73-92), flux
// calls light.turn_on on those of its lights that are on, at once and then
// on a timer (components/flux/switch.py:98-132, :252-259), and a Wake on LAN switch
// runs the owner's turn_off script (components/wake_on_lan/switch.py:135-138
// @7cabde12812).
func TestServedSwitchLightsFluxAndWakeOnLanAreRefusedAsForwarding(t *testing.T) {
	t.Parallel()
	for platform, call := range map[string]struct {
		tool, service string
		args          map[string]any
	}{
		"switch":      {"light_turn_on", "light.turn_on", map[string]any{"entity_id": "light.m29"}},
		"flux":        {"switch_turn_on", "switch.turn_on", map[string]any{"entity_id": "switch.m29_flux"}},
		"wake_on_lan": {"switch_turn_off", "switch.turn_off", map[string]any{"entity_id": "switch.m29_wol"}},
	} {
		t.Run(platform, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.put(map[string]string{
				"config/entity_registry/get": `{"labels":["airlock"],"platform":"` + platform + `","name":null,"original_name":"Test"}`,
			})
			r.setRules(t, readEverything, controlEverything)
			accessToken := r.authorize(t, "local")
			text, isError := r.callToolWith(t, accessToken, call.tool, call.args)
			if decision, _, _ := r.lastRecord(t, call.tool); !isError || decision != "forwards" || len(serviceCalls(r.home, call.service)) != 0 {
				t.Fatalf("isError %t, decision %q: %s", isError, decision, text)
			}
		})
	}
}
