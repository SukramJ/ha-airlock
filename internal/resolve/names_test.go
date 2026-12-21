// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package resolve_test

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/resolve"
)

func namedHouse() *home {
	h := house()
	h.entities["switch.plug"] = strings.Replace(h.entities["switch.plug"], `"labels"`, `"name": null, "original_name": "Plug", "labels"`, 1)
	h.entities["switch.moved"] = strings.Replace(h.entities["switch.moved"], `"labels"`, `"name": "Moved by me", "original_name": "Moved", "labels"`, 1)
	ids := slices.Sorted(maps.Keys(h.entities))
	list := make([]string, 0, len(ids))
	for _, id := range ids {
		list = append(list, `{"entity_id":"`+id+`"}`)
	}
	h.lists["config/entity_registry/list"] = "[" + strings.Join(list, ",") + "]"
	h.lists["config/label_registry/list"] = `[{"label_id": "mine", "name": "Mine"}, {"label_id": "unused", "name": "Unused"}]`
	return h
}

func names(t *testing.T, h *home, kind resolve.NameKind) map[string]string {
	t.Helper()
	got, err := resolve.ReadNames(context.Background(), h, "816cd011_ha_airlock", kind)
	if err != nil {
		t.Fatalf("%s: %v", kind, err)
	}
	out := map[string]string{}
	for _, n := range got {
		out[n.ID] = fmt.Sprintf("%s/%d", n.Name, n.Count)
	}
	return out
}

func TestNamesCountWhatASelectorOfTheValueWouldMatch(t *testing.T) {
	t.Parallel()
	h := namedHouse()
	entities := names(t, h, resolve.NameEntities)
	if entities["switch.plug"] != "Plug/1" || entities["switch.moved"] != "Moved by me/1" || entities["sensor.loose"] != "/1" {
		t.Errorf("entities by their own name, else the original: %v", entities)
	}
	labels := names(t, h, resolve.NameLabels)
	// A label nothing carries is listed; one only a device carries, and the
	// registry does not name, is listed under its id.
	if labels["mine"] != "Mine/1" || labels["unused"] != "Unused/0" || !strings.HasPrefix(labels["infra"], "/") {
		t.Errorf("labels: %v", labels)
	}
	areas := names(t, h, resolve.NameAreas)
	if areas["hallway"] != "Hallway/1" || areas["attic"] != "Attic/1" {
		t.Errorf("areas: the plug lies in its device's area, the moved switch in its own: %v", areas)
	}
	if domains := names(t, h, resolve.NameDomains); domains["light"] != "/2" {
		t.Errorf("domains: %v", domains)
	}
	if h.calls["config/floor_registry/list"] != 0 || h.calls["config/label_registry/list"] != 1 {
		t.Errorf("a registry is read only for its own kind: %v", h.calls)
	}
}

func TestNamesOfAnUnknownKindAreRefused(t *testing.T) {
	t.Parallel()
	if _, err := resolve.ReadNames(context.Background(), namedHouse(), "", "rooms"); err == nil {
		t.Fatal("an unknown kind was read")
	}
}

// The external statistics are offered by their ids with their names, each
// counting no entity; one whose stored source is not its prefix, and an
// entity's statistic, are not offered (ADR 0044). Nothing else is read.
func TestNamesOfStatisticsAreTheExternalOnes(t *testing.T) {
	t.Parallel()
	h := namedHouse()
	h.lists["recorder/list_statistic_ids"] = `[
  {"statistic_id":"sensor.energy","name":null,"source":"recorder"},
  {"statistic_id":"tibber:energy_home","name":"Home","source":"tibber"},
  {"statistic_id":"opower:elec","name":"Elec","source":"tibber"},
  {"statistic_id":"m44:price","name":null,"source":"m44"}
]`
	got := names(t, h, resolve.NameStatistics)
	want := map[string]string{"tibber:energy_home": "Home/0", "m44:price": "/0"}
	if !maps.Equal(got, want) {
		t.Errorf("statistics: %v, want %v", got, want)
	}
	if h.calls["config/entity_registry/list"] != 0 {
		t.Errorf("the entities were read for the names of statistics: %v", h.calls)
	}
}
