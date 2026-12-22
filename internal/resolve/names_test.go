// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package resolve_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/hacore"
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

// An integration's count is its entities; the external statistics it is
// the source of are counted apart, so a source that imports series only is
// offered with no entity. A series whose stored source is not its prefix
// adds nothing (ADR 0044, decisions 2 and 4).
func TestNamesOfIntegrationsHoldTheSourcesOfExternalStatistics(t *testing.T) {
	t.Parallel()
	h := namedHouse()
	h.lists["recorder/list_statistic_ids"] = `[
  {"statistic_id":"sensor.energy","name":null,"source":"recorder"},
  {"statistic_id":"zha:energy","name":null,"source":"zha"},
  {"statistic_id":"elvia:hourly","name":"Hourly","source":"elvia"},
  {"statistic_id":"elvia:daily","name":null,"source":"elvia"},
  {"statistic_id":"opower:elec","name":null,"source":"tibber"}
]`
	got, err := resolve.ReadNames(context.Background(), h, "816cd011_ha_airlock", resolve.NameIntegrations)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]string{}
	for _, n := range got {
		counts[n.ID] = fmt.Sprintf("%d/%d", n.Count, n.Series)
	}
	if counts["zha"] == "" || !strings.HasSuffix(counts["zha"], "/1") || strings.HasPrefix(counts["zha"], "0/") {
		t.Errorf("zha holds its entities and one series: %v", counts)
	}
	if counts["elvia"] != "0/2" {
		t.Errorf("a source of series only is offered with its series: %v", counts)
	}
	for _, id := range []string{"opower", "tibber", "recorder", "sensor"} {
		if _, ok := counts[id]; ok {
			t.Errorf("%s is offered: %v", id, counts)
		}
	}
}

// A recorder that cannot be read fails the kind: an empty list would mark
// a source the rules match as unknown. A Home Assistant without the
// recorder, which answers its command as unknown, holds no statistic: its
// integrations are offered without series.
func TestNamesOfIntegrationsFailWhenTheStatisticsCannotBeRead(t *testing.T) {
	t.Parallel()
	h := namedHouse()
	h.fail = map[string]error{"recorder/list_statistic_ids": errors.New("down")}
	if _, err := resolve.ReadNames(context.Background(), h, "816cd011_ha_airlock", resolve.NameIntegrations); err == nil {
		t.Fatal("the integrations were read without the statistics")
	}
	h.fail = map[string]error{"recorder/list_statistic_ids": &hacore.CommandError{Code: "unknown_command", Message: "Unknown command."}}
	got, err := resolve.ReadNames(context.Background(), h, "816cd011_ha_airlock", resolve.NameIntegrations)
	if err != nil || !slices.ContainsFunc(got, func(n resolve.Name) bool { return n.ID == "zha" && n.Count > 0 && n.Series == 0 }) {
		t.Errorf("without the recorder: %+v (%v), want the integrations without series", got, err)
	}
}

// The names of the external statistics fail as the integrations do when
// the recorder cannot be read; a Home Assistant without the recorder holds
// none, so the list is empty, not a failure.
func TestNamesOfStatisticsAreEmptyWithoutTheRecorder(t *testing.T) {
	t.Parallel()
	h := namedHouse()
	for name, down := range map[string]error{
		"no answer":     errors.New("down"),
		"another error": &hacore.CommandError{Code: "unknown_error", Message: "Unknown error"},
	} {
		h.fail = map[string]error{"recorder/list_statistic_ids": down}
		if got, err := resolve.ReadNames(context.Background(), h, "816cd011_ha_airlock", resolve.NameStatistics); err == nil {
			t.Errorf("%s: read as %+v, want the failure", name, got)
		}
	}
	h.fail = map[string]error{"recorder/list_statistic_ids": &hacore.CommandError{Code: "unknown_command", Message: "Unknown command."}}
	got, err := resolve.ReadNames(context.Background(), h, "816cd011_ha_airlock", resolve.NameStatistics)
	if err != nil || len(got) != 0 {
		t.Errorf("without the recorder: %+v (%v), want no statistic and no failure", got, err)
	}
}
