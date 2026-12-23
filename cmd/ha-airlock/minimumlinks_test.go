// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// linkEntry is a registry entry as both the list and get answer it.
func linkEntry(id, platform, device, category, class, options string) string {
	return `{"id":"e-` + id + `","entity_id":"` + id + `","labels":[],"platform":"` + platform + `","name":null,"original_name":"Test",` +
		`"device_id":` + device + `,"area_id":null,"device_class":null,"original_device_class":` + class + `,"entity_category":` + category +
		`,"options":` + options + `}`
}

// classState is an entity's state with the class it shows.
func classState(id, class string) string {
	return `{"entity_id":"` + id + `","state":"off","attributes":{"device_class":"` + class + `"}}`
}

// minimumCase is one entity called under rules that allow it to both
// profiles: list and states are what Core holds, entry the called one.
type minimumCase struct {
	tool, entity, service, entry, list, states string
	guarded                                    bool
}

// checkMinimum calls the entity on the server as main builds it: under the
// lock minimum it waits for a local client and is refused to a remote one,
// and nothing is sent; beside it both run.
func checkMinimum(t *testing.T, c minimumCase) {
	t.Helper()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.put(map[string]string{
		"config/entity_registry/get": c.entry, "config/entity_registry/list": "[" + c.list + "]",
		"config/entity_registry/get_entries": `{"cover.gate_made":` + coverOf(c.list) + `}`,
		"config/device_registry/list":        `[{"id":"drive","identifiers":[],"labels":[],"area_id":null}]`,
		"get_states":                         "[" + c.states + "]",
	})
	domains := `{"domains":["switch","cover"]}`
	r.setRules(t, readEverything, readEverythingRemote,
		rule("local", `{"profile":"local"}`, domains, "control", "allow"),
		rule("remote", `{"profile":"remote"}`, domains, "control", "allow"))
	args := map[string]any{"entity_id": c.entity}

	remote, isError := r.callToolWith(t, r.authorize(t, rules.ProfileRemote), c.tool, args)
	decision, _, _ := r.lastRecord(t, c.tool)
	if isError != c.guarded || (decision == "remote_profile") != c.guarded {
		t.Errorf("remote, guarded %t: isError %t, recorded %q: %s", c.guarded, isError, decision, remote)
	}
	local, isError := r.callToolWith(t, r.authorize(t, rules.ProfileLocal), c.tool, args)
	if isError || strings.HasPrefix(local, "NOT RUN YET") != c.guarded {
		t.Errorf("local, guarded %t: isError %t: %s", c.guarded, isError, local)
	}
	want := 2
	if c.guarded {
		want = 0
	}
	if sent := len(serviceCalls(r.home, c.service)); sent != want {
		t.Errorf("guarded %t: %s sent %d times, want %d", c.guarded, c.service, sent, want)
	}
}

// coverOf is the entry of cover.gate_made in a list of one entry, null
// where the list holds another.
func coverOf(list string) string {
	if strings.Contains(list, `"entity_id":"cover.gate_made"`) {
		return list
	}
	return "null"
}

// The switch switch_as_x shows as a lock, or as a cover whose class the
// lock minimum guards by the registry or by the state, is under the
// minimum itself: switching it is what opens the door. The controls: a
// switch shown as a light and one shown as a cover without such a class.
func TestServedSwitchBehindAGuardedEntityIsUnderTheLockMinimum(t *testing.T) {
	t.Parallel()
	of := `{"switch_as_x":{"entity_id":"switch.strike","invert":false}}`
	for name, c := range map[string]struct {
		list, states string
		guarded      bool
	}{
		"lock":                {linkEntry("lock.made", "switch_as_x", "null", "null", "null", of), "", true},
		"garage by registry":  {linkEntry("cover.gate_made", "switch_as_x", "null", "null", `"garage"`, of), "", true},
		"garage by state":     {linkEntry("cover.gate_made", "switch_as_x", "null", "null", "null", of), classState("cover.gate_made", "garage"), true},
		"light":               {linkEntry("light.made", "switch_as_x", "null", "null", "null", of), "", false},
		"cover without class": {linkEntry("cover.gate_made", "switch_as_x", "null", "null", "null", of), "", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkMinimum(t, minimumCase{
				tool: "switch_turn_on", entity: "switch.strike", service: "switch.turn_on",
				entry: linkEntry("switch.strike", "demo", "null", "null", "null", "{}"),
				list:  c.list, states: c.states, guarded: c.guarded,
			})
		})
	}
}

// The owner's customize writes the state over the registry's class: a
// class taken away there does not take the lock minimum away, and one
// given there puts the cover under it. The control: neither says garage.
func TestServedCoverIsGuardedByTheClassOfItsStateOrItsEntry(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		entry, state string
		guarded      bool
	}{
		"taken away": {"garage", "window", true},
		"given":      {"window", "garage", true},
		"neither":    {"window", "shutter", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkMinimum(t, minimumCase{
				tool: "cover_open_cover", entity: "cover.drive", service: "cover.open_cover",
				entry:  linkEntry("cover.drive", "demo", "null", "null", `"`+c.entry+`"`, "{}"),
				states: classState("cover.drive", c.state), guarded: c.guarded,
			})
		})
	}
}

// A setting on the device of a cover customized to a garage door is under
// the lock minimum as one beside a garage door by its entry is. The
// control: the same cover shown as a window.
func TestServedSettingBesideACoverCustomizedToGarageIsUnderTheLockMinimum(t *testing.T) {
	t.Parallel()
	for class, guarded := range map[string]bool{"garage": true, "window": false} {
		t.Run(class, func(t *testing.T) {
			t.Parallel()
			checkMinimum(t, minimumCase{
				tool: "switch_turn_on", entity: "switch.auto_close", service: "switch.turn_on",
				entry: linkEntry("switch.auto_close", "demo", `"drive"`, `"config"`, "null", "{}"),
				list:  linkEntry("cover.gate_made", "demo", `"drive"`, "null", "null", "{}"), states: classState("cover.gate_made", class),
				guarded: guarded,
			})
		})
	}
}

// A rule that selects by device class matches the class Home Assistant
// shows, for each effect: the cover's entry says window, its state blind.
// The control: a rule over the entry's class matches nothing.
func TestServedClassSelectorMatchesTheClassTheStateShows(t *testing.T) {
	t.Parallel()
	for effect, want := range map[string]string{"allow": "allow", "ask": "ask", "deny": "deny"} {
		t.Run(effect, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.put(map[string]string{
				"config/entity_registry/get": linkEntry("cover.drive", "demo", "null", "null", `"window"`, "{}"),
				"get_states":                 "[" + classState("cover.drive", "blind") + "]",
			})
			token := r.authorize(t, rules.ProfileLocal)
			for class, matches := range map[string]bool{"blind": true, "window": false} {
				r.setRules(t, readEverything, rule("by-class", `{"profile":"local"}`, `{"device_classes":["`+class+`"]}`, "control", effect))
				r.callToolWith(t, token, "cover_open_cover", map[string]any{"entity_id": "cover.drive"})
				decision, ids, _ := r.lastRecord(t, "cover_open_cover")
				if matched := len(ids) == 1 && ids[0] == "by-class"; matched != matches || matches && decision != want {
					t.Errorf("%s over %s: recorded %q by %v", effect, class, decision, ids)
				}
			}
		})
	}
}

// Configuration that acts never names the switch behind a lock: a script
// that turns it on is refused before the owner is asked. The control: the
// same script while the lock is a light.
func TestServedScriptNamingTheSwitchBehindALockIsRefused(t *testing.T) {
	t.Parallel()
	for domain, guarded := range map[string]bool{"lock": true, "light": false} {
		t.Run(domain, func(t *testing.T) {
			t.Parallel()
			r, local := startScriptRunServerLocal(t)
			of := `{"switch_as_x":{"entity_id":"switch.strike","invert":false}}`
			r.addEntries(t, map[string]string{"switch.strike": linkEntry("switch.strike", "demo", "null", "null", "null", "{}")})
			r.home.Mu.Lock()
			list := r.home.CoreResults["config/entity_registry/list"]
			r.home.CoreResults["config/entity_registry/list"] = strings.TrimSuffix(list, "]") + "," +
				linkEntry(domain+".made", "switch_as_x", "null", "null", "null", of) + "]"
			r.home.Mu.Unlock()
			r.setRules(t, append([]string{rule("strike", `{"profile":"local"}`, `{"entities":["switch.strike","script.evening"]}`, "control", "allow")}, readEverything)...)
			r.storeRun("script", scriptConfig(t, map[string]any{"action": "switch.turn_on", "target": map[string]any{"entity_id": "switch.strike"}}))
			text, isError := r.callToolWith(t, local, "script_turn_on", map[string]any{"entity_id": "script.evening"})
			if isError || strings.HasPrefix(text, "NOT RUN YET") != guarded {
				t.Fatalf("guarded %t: isError %t: %s", guarded, isError, text)
			}
		})
	}
}
