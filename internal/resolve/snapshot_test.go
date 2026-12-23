// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package resolve_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/resolve"
)

// every is each entity of house(): registered ones on devices, areas and
// composites, one without a device, ones without a registry entry with
// and without members, a media player without one, and one without even
// a state.
func every() []string {
	ids := slices.Collect(maps.Keys(house().entities))
	return append(ids, "sensor.loose", "switch.yaml_group", "sensor.ghost", "media_player.yaml")
}

func snapshot(t *testing.T, h *home, app string, ids []string) *resolve.Snapshot {
	t.Helper()
	s, err := resolve.ReadSnapshot(context.Background(), h, app, ids)
	if err != nil {
		t.Fatalf("ReadSnapshot: %v", err)
	}
	return s
}

// A filtered read decides each item by the target the snapshot gives it;
// that target must be the one a named call is decided by, or a rule would
// deny an entity in one tool and let it through in another. The same holds
// for whether it is the App's own and whether it acts on others: the page
// that shows the rules in force decides from a snapshot what the gate
// decides from the registries.
func TestSnapshotResolvesLikeEntity(t *testing.T) {
	const app = "816cd011_ha_airlock"
	r := read(t, house(), app)
	s := snapshot(t, house(), app, every())
	for _, id := range every() {
		want, err := r.Entity(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		got, err := s.Entity(id)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if !equal(got, want) {
			t.Errorf("%s:\n got %+v\nwant %+v", id, got, want)
		}
		ownWant, _ := r.OwnApp(want)
		if own, err := s.OwnApp(got); err != nil || own != ownWant {
			t.Errorf("%s: own %t, %v; want %t", id, own, err, ownWant)
		}
		if got, want := s.Forwards(got), r.Forwards(want); got != want {
			t.Errorf("%s: forwards %t, want %t", id, got, want)
		}
	}
	for _, id := range []string{"hallway", "cellar", "attic"} {
		want, _ := r.Area(id)
		if got, err := s.Area(id); err != nil || !equal(got, want) {
			t.Errorf("area %s: got %+v, %v; want %+v", id, got, err, want)
		}
	}
}

// One command reads every entry, and one the states: the class an entity
// shows is its state's, whether it has an entry or not.
func TestSnapshotReadsTheEntriesInOneCommand(t *testing.T) {
	h := house()
	snapshot(t, h, "", every())
	if h.calls["config/entity_registry/get_entries"] != 1 || h.calls["config/entity_registry/get"] != 0 || h.calls["get_states"] != 1 {
		t.Fatalf("commands %v, want one get_entries, one get_states and no get", h.calls)
	}
	h = house()
	snapshot(t, h, "", []string{"switch.plug", "switch.app", "switch.plug"})
	if h.calls["get_states"] != 1 {
		t.Fatalf("the states of registered entities were not read once: %v", h.calls)
	}
	h = house()
	snapshot(t, h, "", nil)
	if h.calls["config/entity_registry/get_entries"] != 0 {
		t.Fatalf("entries read for an empty result: %v", h.calls)
	}
}

func TestSnapshotThatCannotBeReadRefuses(t *testing.T) {
	for _, command := range []string{
		"config/device_registry/list", "config/area_registry/list",
		"config/device_registry/list_composite_splits", "config/entity_registry/get_entries", "get_states",
	} {
		h := house()
		h.fail = map[string]error{command: errors.New("down")}
		if _, err := resolve.ReadSnapshot(context.Background(), h, "", every()); err == nil {
			t.Errorf("a snapshot without %s was read", command)
		}
	}
	// An id Core leaves out of its answer is not taken as an entity
	// without an entry.
	h := house()
	h.unanswered = []string{"switch.plug"}
	if _, err := resolve.ReadSnapshot(context.Background(), h, "", every()); err == nil {
		t.Error("a snapshot missing the entry of switch.plug was read")
	}
}

func TestSnapshotDoesNotResolveAnEntityItWasNotReadFor(t *testing.T) {
	s := snapshot(t, house(), "", []string{"switch.plug"})
	if _, err := s.Entity("switch.moved"); err == nil {
		t.Fatal("an entity outside the snapshot resolved")
	}
	if _, err := s.Area("nowhere"); err == nil {
		t.Fatal("an unknown area resolved")
	}
}

// An entity stands for an editor's key only by its registry entry's unique
// id. One entry whose unique id is not a string stands for no key and does
// not fail the read of the others.
func TestSnapshotSaysWhichKeyAnEntityStandsFor(t *testing.T) {
	h := house()
	h.entities["automation.a"] = `{"entity_id":"automation.a","platform":"automation","unique_id":"1700","labels":[]}`
	h.entities["automation.b"] = `{"entity_id":"automation.b","platform":"automation","unique_id":1700,"labels":[]}`
	s := snapshot(t, h, "", []string{"automation.a", "automation.b", "automation.unregistered"})
	for _, tc := range []struct {
		id, key string
		want    bool
	}{
		{"automation.a", "1700", true},
		{"automation.a", "1800", false},
		{"automation.b", "1700", false},
		{"automation.unregistered", "1700", false},
		{"automation.not_read", "1700", false},
	} {
		if got := s.StandsFor(tc.id, tc.key); got != tc.want {
			t.Errorf("StandsFor(%s, %s) = %v, want %v", tc.id, tc.key, got, tc.want)
		}
	}
}

func TestSnapshotNamesTheAreas(t *testing.T) {
	s := snapshot(t, house(), "", nil)
	if got := fmt.Sprint(s.Areas()); got != "[{attic Attic} {cellar Cellar} {hallway Hallway}]" {
		t.Errorf("areas = %s, want every area sorted by name", got)
	}
	if name, ok := s.AreaName("cellar"); !ok || name != "Cellar" {
		t.Errorf("AreaName(cellar) = %q, %v", name, ok)
	}
	if _, ok := s.AreaName("garage"); ok {
		t.Error("an area the registry does not hold has a name")
	}
}
