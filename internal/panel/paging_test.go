// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/panel"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
)

// nameKeys is the key each kind's recorded state carries its name under,
// "" for a kind whose state no tool records a name of.
var nameKeys = map[catalog.Kind]string{
	catalog.KindHelper: "name", catalog.KindArea: "name", catalog.KindLabel: "name", catalog.KindScene: "name",
	catalog.KindEntity: "name", catalog.KindScript: "alias", catalog.KindAutomation: "alias", catalog.KindDashboard: "dashboard.title",
}

// namedState is a state that holds name under key; a dotted key is a
// field of an object ("dashboard.title").
func namedState(key, name string) json.RawMessage {
	if outer, inner, nested := strings.Cut(key, "."); nested {
		return json.RawMessage(fmt.Sprintf(`{%q:{%q:%q}}`, outer, inner, name))
	}
	return json.RawMessage(fmt.Sprintf(`{%q:%q}`, key, name))
}

// Every kind of configuration is named from its recorded states: a rename
// shows both names, a creation the new one only. A kind added to the
// catalogue without a case is reported unknown and fails here.
func TestEveryKindIsNamedFromItsStates(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	for _, kind := range catalog.Kinds() {
		key, ok := nameKeys[kind]
		if !ok {
			t.Errorf("%s: the test names no key for the kind", kind)
			continue
		}
		if _, known := panel.NameOf(string(kind), json.RawMessage(`{}`)); !known {
			t.Errorf("%s: nameOf has no case for the kind", kind)
		}
		before, after := json.RawMessage(`{"x":1}`), json.RawMessage(`{"x":2}`)
		if key != "" {
			before, after = namedState(key, "Old "+string(kind)), namedState(key, "New "+string(kind))
		}
		f.changes.list = append(f.changes.list,
			changes.Change{ID: string(kind) + "-rename", Time: at, Client: "c", Kind: string(kind), Object: "o", Before: before, After: after},
			changes.Change{ID: string(kind) + "-create", Time: at, Client: "c", Kind: string(kind), Object: "o", After: after},
		)
	}
	f.changes.list = append(f.changes.list,
		changes.Change{ID: "null-name", Time: at, Kind: "entity", Object: "light.a", Before: json.RawMessage(`{"name":null}`), After: json.RawMessage(`{"name":5}`)},
	)

	_, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/changes?limit=200", "", nil)
	var got struct {
		Changes []struct {
			ID     string `json:"id"`
			Change struct {
				NameBefore *string `json:"name_before"`
				NameAfter  *string `json:"name_after"`
			} `json:"change"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	shown := map[string][2]string{}
	for _, c := range got.Changes {
		var b, a string
		if c.Change.NameBefore != nil {
			b = *c.Change.NameBefore
		}
		if c.Change.NameAfter != nil {
			a = *c.Change.NameAfter
		}
		shown[c.ID] = [2]string{b, a}
	}
	for _, kind := range catalog.Kinds() {
		wantOld, wantNew := "Old "+string(kind), "New "+string(kind)
		if nameKeys[kind] == "" {
			wantOld, wantNew = "", ""
		}
		if s := shown[string(kind)+"-rename"]; s != [2]string{wantOld, wantNew} {
			t.Errorf("%s rename: names %q, want %q → %q", kind, s, wantOld, wantNew)
		}
		if s := shown[string(kind)+"-create"]; s != [2]string{"", wantNew} {
			t.Errorf("%s creation: names %q, want only %q", kind, s, wantNew)
		}
	}
	if s := shown["null-name"]; s != [2]string{"", ""} {
		t.Errorf("a null name and a name that is no string: names %q, want none", s)
	}
}

// pagedCore is a Home Assistant whose entities are the ids given, each
// registered in the area given ("" for none), with the areas given.
func pagedCore(entities [][2]string, areas map[string]string) cannedCore {
	list, entries, registry := make([]map[string]any, 0, len(entities)), map[string]any{}, make([]map[string]any, 0, len(areas))
	for _, e := range entities {
		list = append(list, map[string]any{"entity_id": e[0]})
		var area any
		if e[1] != "" {
			area = e[1]
		}
		entries[e[0]] = map[string]any{"area_id": area, "platform": "demo", "labels": []string{}}
	}
	for id, name := range areas {
		registry = append(registry, map[string]any{"area_id": id, "name": name, "labels": []string{}})
	}
	encode := func(v any) string {
		data, err := json.Marshal(v)
		if err != nil {
			panic(err)
		}
		return string(data)
	}
	return cannedCore{
		"config/device_registry/list": `[]`, "config/area_registry/list": encode(registry),
		"config/device_registry/list_composite_splits": `{}`, "config/entity_registry/list": encode(list),
		"get_states": `[]`, "config/entity_registry/get_entries": encode(entries),
		"config/floor_registry/list": `[]`, "config/label_registry/list": `[]`,
	}
}

type inForcePage struct {
	Rows []struct {
		EntityID string `json:"entity_id"`
		Area     string `json:"area"`
		AreaName string `json:"area_name"`
	} `json:"items"`
	Total int    `json:"total"`
	Next  string `json:"next"`
	Areas []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"areas"`
}

func (f *fixture) inForce(t *testing.T, query url.Values) inForcePage {
	t.Helper()
	query.Set("client", "c")
	status, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/in-force?"+query.Encode(), "", nil)
	if status != http.StatusOK {
		t.Fatalf("%s: status %d: %s", query.Encode(), status, data)
	}
	var page inForcePage
	if err := json.Unmarshal(data, &page); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	return page
}

// Walking the in-force pages with a small limit lists every entity the
// filters match once, in the order of the ids, and the total speaks of
// them all; the areas are listed whatever the filter.
func TestInForcePagesCoverTheListOnce(t *testing.T) {
	t.Parallel()
	entities := [][2]string{
		{"light.desk", "kitchen"},
		{"light.hall", "hall"},
		{"light.kitchen_top", "kitchen"},
		{"light.lamp", ""},
		{"switch.desk_fan", "kitchen"},
		{"switch.pump", "hall"},
		{"switch.tv", "kitchen"},
	}
	f := newFixtureOn(t, rulestore.View{}, false, pagedCore(entities, map[string]string{"kitchen": "Küche", "hall": "Hall", "attic": "Attic"}))
	for _, filter := range []url.Values{
		{}, {"area": {"kitchen"}}, {"domain": {"switch"}}, {"q": {"DESK"}}, {"area": {"kitchen"}, "domain": {"light"}, "q": {"k"}},
	} {
		all := f.inForce(t, url.Values{"area": filter["area"], "domain": filter["domain"], "q": filter["q"], "limit": {"200"}})
		if all.Next != "" || len(all.Rows) != all.Total || all.Total == 0 {
			t.Errorf("%v: the whole list: %d rows, total %d, next %q", filter, len(all.Rows), all.Total, all.Next)
		}
		if len(all.Areas) != 3 {
			t.Errorf("%v: areas %v, want all three", filter, all.Areas)
		}
		var want, walked []string
		for _, r := range all.Rows {
			want = append(want, r.EntityID)
			if wantName := map[string]string{"kitchen": "Küche", "hall": "Hall"}[r.Area]; r.AreaName != wantName {
				t.Errorf("%s: area name %q, want %q", r.EntityID, r.AreaName, wantName)
			}
		}
		after := ""
		for range len(entities) + 1 {
			page := f.inForce(t, url.Values{"area": filter["area"], "domain": filter["domain"], "q": filter["q"], "limit": {"2"}, "after": {after}})
			if page.Total != all.Total {
				t.Errorf("%v after %q: total %d, want %d", filter, after, page.Total, all.Total)
			}
			for _, r := range page.Rows {
				walked = append(walked, r.EntityID)
			}
			if page.Next == "" {
				break
			}
			after = page.Next
		}
		if !slices.Equal(walked, want) {
			t.Errorf("%v: pages walked %v, want each of %v once", filter, walked, want)
		}
	}
	status, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/explain?client=c&entity=light.desk", "", nil)
	if status != http.StatusOK || !strings.Contains(string(data), `"area":"kitchen","area_name":"Küche"`) ||
		strings.Count(string(data), `"area_name":"Küche"`) != 2 {
		t.Errorf("explain names the area in its row and its target: status %d: %s", status, data)
	}
	if got := f.inForce(t, url.Values{"q": {"DESK"}, "limit": {"200"}}); got.Total != 2 {
		t.Errorf("the id search is not case-insensitive: %+v", got)
	}
}

// The in-force limit has a default and a cap, and a limit that is not one
// is refused.
func TestInForceLimitIsBounded(t *testing.T) {
	t.Parallel()
	entities := make([][2]string, 0, 205)
	for i := range 205 {
		entities = append(entities, [2]string{fmt.Sprintf("light.l%03d", i), ""})
	}
	f := newFixtureOn(t, rulestore.View{}, false, pagedCore(entities, nil))
	if page := f.inForce(t, url.Values{}); len(page.Rows) != 50 || page.Next != "light.l049" || page.Total != 205 {
		t.Errorf("default page: %d rows, next %q, total %d; want 50, light.l049, 205", len(page.Rows), page.Next, page.Total)
	}
	if page := f.inForce(t, url.Values{"limit": {"100000"}}); len(page.Rows) != 200 || page.Next != "light.l199" {
		t.Errorf("limit above the cap: %d rows, next %q; want 200, light.l199", len(page.Rows), page.Next)
	}
	if page := f.inForce(t, url.Values{"after": {"light.l199"}, "limit": {"200"}}); len(page.Rows) != 5 || page.Next != "" {
		t.Errorf("last page: %d rows, next %q; want 5 and none", len(page.Rows), page.Next)
	}
	for _, bad := range []string{"0", "-1", "ten"} {
		status, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/in-force?client=c&limit="+bad, "", nil)
		if status != http.StatusBadRequest || !strings.Contains(string(data), `"key":"error.page.limit"`) {
			t.Errorf("limit %s: status %d: %s", bad, status, data)
		}
	}
}

type changesPage struct {
	Changes []struct {
		ID string `json:"id"`
	} `json:"items"`
	Older string `json:"next"`
}

func (f *fixture) changePage(t *testing.T, query string) changesPage {
	t.Helper()
	status, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/changes?"+query, "", nil)
	if status != http.StatusOK {
		t.Fatalf("%s: status %d: %s", query, status, data)
	}
	var page changesPage
	if err := json.Unmarshal(data, &page); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	return page
}

// Walking the changes pages with a small limit lists every change once,
// newest first; the limit has a default and a cap, and a change the
// journal does not hold or a limit that is not one is refused.
func TestChangesPagesCoverTheJournalOnce(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	var want []string
	for i := 205; i > 0; i-- {
		id := fmt.Sprintf("c%03d", i)
		want = append(want, id)
		f.changes.list = append(f.changes.list, changes.Change{ID: id, Kind: "helper", Object: "input_boolean.x", After: json.RawMessage(`{"name":"X"}`)})
	}
	for _, limit := range []int{7, 200} {
		var walked []string
		before := ""
		for range len(want) + 1 {
			page := f.changePage(t, fmt.Sprintf("limit=%d&after=%s", limit, before))
			for _, c := range page.Changes {
				walked = append(walked, c.ID)
			}
			if page.Older == "" {
				break
			}
			before = page.Older
		}
		if !slices.Equal(walked, want) {
			t.Errorf("limit %d: pages walked %d changes, want each of %d once: %v", limit, len(walked), len(want), walked)
		}
	}
	if page := f.changePage(t, ""); len(page.Changes) != 25 || page.Older != "c181" {
		t.Errorf("default page: %d changes, older %q; want 25, c181", len(page.Changes), page.Older)
	}
	if page := f.changePage(t, "limit=100000"); len(page.Changes) != 200 || page.Older != "c006" {
		t.Errorf("limit above the cap: %d changes, older %q; want 200, c006", len(page.Changes), page.Older)
	}
	for query, key := range map[string]string{
		"after=c999": "error.changes.cursor", "limit=0": "error.page.limit", "limit=ten": "error.page.limit",
	} {
		status, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/changes?"+query, "", nil)
		if status != http.StatusBadRequest || !strings.Contains(string(data), `"key":"`+key+`"`) {
			t.Errorf("%s: status %d: %s; want 400 with %s", query, status, data, key)
		}
	}
}

// A filter on changes and on what was written speaks of the whole list: a
// match far beyond the first page is listed on the first page of the
// filtered list, the total counts every match, and a facet's counts leave
// out its own selection. The control is the unfiltered first page, which
// does not hold that match.
func TestChangesAndWrittenFiltersSpeakOfTheWholeList(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	for i := 205; i > 0; i-- {
		c := changes.Change{ID: fmt.Sprintf("c%03d", i), Client: "c", Tool: "input_boolean_update", Kind: "helper", Object: "input_boolean.x", After: json.RawMessage(`{"name":"X"}`)}
		if i == 1 {
			c.Failed, c.Object = "Home Assistant refused it", "input_boolean.far"
		}
		f.changes.list = append(f.changes.list, c)
	}
	type answer struct {
		Items   []map[string]any            `json:"items"` // wire-decoded JSON
		Total   int                         `json:"total"`
		Flagged int                         `json:"flagged"`
		Facets  map[string][]map[string]any `json:"facets"` // wire-decoded JSON
	}
	read := func(path string) answer {
		t.Helper()
		status, _, data := f.do(t, f.admin(), http.MethodGet, path, "", nil)
		if status != http.StatusOK {
			t.Fatalf("%s: status %d: %s", path, status, data)
		}
		var got answer
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		return got
	}
	first := read("/api/v1/changes?limit=5")
	for _, item := range first.Items {
		if item["id"] == "c001" {
			t.Fatalf("control: the unfiltered first page holds the oldest change: %+v", first)
		}
	}
	if first.Total != 205 {
		t.Fatalf("control: total %d, want 205", first.Total)
	}
	failed := read("/api/v1/changes?limit=5&state=failed")
	if failed.Total != 1 || len(failed.Items) != 1 || failed.Items[0]["id"] != "c001" {
		t.Errorf("state=failed: %+v; want the oldest change, alone", failed)
	}
	if states := fmt.Sprint(failed.Facets["state"]); !strings.Contains(states, "made") {
		t.Errorf("the state facet leaves out its own selection: %s", states)
	}
	if found := read("/api/v1/changes?q=FAR"); found.Total != 1 || found.Items[0]["id"] != "c001" {
		t.Errorf("the search reads the object: %+v", found)
	}

	for i := range 60 {
		state := gate.WrittenAllowed
		if i == 59 {
			state = gate.WrittenFlagged
		}
		f.writer.items = append(f.writer.items, gate.Written{Kind: "automation", Object: fmt.Sprintf("automation.a%02d", i), Change: fmt.Sprintf("w%02d", i), Client: "c", State: state})
	}
	if first := read("/api/v1/written?limit=5"); first.Total != 60 || first.Flagged != 1 {
		t.Errorf("written: total %d, flagged %d; want 60 and the one flagged of the whole list", first.Total, first.Flagged)
	}
	flagged := read("/api/v1/written?limit=5&state=flagged")
	if flagged.Total != 1 || len(flagged.Items) != 1 || flagged.Items[0]["change"] != "w59" {
		t.Errorf("state=flagged: %+v; want the last item, alone", flagged)
	}
}
