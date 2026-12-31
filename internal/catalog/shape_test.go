// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

func TestEveryListedToolDeclaresItsResultShape(t *testing.T) {
	t.Parallel()
	listed := 0
	for _, tool := range catalog.All() {
		r := tool.Result
		// A named read may declare a shape for the entities it returns
		// about its subject (scene_get); every listed read declares one.
		namedRead := tool.Subjects.Source == catalog.SourceNamed && tool.Class == rules.Read
		if (r.Items != "") != (tool.Subjects.Source == catalog.SourceListed) && !namedRead {
			t.Errorf("tool %q: a result shape exactly for listed subjects and named reads, got items %q for source %d", tool.Name, r.Items, tool.Subjects.Source)
			continue
		}
		if r.Items == "" {
			continue
		}
		if len(r.Fields) > 0 != namedRead {
			t.Errorf("tool %q: passed-through fields %v exactly for a named read", tool.Name, r.Fields)
		}
		listed++

		// The logbook is the one list whose items are not one subject
		// each; it is decided whole.
		if r.Whole != (tool.Name == "logbook_events") {
			t.Errorf("tool %q decided whole: %v; only logbook_events is", tool.Name, r.Whole)
		}
		if r.Whole {
			if r.ID != "" || r.NoID || r.Absent != "" {
				t.Errorf("tool %q is decided whole but declares an id or absent ids", tool.Name)
			}
			// What a remote client is given of an entry is declared, or
			// the list is the local profile's only (ADR 0023, decision 3).
			// The logbook is open to remote clients by the rules, so it
			// declares it: the entity first, and every subject kept.
			if rows := r.Rows; rows == nil || len(rows.Subjects) == 0 || rows.Subjects[0] != "entity_id" ||
				slices.ContainsFunc(rows.Subjects, func(k string) bool { return !slices.Contains(rows.Keep, k) }) {
				t.Errorf("tool %q is decided whole and does not declare its rows for a remote client, the entity first and kept: %+v", tool.Name, r.Rows)
				continue
			}
			// Its entries are the recorder's: without the key of their time
			// the gate could not cut them, and would not (ADR 0049).
			if r.Rows.When == "" {
				t.Errorf("tool %q declares no time to cut its entries by", tool.Name)
			}
			for key, subject := range r.Rows.Undated {
				if !slices.Contains(r.Rows.Subjects, subject) {
					t.Errorf("tool %q: %s is the state of %s, which is no subject of its entries", tool.Name, key, subject)
				}
			}
		} else {
			if r.Rows != nil {
				t.Errorf("tool %q declares rows for a remote client but is decided item by item", tool.Name)
			}
			id := map[rules.TargetKind]string{
				rules.TargetEntity: "entity_id", rules.TargetArea: "area_id",
				rules.TargetLabel: "label_id", rules.TargetFloor: "floor_id",
				rules.TargetDashboard: "url_path", rules.TargetApp: "slug",
			}[tool.Subjects.Of]
			// The recorder names an entity's statistics by its entity id,
			// under its own key.
			if tool.Name == "statistics_list" || tool.Name == "statistics_validate" || tool.Subjects.Of == rules.TargetStatistic {
				id = "statistic_id"
			}
			if r.ID != id {
				t.Errorf("tool %q lists subjects of kind %d by %q, want %q", tool.Name, tool.Subjects.Of, r.ID, id)
			}
		}
		// entities_list and the helper lists take their entities from the
		// entity registry, and statistics_list is held to it; states_get
		// from the states, where an entity need not be registered;
		// statistics_validate is held to it as statistics_list is.
		if r.Registered != (tool.Name == "entities_list" || r.Items == "helpers" || tool.Name == "scene_list" || tool.Name == "script_list" ||
			tool.Name == "automation_list" || tool.Name == "update_list" || tool.Name == "statistics_list" || tool.Name == "statistics_validate") {
			t.Errorf("tool %q declares its items registered: %v", tool.Name, r.Registered)
		}
		if r.NoID != strings.HasSuffix(tool.Result.Items, "helpers") {
			t.Errorf("tool %q allows an item without id: %v; only the helper lists do", tool.Name, r.NoID)
		}
		if r.Absent != "" && tool.Subjects.Of != rules.TargetEntity {
			t.Errorf("tool %q declares absent ids for subjects of kind %d", tool.Name, tool.Subjects.Of)
		}

		keys := append([]string{r.Items, r.Absent}, r.Flags...)
		slices.Sort(keys)
		if len(slices.Compact(keys)) != len(r.Flags)+2 || slices.Contains(r.Flags, "") {
			t.Errorf("tool %q declares a result key twice or empty: %q %q %v", tool.Name, r.Items, r.Absent, r.Flags)
		}

		var schema struct {
			Properties map[string]struct {
				Type string `json:"type"`
			} `json:"properties"`
		}
		if err := json.Unmarshal(tool.InputSchema, &schema); err != nil {
			t.Fatalf("tool %q: input schema: %v", tool.Name, err)
		}
		if l := r.Limit; l != (catalog.Limit{}) {
			if schema.Properties[l.Arg].Type != "integer" || l.Default < 1 || !slices.Contains(r.Flags, l.Flag) {
				t.Errorf("tool %q: limit %+v names no integer argument, no default or no declared flag", tool.Name, l)
			}
		}
	}
	// entities_list, states_get, eight helper lists, the area, label and
	// floor lists, the logbook, scene_list, scene_get, script_list and
	// automation_list, dashboard_list, and app_list, update_list and
	// update_release_notes, statistics_list, statistics_validate and
	// external_statistics_list.
	if listed != 25 {
		t.Errorf("%d tools declare a result shape, want 25", listed)
	}
}

// listedHome answers every command a listed read sends, so that each of
// them returns items: more entities than entities_list returns by default,
// one helper of each domain with an entity and one without.
type listedHome struct{ entities int }

func (h listedHome) Call(_ context.Context, command string, _, out any) error {
	var answer any
	switch command {
	case "config/entity_registry/list":
		domains := []string{"input_boolean", "input_number", "input_text", "input_select", "input_datetime", "input_button", "counter", "timer"}
		entries := make([]map[string]any, 0, h.entities+len(domains))
		for i := range h.entities {
			entries = append(entries, map[string]any{"entity_id": fmt.Sprintf("light.l%d", i), "labels": []string{}, "platform": "hue"})
		}
		for _, domain := range domains {
			entries = append(entries, map[string]any{"entity_id": domain + ".a", "platform": domain, "unique_id": "a", "labels": []string{}})
		}
		entries = append(entries,
			map[string]any{"entity_id": "scene.a", "platform": "homeassistant", "unique_id": "1700000000", "name": nil, "original_name": "A"},
			map[string]any{"entity_id": "scene.b", "platform": "hue", "unique_id": "x", "name": nil, "original_name": "B"},
			map[string]any{"entity_id": "script.a", "platform": "script", "unique_id": "a", "name": nil, "original_name": "A"},
			map[string]any{"entity_id": "automation.a", "platform": "automation", "unique_id": "1700000000000", "name": nil, "original_name": "A"},
			map[string]any{"entity_id": "update.a", "platform": "hassio", "device_id": "app", "unique_id": "a_version_latest"})
		answer = entries
	case "config/entity_registry/get":
		answer = map[string]any{"entity_id": "scene.a", "platform": "homeassistant", "unique_id": "1700000000", "name": "Evening"}
	case "get_states":
		answer = []map[string]any{
			{"entity_id": "light.l0", "state": "on", "attributes": map[string]any{}, "last_changed": "t", "last_updated": "t"},
			{"entity_id": "update.a", "state": "off", "attributes": map[string]any{"installed_version": "1.0", "latest_version": "1.0"}},
		}
	case "config/device_registry/list":
		answer = []map[string]any{{"id": "app", "identifiers": [][]string{{"hassio", "a"}}, "model": "Home Assistant App", "name": "A"}}
	case "update/release_notes":
		answer = map[string]any{"release_notes": "notes", "messages": []any{}}
	case "logbook/get_events":
		events := make([]map[string]any, 0, 1+h.entities)
		events = append(events, map[string]any{"name": "Home Assistant", "message": "started", "when": 0.0})
		for i := range h.entities {
			events = append(events, map[string]any{"entity_id": fmt.Sprintf("light.l%d", i), "state": "on", "when": float64(i + 1)})
		}
		answer = events
	case "config/area_registry/list":
		answer = []map[string]any{{"area_id": "kitchen", "name": "Kitchen", "aliases": []string{}, "labels": []string{}}}
	case "config/label_registry/list":
		answer = []map[string]any{{"label_id": "garden", "name": "Garden"}}
	case "lovelace/dashboards/list":
		answer = []map[string]any{
			{"id": "airlock_a", "url_path": "airlock-a", "mode": "storage", "title": "A", "show_in_sidebar": true, "require_admin": false},
			{"url_path": "yaml-b", "mode": "yaml", "title": "B", "show_in_sidebar": true, "require_admin": false},
		}
	case "recorder/list_statistic_ids":
		answer = []map[string]any{
			{"statistic_id": "sensor.energy", "has_mean": false, "has_sum": true, "mean_type": 0, "source": "recorder"},
			{"statistic_id": "tibber:energy_home", "has_mean": false, "has_sum": true, "mean_type": 0, "source": "tibber"},
		}
	case "config/floor_registry/list":
		answer = []map[string]any{{"floor_id": "ground", "name": "Ground", "aliases": []string{}}}
	case "recorder/validate_statistics":
		answer = map[string]any{"sensor.energy": []map[string]any{{"type": "no_state", "data": map[string]any{"statistic_id": "sensor.energy"}}}}
	default:
		if !strings.HasSuffix(command, "/list") {
			return fmt.Errorf("unexpected command %s", command)
		}
		answer = []map[string]any{{"id": "a", "name": "A"}, {"id": "b", "name": "B"}}
	}
	raw, err := json.Marshal(answer)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

func TestListedResultsMatchTheirDeclaredShape(t *testing.T) {
	t.Parallel()
	args := map[string]string{
		"states_get":           `{"entity_ids":["light.l0","light.gone"]}`,
		"logbook_events":       `{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T09:00:00Z"}`,
		"scene_get":            `{"entity_id":"scene.a"}`,
		"update_release_notes": `{"entity_id":"update.a"}`,
	}
	for _, tool := range catalog.All() {
		r := tool.Result
		if r.Items == "" {
			continue
		}
		a, ok := args[tool.Name]
		if !ok {
			a = `{}`
		}
		home := listedHome{entities: r.Limit.Default + 1}
		out, err := tool.Handler(context.Background(), declared(t, tool.Name, home, false), json.RawMessage(a))
		if err != nil {
			t.Errorf("tool %q: %v", tool.Name, err)
			continue
		}
		if err := r.Check(out); err != nil {
			t.Errorf("tool %q returns a result outside its declared shape: %v", tool.Name, err)
			continue
		}
		var top map[string]json.RawMessage
		var items []json.RawMessage
		if json.Unmarshal(out, &top) != nil || json.Unmarshal(top[r.Items], &items) != nil || len(items) == 0 {
			t.Errorf("tool %q returns no items, so its shape is not exercised: %s", tool.Name, out)
		}
		// Every declared key is there, so a key the gate sets is one the
		// tool sets too.
		for _, key := range append([]string{r.Absent}, r.Flags...) {
			if _, ok := top[key]; key != "" && !ok {
				t.Errorf("tool %q does not return its declared key %q", tool.Name, key)
			}
		}
		// A declared limit is the gate's to apply, after the filter: the
		// tool returns every item, uncut.
		if l := r.Limit; l != (catalog.Limit{}) {
			var flag bool
			if len(items) <= l.Default || json.Unmarshal(top[l.Flag], &flag) != nil || flag {
				t.Errorf("tool %q returns %d items with %s=%s, want more than its default %d and the flag unset: the gate cuts after the filter",
					tool.Name, len(items), l.Flag, top[l.Flag], l.Default)
			}
		}
	}
}

func TestAResultOutsideItsShapeIsRefused(t *testing.T) {
	t.Parallel()
	entities := catalog.Shape{Items: "entities", ID: "entity_id", Flags: []string{"truncated"}}
	states := catalog.Shape{Items: "states", ID: "entity_id", Absent: "missing"}
	helpers := catalog.Shape{Items: "helpers", ID: "entity_id", NoID: true}
	whole := catalog.Shape{Items: "events", Whole: true}
	cases := []struct {
		shape  catalog.Shape
		result string
		ok     bool
	}{
		{entities, `{"entities":[{"entity_id":"light.a"}],"truncated":false}`, true},
		{entities, `{"entities":[],"truncated":true}`, true},
		{entities, `null`, false},
		{entities, `[]`, false},
		{entities, `{"entities":[{"entity_id":"light.a"}]}`, false},
		{entities, `{"entities":null,"truncated":false}`, false},
		{entities, `{"entities":[null],"truncated":false}`, false},
		{entities, `{"entities":["light.a"],"truncated":false}`, false},
		{entities, `{"entities":[{"id":"light.a"}],"truncated":false}`, false},
		{entities, `{"entities":[{"entity_id":""}],"truncated":false}`, false},
		{entities, `{"entities":[{"entity_id":null}],"truncated":false}`, false},
		{entities, `{"entities":[{"entity_id":7}],"truncated":false}`, false},
		{entities, `{"entities":[],"truncated":null}`, false},
		{entities, `{"entities":[],"truncated":false,"more":[{"entity_id":"light.b"}]}`, false},
		{states, `{"states":[{"entity_id":"light.a"}],"missing":["light.b"]}`, true},
		{states, `{"states":[]}`, false},
		{states, `{"states":[],"missing":null}`, false},
		{states, `{"states":[],"missing":[1]}`, false},
		{helpers, `{"helpers":[{"entity_id":""}]}`, true},
		{helpers, `{"helpers":[{"entity_id":null}]}`, false},
		{helpers, `{"helpers":[{}]}`, false},
		{whole, `{"events":[{},{"entity_id":"light.a"}]}`, true},
		{whole, `{"events":[1]}`, false},
	}
	for _, tc := range cases {
		if err := tc.shape.Check(json.RawMessage(tc.result)); (err == nil) != tc.ok {
			t.Errorf("%s as %q: error %v, want accepted %v", tc.result, tc.shape.Items, err, tc.ok)
		}
	}
}

// The client learns from the description that a list holds only what the
// owner's rules allow; a result does not say what it lacks.
func TestEveryListTellsTheClientHowTheRulesShapeIt(t *testing.T) {
	t.Parallel()
	for _, tool := range catalog.All() {
		r := tool.Result
		if r.Items == "" {
			if strings.Contains(tool.Description, "owner's rules decide what this list") {
				t.Errorf("tool %q is no list and says it is filtered", tool.Name)
			}
			continue
		}
		if !strings.HasSuffix(tool.Description, " "+catalog.ListNote(r)) {
			t.Errorf("tool %q: description does not end with how the rules shape it: %q", tool.Name, tool.Description)
		}
	}
	for shape, want := range map[string]catalog.Shape{
		catalog.WholeNote: {Items: "events", Whole: true},
		catalog.FilteredNote + " " + catalog.AbsentNote: {Items: "states", ID: "entity_id", Absent: "missing"},
		catalog.FilteredNote:                            {Items: "areas", ID: "area_id"},
	} {
		if got := catalog.ListNote(want); got != shape {
			t.Errorf("ListNote(%+v) = %q, want %q", want, got, shape)
		}
	}
}

// Do refuses: this stand-in speaks no REST.
// Do answers the configuration of the one scene the registry lists as
// editable.
func (listedHome) Do(_ context.Context, method, path, key string, _, out any) error {
	if method != "GET" || path != "/api/config/scene/config/{key}" || key != "1700000000" {
		return errors.New("this stand-in answers the scene 1700000000 only")
	}
	return json.Unmarshal([]byte(`{"id":"1700000000","name":"Evening","entities":{"light.l0":"on","light.l1":{"state":"on","brightness":120}},"metadata":{}}`), out)
}

func (listedHome) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}
