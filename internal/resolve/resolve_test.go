// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package resolve_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// home answers the commands the resolver sends, from JSON as Core gives it.
type home struct {
	lists    map[string]string
	entities map[string]string
	fail     map[string]error
	// calls counts the commands sent, by command.
	calls map[string]int
	// unanswered are ids that config/entity_registry/get_entries leaves
	// out of its answer.
	unanswered []string
}

func (h *home) Call(_ context.Context, command string, params, out any) error {
	if h.calls == nil {
		h.calls = map[string]int{}
	}
	h.calls[command]++
	if err := h.fail[command]; err != nil {
		return err
	}
	if command == "config/entity_registry/get_entries" {
		answer := map[string]json.RawMessage{}
		for _, id := range params.(map[string][]string)["entity_ids"] {
			if slices.Contains(h.unanswered, id) {
				continue
			}
			answer[id] = json.RawMessage("null")
			if raw, ok := h.entities[id]; ok {
				answer[id] = json.RawMessage(raw)
			}
		}
		raw, err := json.Marshal(answer)
		if err != nil {
			return err
		}
		return json.Unmarshal(raw, out)
	}
	raw, ok := h.lists[command]
	if command == "config/entity_registry/get" {
		id := params.(map[string]string)["entity_id"]
		raw, ok = h.entities[id]
		if !ok {
			return &hacore.CommandError{Code: "not_found", Message: "Entity not found"}
		}
	}
	if !ok {
		return errors.New("unexpected command " + command)
	}
	return json.Unmarshal([]byte(raw), out)
}

func house() *home {
	return &home{
		lists: map[string]string{
			"config/device_registry/list": `[
				{"id": "hub", "area_id": "cellar", "identifiers": [["zha", "x"]], "labels": ["infra"], "parent_device_id": null},
				{"id": "plug", "area_id": "hallway", "identifiers": [["zha", "y"]], "labels": [], "parent_device_id": "hub", "via_device_id": "other"},
				{"id": "other", "area_id": null, "identifiers": [], "labels": []},
				{"id": "child", "area_id": null, "identifiers": [], "labels": [], "parent_device_id": "hub"},
				{"id": "app", "area_id": null, "identifiers": [["hassio", "816cd011_ha_airlock"]], "labels": []},
				{"id": "app-link", "area_id": null, "identifiers": [["mqtt", "z"], ["hassio", "816cd011_ha_airlock"]], "labels": []},
				{"id": "numbered", "area_id": null, "identifiers": [["hassio", 816], ["vendor", 7, "extra"], ["solo"]], "labels": []}
			]`,
			"config/entity_registry/list": "[]",
			"config/area_registry/list": `[
				{"area_id": "hallway", "name": "Hallway", "floor_id": "ground", "labels": ["lit"]},
				{"area_id": "cellar", "name": "Cellar", "floor_id": "basement", "labels": []},
				{"area_id": "attic", "name": "Attic", "floor_id": null, "labels": []}
			]`,
			"config/device_registry/list_composite_splits": `{"combo": {"split_ids": ["hub", "elsewhere"], "primary_id": "hub"}}`,
			"get_states": `[{"entity_id": "sensor.loose", "attributes": {"device_class": "temperature"}},
				{"entity_id": "switch.yaml_group", "attributes": {"entity_id": ["switch.app", "switch.plug"]}},
				{"entity_id": "media_player.grouped", "attributes": {"group_members": ["media_player.alone", "media_player.grouped"]}},
				{"entity_id": "media_player.alone", "attributes": {"group_members": ["media_player.alone"]}},
				{"entity_id": "media_player.odd", "attributes": {"group_members": "media_player.alone"}},
				{"entity_id": "media_player.yaml", "attributes": {"group_members": ["media_player.alone"]}}]`,
		},
		entities: map[string]string{
			"switch.plug": `{"device_id": "plug", "area_id": null, "labels": ["mine"], "device_class": null,
				"original_device_class": "outlet", "platform": "zha", "entity_category": null}`,
			"switch.moved":         `{"device_id": "plug", "area_id": "attic", "labels": [], "platform": "zha"}`,
			"switch.app":           `{"device_id": "app-link", "area_id": null, "labels": [], "platform": "hassio"}`,
			"sensor.child":         `{"device_id": "child", "area_id": null, "labels": [], "platform": "zha"}`,
			"sensor.counted":       `{"device_id": "numbered", "area_id": null, "labels": [], "platform": "vendor"}`,
			"switch.group":         `{"device_id": null, "area_id": null, "labels": [], "platform": "group"}`,
			"notify.family":        `{"device_id": null, "area_id": null, "labels": [], "platform": "group"}`,
			"light.wrapped":        `{"device_id": null, "area_id": null, "labels": [], "platform": "switch_as_x"}`,
			"light.switch_light":   `{"device_id": null, "area_id": null, "labels": [], "platform": "switch"}`,
			"switch.flux":          `{"device_id": null, "area_id": null, "labels": [], "platform": "flux"}`,
			"switch.wol":           `{"device_id": null, "area_id": null, "labels": [], "platform": "wake_on_lan"}`,
			"media_player.grouped": `{"device_id": null, "area_id": null, "labels": [], "platform": "sonos"}`,
			"media_player.alone":   `{"device_id": null, "area_id": null, "labels": [], "platform": "sonos"}`,
			"media_player.odd":     `{"device_id": null, "area_id": null, "labels": [], "platform": "sonos"}`,
		},
	}
}

func read(t *testing.T, h *home, app string) *resolve.Registries {
	t.Helper()
	r, err := resolve.Read(context.Background(), h, app)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	return r
}

func TestAnEntityIsResolvedAsCoreExpandsATarget(t *testing.T) {
	r := read(t, house(), "")
	got, err := r.Entity(context.Background(), "switch.plug")
	if err != nil {
		t.Fatal(err)
	}
	// The device's area, its floor; the labels of entity, device, the
	// devices above it and area; the parent device and the composite the
	// parent was split from, but not the via_device.
	want := rules.Target{
		Kind: rules.TargetEntity, ID: "switch.plug", InRegistry: true,
		Devices: []string{"plug", "hub", "combo"}, Area: "hallway", Floor: "ground",
		Labels: []string{"mine", "infra", "lit"}, DeviceClass: "outlet", Integration: "zha",
	}
	if !equal(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

// A child device without an area of its own lies in its parent's area, as
// Core's target expansion has it (helpers/device_registry.py:5059-5080
// @78677c03648), and a label on the parent reaches it (helpers/target.py:
// 332-335).
func TestAChildDeviceLiesInItsParentsAreaAndCarriesItsLabels(t *testing.T) {
	got, err := read(t, house(), "").Entity(context.Background(), "sensor.child")
	if err != nil {
		t.Fatal(err)
	}
	if got.Area != "cellar" || got.Floor != "basement" || !slices.Contains(got.Labels, "infra") {
		t.Fatalf("area %q floor %q labels %v, want the hub's cellar, basement and infra", got.Area, got.Floor, got.Labels)
	}
}

func TestAnEntitysOwnAreaComesBeforeItsDevicesArea(t *testing.T) {
	got, err := read(t, house(), "").Entity(context.Background(), "switch.moved")
	if err != nil {
		t.Fatal(err)
	}
	if got.Area != "attic" || got.Floor != "" {
		t.Fatalf("area %q floor %q, want attic and none", got.Area, got.Floor)
	}
}

func TestAPlacementResolvesTheEntityWhereTheCallWouldLeaveIt(t *testing.T) {
	r := read(t, house(), "")
	cellar, none := "cellar", ""
	got, err := r.EntityPlaced(context.Background(), "switch.moved", resolve.Placement{Area: &cellar})
	if err != nil || got.Area != "cellar" || got.Floor != "basement" {
		t.Fatalf("moved to the cellar: %+v, %v", got, err)
	}
	// Cleared: the entity follows its device into the hallway.
	got, err = r.EntityPlaced(context.Background(), "switch.moved", resolve.Placement{Area: &none})
	if err != nil || got.Area != "hallway" || !slices.Contains(got.Labels, "lit") {
		t.Fatalf("area cleared: %+v, %v", got, err)
	}
}

func TestAnEntityWithoutARegistryEntryHasItsStatesDeviceClassOnly(t *testing.T) {
	got, err := read(t, house(), "").Entity(context.Background(), "sensor.loose")
	if err != nil {
		t.Fatal(err)
	}
	want := rules.Target{Kind: rules.TargetEntity, ID: "sensor.loose", DeviceClass: "temperature"}
	if !equal(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestAReadThatFailsRefusesInsteadOfResolvingLess(t *testing.T) {
	h := house()
	h.fail = map[string]error{"config/entity_registry/get": &hacore.CommandError{Code: "unknown_error", Message: "boom"}}
	if _, err := read(t, h, "").Entity(context.Background(), "switch.plug"); err == nil {
		t.Fatal("a failed registry read resolved")
	}
	for _, command := range []string{"config/device_registry/list", "config/area_registry/list", "config/device_registry/list_composite_splits"} {
		h := house()
		h.fail = map[string]error{command: errors.New("down")}
		if _, err := resolve.Read(context.Background(), h, ""); err == nil {
			t.Fatalf("Read without %s succeeded", command)
		}
	}
	h = house()
	h.fail = map[string]error{"get_states": errors.New("down")}
	if _, err := read(t, h, "").Entity(context.Background(), "sensor.loose"); err == nil {
		t.Fatal("an entity without a registry entry resolved without its state")
	}
}

func TestAnAreaIsResolvedWithItsFloorAndLabels(t *testing.T) {
	r := read(t, house(), "")
	got, err := r.Area("hallway")
	if err != nil || got.Floor != "ground" || !slices.Equal(got.Labels, []string{"lit"}) {
		t.Fatalf("hallway: %+v, %v", got, err)
	}
	basement := "basement"
	got, err = r.AreaPlaced("", resolve.Placement{Floor: &basement})
	if err != nil || got.ID != "" || got.Floor != "basement" {
		t.Fatalf("a new area on the basement: %+v, %v", got, err)
	}
	if _, err := r.Area("nowhere"); err == nil {
		t.Fatal("an unknown area resolved")
	}
}

// An area id the area registry does not hold, named by a call as the
// subject or as where it moves an entity, resolves to what the rules can
// still decide on — the id alone — together with a NotHeld error. The
// present area of an entry that the registry does not hold is not named
// by the call: it stays a plain error, for a target without that area's
// floor and labels would slip past a rule over them.
func TestAnAreaTheRegistryDoesNotHoldResolvesByItsIdAlone(t *testing.T) {
	h := house()
	h.entities["switch.lost"] = `{"device_id": null, "area_id": "gone", "labels": [], "platform": "zha"}`
	r := read(t, h, "")
	var notHeld *resolve.NotHeld
	ground := "ground"
	got, err := r.AreaPlaced("nowhere", resolve.Placement{Floor: &ground})
	if want := (rules.Target{Kind: rules.TargetArea, ID: "nowhere", Floor: "ground"}); !errors.As(err, &notHeld) || !equal(got, want) {
		t.Fatalf("an absent area placed on the ground floor: %+v, %v; want %+v and NotHeld", got, err, want)
	}
	got, err = r.Area("nowhere")
	if want := (rules.Target{Kind: rules.TargetArea, ID: "nowhere"}); !errors.As(err, &notHeld) || !equal(got, want) {
		t.Fatalf("an absent area: %+v, %v; want %+v and NotHeld", got, err, want)
	}

	nowhere := "nowhere"
	got, err = r.EntityPlaced(context.Background(), "switch.plug", resolve.Placement{Area: &nowhere})
	want := rules.Target{
		Kind: rules.TargetEntity, ID: "switch.plug", InRegistry: true,
		Devices: []string{"plug", "hub", "combo"}, Area: "nowhere",
		Labels: []string{"mine", "infra"}, DeviceClass: "outlet", Integration: "zha",
	}
	if !errors.As(err, &notHeld) || !equal(got, want) {
		t.Fatalf("moved into an absent area: %+v, %v\nwant %+v and NotHeld", got, err, want)
	}
	if _, err := r.EntityPlaced(context.Background(), "sensor.loose", resolve.Placement{Area: &nowhere}); !errors.As(err, &notHeld) {
		t.Fatalf("an entity without a registry entry moved: %v, want NotHeld", err)
	}

	if _, err := r.Entity(context.Background(), "switch.lost"); err == nil || errors.As(err, &notHeld) {
		t.Fatalf("an entry whose own area is not held: %v, want an error that is not NotHeld", err)
	}
}

func TestTheOwnAppIsEveryDeviceThatCarriesItsIdentifier(t *testing.T) {
	r := read(t, house(), "816cd011_ha_airlock")
	app, err := r.Entity(context.Background(), "switch.app")
	if err != nil {
		t.Fatal(err)
	}
	if own, err := r.OwnApp(app); err != nil || !own {
		t.Fatalf("the App's switch on a linked device: own %v, %v", own, err)
	}
	plug, _ := r.Entity(context.Background(), "switch.plug")
	if own, err := r.OwnApp(plug); err != nil || own {
		t.Fatalf("a plug: own %v, %v", own, err)
	}
	if _, err := read(t, house(), "").OwnApp(plug); !errors.Is(err, resolve.ErrAppUnknown) {
		t.Fatalf("an unknown slug: %v, want ErrAppUnknown", err)
	}
}

// Core types an identifier as a pair of strings
// (helpers/device_registry.py:638 @78677c03648) but does not check it, so
// an integration's number reaches the device list as a JSON number; the
// owner's instance has one. Such a device is read, and a number never
// matches the App's slug.
func TestADeviceWhoseIdentifierIsNotAPairOfStringsIsStillRead(t *testing.T) {
	r := read(t, house(), "816")
	got, err := r.Entity(context.Background(), "sensor.counted")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.Devices, []string{"numbered"}) {
		t.Fatalf("devices %v, want [numbered]", got.Devices)
	}
	if own, err := r.OwnApp(got); err != nil || own {
		t.Fatalf("a number that reads like the slug: own %v, %v", own, err)
	}
}

func equal(a, b rules.Target) bool {
	return a.Kind == b.Kind && a.ID == b.ID && a.InRegistry == b.InRegistry &&
		slices.Equal(a.Devices, b.Devices) && a.Area == b.Area && a.Floor == b.Floor &&
		slices.Equal(a.Labels, b.Labels) && a.DeviceClass == b.DeviceClass &&
		a.Integration == b.Integration && a.EntityCategory == b.EntityCategory && a.Creates == b.Creates
}

func TestAnEntityThatActsOnOthersIsToldApart(t *testing.T) {
	r := read(t, house(), "")
	for id, want := range map[string]bool{
		// A group's members are decided with it (Members); a group of
		// recipients stays refused.
		"switch.group": false, "notify.family": true, "light.wrapped": true, "switch.yaml_group": true,
		"light.switch_light": true, "switch.flux": true, "switch.wol": true,
		"switch.plug": false, "sensor.loose": false,
		// A media player grouped with another, or whose members cannot be
		// read, with or without an entry; the one alone in its group not.
		"media_player.grouped": true, "media_player.odd": true, "media_player.yaml": true, "media_player.alone": false,
	} {
		target, err := r.Entity(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		if got := r.Forwards(target); got != want {
			t.Errorf("%s forwards %t, want %t", id, got, want)
		}
	}
}

// The id of an external statistic has Core's shape (VALID_STATISTIC_ID,
// components/recorder/statistics.py:481 @357c709e39a), and its source is
// the part before the colon.
func TestStatisticTakesCoresShapeOfAnExternalID(t *testing.T) {
	t.Parallel()
	for id, want := range map[string]bool{
		"tibber:energy_home": true, "opower:pge_elec_123": true, "a1:b2": true,
		"sensor.energy": false, "tibber:": false, ":home": false, "_tibber:home": false, "tibber_:home": false,
		"tibber:_home": false, "tibber:home_": false, "tib__ber:home": false, "tibber:ho__me": false,
		"tibber:a:b": false, "Tibber:home": false, "tibber:hö": false,
		strings.Repeat("a", 32) + ":x": true, strings.Repeat("a", 33) + ":x": false,
		"a:" + strings.Repeat("b", 253): true, "a:" + strings.Repeat("b", 254): false,
	} {
		target, err := resolve.Statistic(id)
		if (err == nil) != want || rules.ValidStatisticID(id) != want {
			t.Errorf("%q: valid %t (%v), want %t", id, err == nil, err, want)
			continue
		}
		if want && (target.Kind != rules.TargetStatistic || target.ID != id || target.Integration != strings.Split(id, ":")[0]) {
			t.Errorf("%q resolves to %+v", id, target)
		}
	}
}
