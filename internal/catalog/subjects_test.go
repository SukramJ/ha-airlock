// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// diagnosing are the tools ADR 0007 puts in the class diagnose: they return
// free text about the system, which no rule can filter by entity; and the
// list of backups, which is about the system as a whole (ADR 0018,
// decision 5); and the check of the configuration files (ADR 0020,
// decision 10); and the raw logs (ADR 0022, decision 8).
var diagnosing = []string{"system_log_list", "repairs_list_issues", "config_entries_list", "trace_list", "backup_list", "config_check", "supervisor_log_read", "app_log_read", "trace_get", "diagnostics_list", "diagnostics_get", "hardware_info", "network_info"}

func TestEveryToolDeclaresItsClassAndSubjects(t *testing.T) {
	t.Parallel()
	for _, tool := range catalog.All() {
		s := tool.Subjects
		if tool.Class == "" || s.Source == catalog.SourceUndeclared {
			t.Errorf("tool %q declares no action class or no subjects", tool.Name)
			continue
		}
		want := map[catalog.Tier][]rules.Class{
			catalog.R0: {rules.Read, rules.Diagnose},
			catalog.R1: {rules.Control},
			catalog.R2: {rules.Configure(string(tool.Kind))},
			catalog.R3: {rules.SystemBackup, rules.SystemRestart, rules.SystemApp, rules.SystemUpdate},
			catalog.R4: {rules.Files},
		}[tool.Tier]
		if !slices.Contains(want, tool.Class) {
			t.Errorf("tool %q (tier %s) has class %q; the tier allows %v", tool.Name, tool.Tier, tool.Class, want)
		}
		if (tool.Class == rules.Diagnose) != slices.Contains(diagnosing, tool.Name) {
			t.Errorf("tool %q has class %q; diagnose is exactly %v", tool.Name, tool.Class, diagnosing)
		}

		// Where the subjects come from follows from the class: a diagnosis
		// is about nothing, a read is filtered by its result, a control
		// names what it acts on, a change names its object or creates one.
		sources := map[rules.Class][]catalog.Source{
			rules.Diagnose: {catalog.SourceNone},
			rules.Files:    {catalog.SourceNone},
			rules.Read:     {catalog.SourceListed},
			rules.Control:  {catalog.SourceNamed},
		}[tool.Class]
		// A system action is about nothing, but for an App action, which
		// names its App, and an update, which names its entity (ADR 0019,
		// decision 5).
		if _, system := tool.Class.SystemKind(); system {
			sources = []catalog.Source{catalog.SourceNone}
			if tool.Class == rules.SystemApp || tool.Class == rules.SystemUpdate {
				sources = []catalog.Source{catalog.SourceNamed}
			}
		}
		// A raw log is about nothing, but for an App's, which names its
		// App (ADR 0022, decision 8).
		if tool.Class == rules.Diagnose && s.Of == rules.TargetApp {
			sources = []catalog.Source{catalog.SourceNamed}
		}
		if _, configures := tool.Class.Kind(); configures {
			sources = []catalog.Source{catalog.SourceNamed, catalog.SourceCreated}
		}
		// A read of one named subject that returns entities it names, such
		// as a scene's, declares the shape the gate filters them by.
		// So does a read of configuration that acts, which the gate passes
		// through the check of its kind.
		if tool.Class == rules.Read && (tool.Result.Items != "" || tool.Kind.Acts()) && s.Source == catalog.SourceNamed {
			sources = []catalog.Source{catalog.SourceNamed}
		}
		// A read of what the recorder kept names its entities: the gate
		// decides each, and refuses one the registry does not hold.
		if tool.Class == rules.Read && s.Recorded {
			sources = []catalog.Source{catalog.SourceNamed}
		}
		// A read of external statistics names them: the gate decides each
		// by its id (ADR 0044).
		if tool.Class == rules.Read && s.Of == rules.TargetStatistic && tool.Result.Items == "" {
			sources = []catalog.Source{catalog.SourceNamed}
		}
		if s.Recorded && (s.Source != catalog.SourceNamed || s.Of != rules.TargetEntity || tool.Tier != catalog.R0 || tool.Result.Items != "") {
			t.Errorf("tool %q is a read of the recorder, which is exactly a named read of entities at R0 without a listed result", tool.Name)
		}
		if !slices.Contains(sources, s.Source) {
			t.Errorf("tool %q of class %q has subject source %d; the class allows %v", tool.Name, tool.Class, s.Source, sources)
		}
		about := s.Source == catalog.SourceNamed || s.Source == catalog.SourceListed ||
			s.Source == catalog.SourceCreated && s.Places != nil
		if (s.Of != rules.TargetNone) != about {
			t.Errorf("tool %q: a subject kind exactly for named and listed subjects, got %d for source %d", tool.Name, s.Of, s.Source)
		}
		// A list of a registry's entries is about those entries; every
		// other read is about entities.
		if s.Source == catalog.SourceListed {
			of := map[string]rules.TargetKind{
				"area_list": rules.TargetArea, "floor_list": rules.TargetFloor, "label_list": rules.TargetLabel,
				"dashboard_list": rules.TargetDashboard, "app_list": rules.TargetApp,
				"external_statistics_list": rules.TargetStatistic,
			}[tool.Name]
			if of == rules.TargetNone {
				of = rules.TargetEntity
			}
			if s.Of != of {
				t.Errorf("tool %q lists subjects of kind %d, want %d", tool.Name, s.Of, of)
			}
		}
		if (s.Named != nil) != (s.Source == catalog.SourceNamed) {
			t.Errorf("tool %q: a way to read the named subjects exactly for source named", tool.Name)
		}
		// A creation that makes an entity says of which domain, so that a
		// rule for the domain can select it.
		if s.Source == catalog.SourceCreated && (tool.Kind == catalog.KindHelper || tool.Kind == catalog.KindScene || tool.Kind == catalog.KindScript ||
			tool.Kind == catalog.KindAutomation) {
			if s.Creates == "" || s.Creates+"_create" != tool.Name {
				t.Errorf("tool %q creates a helper but declares the domain %q", tool.Name, s.Creates)
			}
		} else if s.Creates != "" {
			t.Errorf("tool %q declares a created domain %q but creates no entity", tool.Name, s.Creates)
		}

		// A call that sets what a selector reads is decided as it would
		// leave its subject, so it must say so. An entity's area and an
		// area's floor are declared with Places; labels no tool may set.
		var schema struct {
			Properties map[string]json.RawMessage `json:"properties"`
		}
		if err := json.Unmarshal(tool.InputSchema, &schema); err != nil {
			t.Fatalf("tool %q: input schema: %v", tool.Name, err)
		}
		_, area := schema.Properties["area_id"]
		_, floor := schema.Properties["floor_id"]
		places := floor || area && s.Of == rules.TargetEntity
		if tool.Tier != catalog.R0 && places != (s.Places != nil) {
			t.Errorf("tool %q sets an area or a floor %v, but declares a placement %v", tool.Name, places, s.Places != nil)
		}
		if _, labels := schema.Properties["labels"]; labels && tool.Tier != catalog.R0 {
			t.Errorf("tool %q sets labels, which a rule selects on; no tool may", tool.Name)
		}
	}
}

func TestAPlacementIsWhatTheCallSets(t *testing.T) {
	t.Parallel()
	tools := map[string]catalog.Tool{}
	for _, tool := range catalog.All() {
		tools[tool.Name] = tool
	}
	cases := []struct {
		tool, args  string
		area, floor *string
	}{
		{"entity_update", `{"entity_id":"light.a","area_id":"hallway"}`, ptr("hallway"), nil},
		{"entity_update", `{"entity_id":"light.a","area_id":null}`, ptr(""), nil},
		{"entity_update", `{"entity_id":"light.a","name":"A"}`, nil, nil},
		{"area_update", `{"area_id":"hallway","floor_id":"ground"}`, nil, ptr("ground")},
		{"area_update", `{"area_id":"hallway","floor_id":null}`, nil, ptr("")},
		{"area_update", `{"area_id":"hallway","name":"Hall"}`, nil, nil},
		{"area_create", `{"name":"Hall","floor_id":"ground"}`, nil, ptr("ground")},
	}
	for _, tc := range cases {
		p, err := tools[tc.tool].Subjects.Places(json.RawMessage(tc.args))
		if err != nil || !same(p.Area, tc.area) || !same(p.Floor, tc.floor) {
			t.Errorf("%s %s: placement %v %v (%v), want %v %v", tc.tool, tc.args, p.Area, p.Floor, err, tc.area, tc.floor)
		}
	}
}

func ptr(s string) *string { return &s }

func same(a, b *string) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }

// namedCase is one call of a tool whose arguments name its subjects.
func namedCase(tool catalog.Tool) (valid, invalid string, want []string) {
	switch tool.Subjects.Of {
	case rules.TargetArea:
		return `{"area_id":"living_room","name":"Living room"}`, `{"area_id":"Living Room"}`, []string{"living_room"}
	case rules.TargetLabel:
		return `{"label_id":"garden","name":"Garden"}`, `{"label_id":"Garden!"}`, []string{"garden"}
	case rules.TargetDashboard:
		// The default dashboard, url_path null, is never named.
		return `{"url_path":"airlock-kitchen"}`, `{"url_path":null}`, []string{"airlock-kitchen"}
	case rules.TargetApp:
		// The word that names the App that asks is no slug here.
		return `{"app":"core_samba"}`, `{"app":"self"}`, []string{"core_samba"}
	default:
	}
	if strings.HasPrefix(tool.Name, "script_") && tool.Tier != catalog.R1 {
		return `{"entity_id":"script.kitchen","name":"Kitchen"}`, `{"entity_id":"light.kitchen","name":"Kitchen"}`, []string{"script.kitchen"}
	}
	if strings.HasPrefix(tool.Name, "automation_") && tool.Tier != catalog.R1 {
		return `{"entity_id":"automation.kitchen","name":"Kitchen"}`, `{"entity_id":"light.kitchen","name":"Kitchen"}`, []string{"automation.kitchen"}
	}
	if strings.HasPrefix(tool.Name, "scene_") && tool.Tier != catalog.R1 {
		return `{"entity_id":"scene.kitchen","name":"Kitchen"}`, `{"entity_id":"light.kitchen","name":"Kitchen"}`, []string{"scene.kitchen"}
	}
	if tool.Name == "history_read" {
		return `{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T09:00:00Z","entity_ids":["sensor.a","sensor.b"]}`,
			`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T09:00:00Z","entity_ids":["Sensor.A"]}`, []string{"sensor.a", "sensor.b"}
	}
	if tool.Name == "statistics_read" {
		return `{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T09:00:00Z","period":"hour","statistic_ids":["sensor.a"]}`,
			`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T09:00:00Z","period":"hour","statistic_ids":["sensor:a"]}`, []string{"sensor.a"}
	}
	if tool.Name == "external_statistics_read" {
		return `{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T09:00:00Z","period":"hour","statistic_ids":["tibber:energy_home","opower:elec"]}`,
			`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T09:00:00Z","period":"hour","statistic_ids":["sensor.a"]}`, []string{"tibber:energy_home", "opower:elec"}
	}
	if tool.Name == "statistics_summary" {
		return `{"start_time":"2026-11-12T08:00:00Z","statistic_id":"sensor.a"}`,
			`{"start_time":"2026-11-12T08:00:00Z","statistic_id":"sensor:a"}`, []string{"sensor.a"}
	}
	if tool.Name == "external_statistics_summary" {
		return `{"start_time":"2026-11-12T08:00:00Z","statistic_id":"tibber:energy_home"}`,
			`{"start_time":"2026-11-12T08:00:00Z","statistic_id":"sensor.a"}`, []string{"tibber:energy_home"}
	}
	if tool.Name == "update_install" {
		return `{"entity_id":"` + sambaUpdate + `"}`, `{"entity_id":"switch.samba"}`, []string{sambaUpdate}
	}
	if tool.Name == "entity_update" {
		return `{"entity_id":"lock.front_door","name":"Front"}`, `{"entity_id":"front_door"}`, []string{"lock.front_door"}
	}
	if c, ok := controlCases[tool.Name]; ok {
		entity, other := c.domain+".kitchen", "lock.front_door"
		if c.domain == "lock" {
			other = "alarm_control_panel.front_door"
		}
		return c.args(entity), c.args(other), []string{entity}
	}
	domain := tool.Name
	for _, suffix := range []string{"_turn_on", "_turn_off", "_update", "_delete"} {
		domain = strings.TrimSuffix(domain, suffix)
	}
	entity := domain + ".kitchen"
	// A tool bound to one domain refuses an entity of another.
	return `{"entity_id":"` + entity + `"}`, `{"entity_id":"lock.front_door"}`, []string{entity}
}

func TestNamedSubjectsAreWhatTheToolActsOn(t *testing.T) {
	t.Parallel()
	named := 0
	for _, tool := range catalog.All() {
		if tool.Subjects.Source != catalog.SourceNamed {
			continue
		}
		named++
		valid, invalid, want := namedCase(tool)

		got, err := tool.Subjects.Named(json.RawMessage(valid))
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("tool %q: named subjects of %s are %v (%v), want %v", tool.Name, valid, got, err, want)
		}
		facts := celsius
		if tool.Reads == catalog.Update {
			facts = sambaFacts()
		}
		if tool.Act != nil {
			action, err := tool.Act(json.RawMessage(valid), facts)
			if err != nil || !slices.Equal(action.Entities, got) {
				t.Errorf("tool %q: it acts on %v (%v), but declares the subjects %v", tool.Name, action.Entities, err, got)
			}
		}

		// What the declaration refuses, the tool refuses too, before it
		// asks Home Assistant anything.
		if got, err := tool.Subjects.Named(json.RawMessage(invalid)); err == nil {
			t.Errorf("tool %q: named subjects of %s are %v, want a refusal", tool.Name, invalid, got)
		}
		core := &fakeCore{}
		switch {
		case tool.Act != nil:
			if _, err := tool.Act(json.RawMessage(invalid), facts); err == nil {
				t.Errorf("tool %q acts on %s", tool.Name, invalid)
			}
		case tool.Plan != nil:
			if _, err := tool.Plan(context.Background(), core, json.RawMessage(invalid)); err == nil || len(core.commands) != 0 {
				t.Errorf("tool %q plans %s (%v) or asks Home Assistant first: %v", tool.Name, invalid, err, core.commands)
			}
		case tool.Tier == catalog.R0:
			if _, err := tool.Handler(context.Background(), core, json.RawMessage(invalid)); err == nil || len(core.commands) != 0 {
				t.Errorf("tool %q reads %s (%v) or asks Home Assistant first: %v", tool.Name, invalid, err, core.commands)
			}
		default:
			t.Errorf("tool %q names subjects but neither acts nor plans", tool.Name)
		}
	}
	// The seventy-eight control tools, sixteen helper updates and deletions, the
	// area, label and entity updates, scene_get, scene_update, script_get,
	// script_update, automation_get, automation_update, and the deletions
	// of a scene, a script and an automation, and dashboard_get,
	// dashboard_update, dashboard_save and dashboard_delete, the three
	// App actions and update_install, history_read, statistics_read,
	// external_statistics_read, the two summaries, and app_log_read.
	if named != 144 {
		t.Errorf("%d tools name their subjects, want 144", named)
	}
}
