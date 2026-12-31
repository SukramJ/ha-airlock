// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package resolve_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// guardedHouse is the house with a lock on the hub, a garage cover on the
// child device, settings on devices under them and beside them, and texts
// in password mode with and without a registry entry.
func guardedHouse() *home {
	h := house()
	h.lists["config/device_registry/list"] = strings.Replace(h.lists["config/device_registry/list"], `{"id": "other"`,
		`{"id": "pad", "identifiers": [], "labels": []},
		{"id": "pad-lock", "identifiers": [], "labels": [], "parent_device_id": "pad"},
		{"id": "pad-relay", "identifiers": [], "labels": [], "parent_device_id": "pad"},
		{"id": "elsewhere", "identifiers": [], "labels": []},
		{"id": "other"`, 1)
	h.lists["config/entity_registry/list"] = `[
		{"entity_id": "lock.pad", "device_id": "pad-lock"},
		{"entity_id": "switch.pad_setting", "device_id": "pad"},
		{"entity_id": "switch.pad_relay_setting", "device_id": "pad-relay"},
		{"entity_id": "switch.split_setting", "device_id": "elsewhere"},
		{"entity_id": "lock.door", "device_id": "hub"},
		{"entity_id": "cover.garage", "device_id": "child"},
		{"entity_id": "cover.window", "device_id": "other"},
		{"entity_id": "switch.relock", "device_id": "plug"},
		{"entity_id": "switch.door_setting", "device_id": "child"},
		{"entity_id": "switch.other_setting", "device_id": "other"},
		{"entity_id": "switch.plug", "device_id": "plug"},
		{"entity_id": "button.start_engine", "device_id": "hub"},
		{"entity_id": "button.other_restart", "device_id": "other"},
		{"entity_id": "lock.made", "device_id": null, "platform": "switch_as_x", "options": {"switch_as_x": {"entity_id": "switch.strike"}}},
		{"entity_id": "light.made", "device_id": null, "platform": "switch_as_x", "options": {"switch_as_x": {"entity_id": "switch.lamp"}}},
		{"entity_id": "lock.never_added", "device_id": null, "platform": "switch_as_x", "options": {}},
		{"entity_id": "lock.other", "device_id": null, "platform": "demo", "options": {"switch_as_x": {"entity_id": "switch.lamp"}}},
		{"entity_id": "sensor.loose_lock", "device_id": null}]`
	h.lists["get_states"] = `[{"entity_id": "text.loose_pin", "attributes": {"mode": "password"}},
		{"entity_id": "text.loose_name", "attributes": {"mode": "text"}},
		{"entity_id": "humidifier.odd", "attributes": {"mode": {"not": "a string"}}}]`
	h.entities["cover.garage"] = `{"device_id": "child", "labels": [], "platform": "zha", "device_class": null, "original_device_class": "garage"}`
	h.entities["cover.window"] = `{"device_id": "other", "labels": [], "platform": "zha", "device_class": "window", "original_device_class": "garage"}`
	h.entities["switch.relock"] = `{"device_id": "plug", "labels": [], "platform": "zha", "entity_category": "config"}`
	h.entities["switch.door_setting"] = `{"device_id": "child", "labels": [], "platform": "zha", "entity_category": "config"}`
	h.entities["switch.other_setting"] = `{"device_id": "other", "labels": [], "platform": "zha", "entity_category": "config"}`
	h.entities["switch.pad_setting"] = `{"device_id": "pad", "labels": [], "platform": "zha", "entity_category": "config"}`
	h.entities["switch.pad_relay_setting"] = `{"device_id": "pad-relay", "labels": [], "platform": "zha", "entity_category": "config"}`
	h.entities["switch.split_setting"] = `{"device_id": "elsewhere", "labels": [], "platform": "zha", "entity_category": "config"}`
	h.entities["button.start_engine"] = `{"device_id": "hub", "labels": [], "platform": "zha"}`
	h.entities["button.other_restart"] = `{"device_id": "other", "labels": [], "platform": "zha", "entity_category": "config"}`
	h.entities["switch.strike"] = `{"device_id": null, "labels": [], "platform": "zha"}`
	h.entities["switch.lamp"] = `{"device_id": null, "labels": [], "platform": "zha"}`
	h.entities["text.pin"] = `{"device_id": null, "labels": [], "platform": "demo", "capabilities": {"mode": "password", "max": 255}}`
	h.entities["text.name"] = `{"device_id": null, "labels": [], "platform": "demo", "capabilities": {"mode": "text"}}`
	h.entities["text.odd"] = `{"device_id": null, "labels": [], "platform": "demo", "capabilities": {"mode": 1}}`
	return h
}

// A setting, an entity of the category config, is resolved with whether a
// device in its chain holds an entity under the lock minimum: a lock on
// its parent device, a garage cover by the integration's class on its own;
// a lock on a child device guards its parent's and its sibling's, and one
// split of a composite the other's; not a cover whose owner chose another
// class, and not a device beside. A button is resolved so whatever its
// category (ADR 0034, O1). A text states its password mode from the registry's capabilities, or from
// its state where it has no entry; one that states no mode, or one that is
// no string, is not known to be readable (ADR 0049). Both ways of resolving answer alike
// (ADR 0033).
func TestASettingKnowsItsDeviceHoldsAGuardedEntity(t *testing.T) {
	t.Parallel()
	cases := []struct {
		id                      string
		guardedDevice, password bool
	}{
		{"switch.relock", true, false},
		{"switch.door_setting", true, false},
		{"switch.other_setting", false, false},
		{"switch.plug", false, false},
		{"button.start_engine", true, false},
		{"button.other_restart", false, false},
		{"switch.pad_setting", true, false},
		{"switch.pad_relay_setting", true, false},
		{"switch.split_setting", true, false},
		{"text.pin", false, true},
		{"text.name", false, false},
		{"text.odd", false, true},
		{"text.loose_pin", false, true},
		{"text.loose_name", false, false},
	}
	ids := make([]string, 0, len(cases))
	for _, c := range cases {
		ids = append(ids, c.id)
	}
	snap, err := resolve.ReadSnapshot(context.Background(), guardedHouse(), "", ids)
	if err != nil {
		t.Fatalf("ReadSnapshot: %v", err)
	}
	for _, c := range cases {
		byEntity, err := read(t, guardedHouse(), "").Entity(context.Background(), c.id)
		if err != nil {
			t.Fatalf("%s: %v", c.id, err)
		}
		bySnapshot, err := snap.Entity(c.id)
		if err != nil {
			t.Fatalf("%s from the snapshot: %v", c.id, err)
		}
		for _, got := range []rules.Target{byEntity, bySnapshot} {
			if got.GuardedDevice != c.guardedDevice || got.Password != c.password {
				t.Errorf("%s: guarded device %t, password %t; want %t, %t", c.id, got.GuardedDevice, got.Password, c.guardedDevice, c.password)
			}
		}
	}
}

// The switch an entity under the lock minimum is made of is known by both
// ways of resolving; one behind a light is not guarded, and neither is one
// another integration's options name.
func TestASwitchKnowsTheGuardedEntityMadeOfIt(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{"switch.strike": true, "switch.lamp": false}
	snap, err := resolve.ReadSnapshot(context.Background(), guardedHouse(), "", []string{"switch.strike", "switch.lamp"})
	if err != nil {
		t.Fatalf("ReadSnapshot: %v", err)
	}
	for id, want := range cases {
		byEntity, err := read(t, guardedHouse(), "").Entity(context.Background(), id)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		bySnapshot, err := snap.Entity(id)
		if err != nil {
			t.Fatalf("%s from the snapshot: %v", id, err)
		}
		if byEntity.GuardedWrap != want || bySnapshot.GuardedWrap != want {
			t.Errorf("%s: %t by entity, %t by snapshot, want %t", id, byEntity.GuardedWrap, bySnapshot.GuardedWrap, want)
		}
	}
}

// The devices are read only where a setting is resolved, and a read that
// fails refuses the setting instead of deciding it as unguarded. The
// control: an entity that is no setting resolves without the read.
func TestASettingIsNotResolvedWithoutItsDevices(t *testing.T) {
	t.Parallel()
	h := guardedHouse()
	if _, err := read(t, h, "").Entity(context.Background(), "cover.window"); err != nil || h.calls["config/entity_registry/list"] != 0 {
		t.Fatalf("an entity that is no setting: %v, the registry listed %d times", err, h.calls["config/entity_registry/list"])
	}
	for _, command := range []string{"config/entity_registry/list", "config/entity_registry/get_entries"} {
		h := guardedHouse()
		h.fail = map[string]error{command: errors.New("down")}
		for _, id := range []string{"switch.relock", "button.start_engine"} {
			h := guardedHouse()
			h.fail = map[string]error{command: errors.New("down")}
			if _, err := read(t, h, "").Entity(context.Background(), id); err == nil {
				t.Errorf("%s resolved without %s", id, command)
			}
		}
		h = guardedHouse()
		h.fail = map[string]error{command: errors.New("down")}
		if command == "config/entity_registry/list" {
			if _, err := resolve.ReadSnapshot(context.Background(), h, "", []string{"switch.relock"}); err == nil {
				t.Errorf("a snapshot of a setting read without %s", command)
			}
		}
	}
}

// For a list the guards are not read: they hold control alone. The same
// commands are sent for a setting as for any entity, and a setting counts as
// guarded, never as free.
func TestAListingReadsNoGuards(t *testing.T) {
	t.Parallel()
	h := guardedHouse()
	snap, err := resolve.ReadListing(context.Background(), h, "", []string{"switch.other_setting", "switch.lamp"})
	if err != nil {
		t.Fatal(err)
	}
	if h.calls["config/entity_registry/list"] != 0 || h.calls["config/entity_registry/get_entries"] != 1 {
		t.Errorf("sent %v", h.calls)
	}
	setting, err := snap.Entity("switch.other_setting")
	if err != nil || !setting.GuardedDevice || !setting.GuardedWrap {
		t.Errorf("a setting: %+v, %v", setting, err)
	}
}

// A guarded entity on a device the registry does not hold: every setting
// and switch beside it is refused, because it may be the one that guards
// it, and nothing else is.
func TestAGuardOnAnUnknownDeviceRefusesTheSettingsAlone(t *testing.T) {
	t.Parallel()
	h := guardedHouse()
	h.lists["config/entity_registry/list"] = `[{"entity_id": "lock.lost", "device_id": "gone", "platform": "demo"}]`
	var unplaced *resolve.Unplaced
	if _, err := read(t, h, "").Entity(context.Background(), "switch.relock"); !errors.As(err, &unplaced) {
		t.Errorf("a setting by name: %v", err)
	}
	snap, err := resolve.ReadActing(context.Background(), h, "", []string{"switch.relock", "switch.lamp", "cover.window"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for id, refused := range map[string]bool{"switch.relock": true, "switch.lamp": true, "cover.window": false} {
		if _, err := snap.Entity(id); errors.As(err, &unplaced) != refused {
			t.Errorf("%s: %v, want refused %t", id, err, refused)
		}
	}
}
