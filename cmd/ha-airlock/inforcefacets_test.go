// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"testing"
)

// The server as main builds it decides every entity for the class the
// in-force view asks about, not only those of the page: with a page of one,
// the effect counts sum to the total and each count is what the gate
// decides, read back by filtering on the effect. A facet's counts leave out
// its own selection. The control is the page, which shows one row.
func TestServedInForceFacetsCountEveryEntity(t *testing.T) {
	t.Parallel()
	entry := func(id, area string) string {
		return `{"entity_id":"` + id + `","labels":[],"device_id":null,"area_id":` + area + `,"platform":"demo","name":null,` +
			`"original_name":null,"device_class":null,"original_device_class":null,"entity_category":null}`
	}
	kitchen, cellar, plug := entry("light.kitchen", `"kitchen"`), entry("light.cellar", `"cellar"`), entry("switch.plug", "null")
	r := startRegistryServer(t, []string{
		rule("kitchen", `{}`, `{"areas":["kitchen"]}`, "control", "allow"),
		rule("cellar", `{}`, `{"areas":["cellar"]}`, "control", "ask"),
	}, map[string]string{
		"config/entity_registry/get_entries": `{"light.kitchen":` + kitchen + `,"light.cellar":` + cellar + `,"switch.plug":` + plug + `}`,
		"config/entity_registry/list":        `[` + kitchen + `,` + cellar + `,` + plug + `]`,
		"config/area_registry/list": `[{"area_id":"kitchen","name":"Kitchen","floor_id":null,"labels":[]},` +
			`{"area_id":"cellar","name":"Cellar","floor_id":null,"labels":[]}]`,
	}, nil)
	r.authorize(t, "local")

	type answer struct {
		Items []struct {
			EntityID string               `json:"entity_id"`
			Classes  map[string]shownCell `json:"classes"`
		} `json:"items"`
		Total  int `json:"total"`
		Facets map[string][]struct {
			Value string `json:"value"`
			Name  string `json:"name"`
			Count int    `json:"count"`
		} `json:"facets"`
	}
	read := func(query string) answer {
		t.Helper()
		status, _, body := r.inForce(t, query)
		if status != 200 {
			t.Fatalf("%s: status %d: %s", query, status, body)
		}
		var got answer
		if err := json.Unmarshal([]byte(body), &got); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		return got
	}

	all := read("&class=control&limit=1")
	counts, sum := map[string]int{}, 0
	for _, v := range all.Facets["effect"] {
		counts[v.Value] = v.Count
		sum += v.Count
	}
	if len(all.Items) != 1 || all.Total != 3 || sum != all.Total {
		t.Fatalf("a page of one: %d rows, total %d, effects %v; want 1 row and effects summing to a total of 3", len(all.Items), all.Total, counts)
	}
	for effect, want := range map[string]string{"allow": "light.kitchen", "ask": "light.cellar", "deny": "switch.plug"} {
		got := read("&class=control&effect=" + effect)
		if counts[effect] != 1 || got.Total != 1 || got.Items[0].EntityID != want || got.Items[0].Classes["control"].Effect != effect {
			t.Errorf("%s: counted %d, listed %+v; want %s, decided %s", effect, counts[effect], got.Items, want, effect)
		}
		n := 0
		for _, v := range got.Facets["effect"] {
			n += v.Count
		}
		if n != 3 {
			t.Errorf("%s: the effect facet leaves out its own selection: %v", effect, got.Facets["effect"])
		}
	}
	if areas := read("&area=kitchen").Facets["area"]; len(areas) != 2 || areas[0].Name == "" {
		t.Errorf("the area facet names its areas and leaves out its own selection: %+v", areas)
	}
	if reads := read("&class=read&effect=allow"); reads.Total != 3 {
		t.Errorf("the class asked about decides the effect: read allows %d, want 3", reads.Total)
	}
}
