// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// The devices of the lock-minimum tests: the lock's, and one beside it.
const guardedDevices = `[{"id":"app","area_id":null,"labels":[],"parent_device_id":null,` +
	`"identifiers":[["hassio","` + provisiontest.AppSlug + `"]]},` +
	`{"id":"door","area_id":null,"labels":[],"parent_device_id":null,"identifiers":[]},` +
	`{"id":"elsewhere","area_id":null,"labels":[],"parent_device_id":null,"identifiers":[]}]`

// relockEntry is the registry entry of a lock's auto-relock switch: a
// setting, of the category config, on the device "door".
const relockEntry = `{"entity_id":"switch.relock","labels":["airlock"],"device_id":"door","area_id":null,"platform":"demo",` +
	`"name":null,"original_name":"Auto-relock","icon":null,"device_class":null,"original_device_class":null,"entity_category":"config"}`

// lockOn lists the entity registry with the lock on the device given and
// the switch on the device "door".
func lockOn(device string) string {
	return `[{"entity_id":"lock.door","device_id":"` + device + `"},{"entity_id":"switch.relock","device_id":"door"}]`
}

// A setting of a lock's device, its auto-relock switch, is under the lock
// minimum (ADR 0033): on the server as main builds it, a rule that allows
// control makes the local call wait and nothing is sent, and a client of
// the remote profile is refused under a rule that names its profile. The
// control: with the lock on another device, the same switch runs at once
// for both.
func TestServedSwitchOnALocksDeviceWaitsAndIsRefusedRemotely(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		lockDevice string
		guarded    bool
	}{{"door", true}, {"elsewhere", false}} {
		t.Run(c.lockDevice, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.put(map[string]string{
				"config/device_registry/list": guardedDevices,
				"config/entity_registry/get":  relockEntry,
				"config/entity_registry/list": lockOn(c.lockDevice),
			})
			relock := `{"entities":["switch.relock"]}`
			r.setRules(t, readEverything, readEverythingRemote,
				rule("relock-local", `{"profile":"local"}`, relock, "control", "allow"),
				rule("relock-remote", `{"profile":"remote"}`, relock, "control", "allow"))
			remote, local := r.authorize(t, rules.ProfileRemote), r.authorize(t, rules.ProfileLocal)
			args := map[string]any{"entity_id": "switch.relock"}

			text, isError := r.callToolWith(t, remote, "switch_turn_on", args)
			decision, _, _ := r.lastRecord(t, "switch_turn_on")
			if refused := isError && decision == "remote_profile"; refused != c.guarded {
				t.Fatalf("remote: isError %t, recorded %q: %s", isError, decision, text)
			}
			sent := len(serviceCalls(r.home, "switch.turn_on"))
			text, isError = r.callToolWith(t, local, "switch_turn_on", args)
			decision, _, _ = r.lastRecord(t, "switch_turn_on")
			waits := !isError && strings.HasPrefix(text, "NOT RUN YET") && decision == "ask"
			if waits != c.guarded || (len(serviceCalls(r.home, "switch.turn_on")) == sent) != c.guarded {
				t.Fatalf("local: isError %t, recorded %q, sent %d after %d: %s", isError, decision, len(serviceCalls(r.home, "switch.turn_on")), sent, text)
			}
		})
	}
}

// A script that switches a lock's auto-relock is never written through
// ha-airlock: the lock minimum refuses a setting of a guarded device in
// configuration that acts, as it refuses the lock (ADR 0008, ADR 0033).
// The control: with the lock on another device, the script waits for the
// owner as any write does.
func TestServedScriptNamingAGuardedSettingIsRefused(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		lockDevice string
		guarded    bool
	}{{"door", true}, {"elsewhere", false}} {
		t.Run(c.lockDevice, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startScriptServer(t, nil, nil)
			r.put(map[string]string{
				"config/device_registry/list":        guardedDevices,
				"config/entity_registry/list":        lockOn(c.lockDevice),
				"config/entity_registry/get_entries": `{"switch.relock":` + relockEntry + `}`,
			})
			text, isError := r.callToolWith(t, accessToken, "script_create", map[string]any{
				"object_id": "night", "name": "Night",
				"sequence": []any{step("switch.turn_on", "switch.relock", nil)},
			})
			decision, _, result := r.lastRecord(t, "script_create")
			refused := isError && decision == "lock_minimum" && strings.Contains(result, "a setting or a button of a device that holds one")
			if refused != c.guarded || len(r.scriptPosts()) != 0 {
				t.Fatalf("script_create: isError %t, recorded %q %q, posted %d: %s", isError, decision, result, len(r.scriptPosts()), text)
			}
			if !c.guarded && !strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("control: the script does not wait: %s", text)
			}
		})
	}
}

// startEngineEntry is the registry entry of a button on the device
// "door", of no category: a car's engine start beside its door lock.
const startEngineEntry = `{"entity_id":"button.start_engine","labels":["airlock"],"device_id":"door","area_id":null,"platform":"demo",` +
	`"name":null,"original_name":"Start engine","icon":null,"device_class":null,"original_device_class":null,"entity_category":null}`

// A button on a lock's device, of no category, is under the lock minimum
// (ADR 0034, O1): what a press does is its integration's. On the server as
// main builds it, a rule that allows control makes the local press wait
// with nothing sent, and a client of the remote profile is refused. The
// control: with the lock on another device, the same button is pressed at
// once for both.
func TestServedButtonOnALocksDeviceWaitsAndIsRefusedRemotely(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		lockDevice string
		guarded    bool
	}{{"door", true}, {"elsewhere", false}} {
		t.Run(c.lockDevice, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.put(map[string]string{
				"config/device_registry/list": guardedDevices,
				"config/entity_registry/get":  startEngineEntry,
				"config/entity_registry/list": `[{"entity_id":"lock.door","device_id":"` + c.lockDevice + `"},{"entity_id":"button.start_engine","device_id":"door"}]`,
			})
			button := `{"entities":["button.start_engine"]}`
			r.setRules(t, readEverything, readEverythingRemote,
				rule("button-local", `{"profile":"local"}`, button, "control", "allow"),
				rule("button-remote", `{"profile":"remote"}`, button, "control", "allow"))
			remote, local := r.authorize(t, rules.ProfileRemote), r.authorize(t, rules.ProfileLocal)
			args := map[string]any{"entity_id": "button.start_engine"}

			text, isError := r.callToolWith(t, remote, "button_press", args)
			decision, _, _ := r.lastRecord(t, "button_press")
			if refused := isError && decision == "remote_profile"; refused != c.guarded {
				t.Fatalf("remote: isError %t, recorded %q: %s", isError, decision, text)
			}
			sent := len(serviceCalls(r.home, "button.press"))
			text, isError = r.callToolWith(t, local, "button_press", args)
			decision, _, _ = r.lastRecord(t, "button_press")
			waits := !isError && strings.HasPrefix(text, "NOT RUN YET") && decision == "ask"
			if waits != c.guarded || (len(serviceCalls(r.home, "button.press")) == sent) != c.guarded {
				t.Fatalf("local: isError %t, recorded %q, sent %d after %d: %s", isError, decision, len(serviceCalls(r.home, "button.press")), sent, text)
			}
		})
	}
}

// A script that presses a button of a lock's device is never written
// through ha-airlock, as one that switches its setting is not (ADR 0034,
// O1). The control: with the lock on another device, it waits for the
// owner as any write does.
func TestServedScriptPressingAGuardedButtonIsRefused(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		lockDevice string
		guarded    bool
	}{{"door", true}, {"elsewhere", false}} {
		t.Run(c.lockDevice, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startScriptServer(t, nil, nil)
			r.put(map[string]string{
				"config/device_registry/list":        guardedDevices,
				"config/entity_registry/list":        `[{"entity_id":"lock.door","device_id":"` + c.lockDevice + `"},{"entity_id":"button.start_engine","device_id":"door"}]`,
				"config/entity_registry/get_entries": `{"button.start_engine":` + startEngineEntry + `}`,
			})
			text, isError := r.callToolWith(t, accessToken, "script_create", map[string]any{
				"object_id": "night", "name": "Night",
				"sequence": []any{step("button.press", "button.start_engine", nil)},
			})
			decision, _, result := r.lastRecord(t, "script_create")
			refused := isError && decision == "lock_minimum" && strings.Contains(result, "a setting or a button of a device that holds one")
			if refused != c.guarded || len(r.scriptPosts()) != 0 {
				t.Fatalf("script_create: isError %t, recorded %q %q, posted %d: %s", isError, decision, result, len(r.scriptPosts()), text)
			}
			if !c.guarded && !strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("control: the script does not wait: %s", text)
			}
		})
	}
}

// A button, a siren and a lawn mower are decided by the owner's rules,
// one end-to-end case per effect and domain on the server as main builds
// it (ADR 0034): no rule denies with nothing sent, an allowing rule sends
// the one service, an asking rule waits with nothing sent.
func TestServedButtonSirenAndMowerAreDecidedByTheRules(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ tool, entity, service string }{
		{"button_press", "button.doorbell", "button.press"},
		{"siren_turn_on", "siren.garden", "siren.turn_on"},
		{"lawn_mower_start_mowing", "lawn_mower.garden", "lawn_mower.start_mowing"},
	} {
		for _, effect := range []string{"", "allow", "ask"} {
			t.Run(c.tool+"/"+effect, func(t *testing.T) {
				t.Parallel()
				r := startServer(t, `{"public_url":"`+publicURL+`"}`)
				r.put(map[string]string{"config/entity_registry/get": lockEntry("demo")})
				rs := []string{readEverything}
				if effect != "" {
					rs = append(rs, rule("it", `{"profile":"local"}`, `{"entities":["`+c.entity+`"]}`, "control", effect))
				}
				r.setRules(t, rs...)
				text, isError := r.callToolWith(t, r.authorize(t, "local"), c.tool, map[string]any{"entity_id": c.entity})
				decision, _, _ := r.lastRecord(t, c.tool)
				sent := len(serviceCalls(r.home, c.service))
				var ok bool
				switch effect {
				case "":
					ok = isError && decision == "deny" && sent == 0
				case "allow":
					ok = !isError && sent == 1
				case "ask":
					ok = strings.HasPrefix(text, "NOT RUN YET") && decision == "ask" && sent == 0
				}
				if !ok {
					t.Fatalf("isError %t, recorded %q, sent %d: %s", isError, decision, sent, text)
				}
			})
		}
	}
}
