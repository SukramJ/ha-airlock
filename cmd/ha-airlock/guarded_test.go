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
			refused := isError && decision == "lock_minimum" && strings.Contains(result, "a setting of a device that holds one")
			if refused != c.guarded || len(r.scriptPosts()) != 0 {
				t.Fatalf("script_create: isError %t, recorded %q %q, posted %d: %s", isError, decision, result, len(r.scriptPosts()), text)
			}
			if !c.guarded && !strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("control: the script does not wait: %s", text)
			}
		})
	}
}
