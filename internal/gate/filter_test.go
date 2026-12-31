// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// hiding adds to defaultRules a rule that denies the local profile to read
// what the selector selects.
func hiding(subject rules.Selector) []rules.Rule {
	return append(defaultRules(), rules.Rule{
		ID: "hide", Enabled: true, Clients: localOnly, Subject: subject,
		Classes: []rules.Class{rules.Read}, Effect: rules.Deny,
	})
}

// callList calls a listed read and returns the ids of its items, and the
// output's data.
func (f fixture) callList(t *testing.T, tool, args, items, id string) (ids []string, data map[string]json.RawMessage) {
	t.Helper()
	out := f.call(t, localClient, tool, args)
	var wrapped struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(out.Output, &wrapped); err != nil || wrapped.Data == nil {
		t.Fatalf("%s: no data in the output: %s (%s)", tool, out.Output, out.Message)
	}
	var list []map[string]any
	if err := json.Unmarshal(wrapped.Data[items], &list); err != nil {
		t.Fatalf("%s: %s is not a list: %s", tool, items, wrapped.Data[items])
	}
	ids = make([]string, 0, len(list))
	for _, item := range list {
		s, _ := item[id].(string)
		ids = append(ids, s)
	}
	return ids, wrapped.Data
}

func TestDeniedSubjectIsAbsentFromEveryList(t *testing.T) {
	t.Parallel()
	cases := []struct {
		tool, items, id, denied string
		subject                 rules.Selector
	}{
		{"entities_list", "entities", "entity_id", "light.cellar", rules.Selector{Areas: []string{"cellar"}}},
		{"entities_list", "entities", "entity_id", "light.kitchen", rules.Selector{Entities: []string{"light.kitchen"}}},
		{"area_list", "areas", "area_id", "cellar", rules.Selector{Areas: []string{"cellar"}}},
		{"floor_list", "floors", "floor_id", "basement", rules.Selector{Floors: []string{"basement"}}},
		{"label_list", "labels", "label_id", "other", rules.Selector{Labels: []string{"other"}}},
		{"input_boolean_list", "helpers", "entity_id", "input_boolean.night", rules.Selector{Domains: []string{"input_boolean"}}},
	}
	for _, tc := range cases {
		run := func(set []rules.Rule) []string {
			f := newFixture(t, set)
			f.home.labels["input_boolean.night"] = []string{}
			f.home.toggles = map[string]string{"night": "night-1"}
			ids, _ := f.callList(t, tc.tool, `{}`, tc.items, tc.id)
			return ids
		}
		// The control: without the rule, the subject is listed.
		if all := run(defaultRules()); !slices.Contains(all, tc.denied) {
			t.Fatalf("%s without the rule = %v, want %s", tc.tool, all, tc.denied)
		}
		if got := run(hiding(tc.subject)); slices.Contains(got, tc.denied) {
			t.Errorf("%s with %s denied = %v", tc.tool, tc.denied, got)
		}
	}
}

func TestDeniedStateReadsLikeAMissingOne(t *testing.T) {
	t.Parallel()
	f := newFixture(t, hiding(rules.Selector{Entities: []string{"light.cellar"}}))
	ids, data := f.callList(t, "states_get", `{"entity_ids":["light.kitchen","light.cellar","light.gone"]}`, "states", "entity_id")
	if !slices.Equal(ids, []string{"light.kitchen"}) {
		t.Errorf("states = %v, want only light.kitchen", ids)
	}
	if got := string(data["missing"]); got != `["light.cellar","light.gone"]` {
		t.Errorf("missing = %s, want the denied and the unknown entity alike", got)
	}
	// Nothing missing is an empty list, as the tool returns it, not null.
	if _, data := f.callList(t, "states_get", `{"entity_ids":["light.kitchen"]}`, "states", "entity_id"); string(data["missing"]) != `[]` {
		t.Errorf("missing with nothing missing = %s, want []", data["missing"])
	}
}

func TestLimitIsAppliedAfterTheFilter(t *testing.T) {
	t.Parallel()
	// The registry lists light.cellar first; four entities are left once it
	// is denied.
	f := newFixture(t, hiding(rules.Selector{Entities: []string{"light.cellar"}}))
	ids, data := f.callList(t, "entities_list", `{"limit":4}`, "entities", "entity_id")
	if len(ids) != 4 || slices.Contains(ids, "light.cellar") || string(data["truncated"]) != "false" {
		t.Errorf("limit 4 = %v, truncated %s; want the four allowed entities, not truncated", ids, data["truncated"])
	}
	ids, data = f.callList(t, "entities_list", `{"limit":3}`, "entities", "entity_id")
	if len(ids) != 3 || string(data["truncated"]) != "true" {
		t.Errorf("limit 3 = %v, truncated %s; want three, truncated", ids, data["truncated"])
	}
	ids, _ = f.callList(t, "entities_list", `{}`, "entities", "entity_id")
	if len(ids) != 4 {
		t.Errorf("no limit = %v, want the four allowed entities", ids)
	}
}

// shaped is a listed read that returns what it is given.
func shaped(result string) catalog.Tool {
	return catalog.Tool{
		Name: "shaped", Tier: catalog.R0, Class: rules.Read,
		Subjects: catalog.Subjects{Source: catalog.SourceListed, Of: rules.TargetEntity},
		Result:   catalog.Shape{Items: "entities", ID: "entity_id"},
		Handler: func(context.Context, catalog.Core, json.RawMessage) (json.RawMessage, error) {
			return json.RawMessage(result), nil
		},
	}
}

func TestResultOutsideItsShapeIsWithheld(t *testing.T) {
	t.Parallel()
	// The control: the same tool, in its shape, returns its list.
	f := newFixture(t, defaultRules(), shaped(`{"entities":[{"entity_id":"light.kitchen"}]}`))
	if ids, _ := f.callList(t, "shaped", `{}`, "entities", "entity_id"); !slices.Equal(ids, []string{"light.kitchen"}) {
		t.Fatalf("a result in its shape = %v", ids)
	}
	f = newFixture(t, defaultRules(), shaped(`{"entities":[],"also":[{"entity_id":"light.cellar"}]}`))
	out := f.call(t, localClient, "shaped", `{}`)
	if out.Output != nil || !strings.Contains(out.Message, "shape") {
		t.Errorf("a result outside its shape = %s (%s), want it withheld", out.Output, out.Message)
	}
	r := f.records(t)
	if last := r[len(r)-1]; last["decision"] != "shape_mismatch" || strings.Contains(last["result"].(string), "light.cellar") {
		t.Errorf("record = %v", last)
	}
}

func TestOmissionsAreCountedInTheAuditRecord(t *testing.T) {
	t.Parallel()
	f := newFixture(t, hiding(rules.Selector{Areas: []string{"cellar"}}))
	f.callList(t, "entities_list", `{}`, "entities", "entity_id")
	r := f.records(t)
	last := r[len(r)-1]
	if last["omitted"] != float64(1) || last["decision"] != "filtered" {
		t.Errorf("record = %v, want one omitted and the decision filtered", last)
	}
	if got, _ := json.Marshal(last["rules"]); string(got) != `["hide","read-everything"]` {
		t.Errorf("deciding rules = %s", got)
	}
	if raw, _ := json.Marshal(last); strings.Contains(string(raw), "light.cellar") {
		t.Errorf("the record names the omitted entity: %s", raw)
	}

	// The control: nothing denied, nothing counted.
	f = newFixture(t, defaultRules())
	f.callList(t, "entities_list", `{}`, "entities", "entity_id")
	r = f.records(t)
	if last := r[len(r)-1]; last["omitted"] != nil || last["decision"] != "allow" {
		t.Errorf("record without a denial = %v", last)
	}
}

func TestHelperWithoutEntityNeedsAnUnfilteredRead(t *testing.T) {
	t.Parallel()
	run := func(set []rules.Rule) []string {
		f := newFixture(t, set)
		f.home.labels["input_boolean.night"] = []string{}
		f.home.toggles = map[string]string{"night": "night-1", "orphan": ""}
		ids, _ := f.callList(t, "input_boolean_list", `{}`, "helpers", "entity_id")
		return ids
	}
	if got := run(defaultRules()); !slices.Equal(got, []string{"input_boolean.night", ""}) {
		t.Fatalf("with nothing denied = %q, want the helper with and the one without an entity", got)
	}
	// A denial of anything else leaves the helper without an entity out:
	// no rule can tell whether it is denied.
	if got := run(hiding(rules.Selector{Areas: []string{"cellar"}})); !slices.Equal(got, []string{"input_boolean.night"}) {
		t.Errorf("with the cellar denied = %q, want only the helper with an entity", got)
	}
}

func TestLogbookRunsOnlyWhereNothingIsLeftOut(t *testing.T) {
	t.Parallel()
	args := `{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-13T08:00:00Z"}`
	f := newFixture(t, defaultRules())
	if out := f.call(t, localClient, "logbook_events", args); out.Output == nil {
		t.Fatalf("logbook with nothing denied: %s", out.Message)
	}
	if r := f.records(t); fmt.Sprint(r[len(r)-1]["rules"]) != "[read-everything]" {
		t.Errorf("the allowed logbook read does not name the rule that allowed it: %v", r[len(r)-1])
	}
	f = newFixture(t, hiding(rules.Selector{Areas: []string{"cellar"}}))
	if out := f.call(t, localClient, "logbook_events", args); out.Output != nil {
		t.Errorf("logbook with the cellar denied returned %s", out.Output)
	}
	if slices.Contains(f.home.commands, "logbook/get_events") {
		t.Error("the logbook was read although its list could not be filtered")
	}
}

func TestListIsWithheldWhenTheRegistriesCannotBeRead(t *testing.T) {
	t.Parallel()
	f := newFixture(t, defaultRules())
	if ids, _ := f.callList(t, "entities_list", `{}`, "entities", "entity_id"); len(ids) == 0 {
		t.Fatal("the control returned no entities")
	}
	f.home.failing["config/device_registry/list"] = true
	out := f.call(t, localClient, "entities_list", `{}`)
	if out.Output != nil {
		t.Errorf("a list whose subjects could not be read was returned: %s", out.Output)
	}
	r := f.records(t)
	if last := r[len(r)-1]; last["decision"] != "unresolved" {
		t.Errorf("record = %v", last)
	}
}

// The tool and the gate read the limit from the same arguments: Go decodes
// a key into a field whatever its case, so a second spelling would let the
// tool check one bound and the gate cut at another.
func TestLimitSpelledTwiceIsRefused(t *testing.T) {
	t.Parallel()
	f := newFixture(t, defaultRules())
	if ids, _ := f.callList(t, "entities_list", `{"limit":3}`, "entities", "entity_id"); len(ids) != 3 {
		t.Fatalf("the control returned %v", ids)
	}
	for _, args := range []string{`{"limit":5000,"Limit":2}`, `{"LIMIT":5000}`} {
		if out := f.call(t, localClient, "entities_list", args); out.Output != nil {
			t.Errorf("%s returned %s", args, out.Output)
		}
	}
}

// An entity the registry listed and no longer answers for was removed in
// between. Decided as an entity without an entry, it would escape every
// rule over its labels, device or area; it is left out instead.
func TestListedRegistryEntityThatVanishedIsLeftOut(t *testing.T) {
	t.Parallel()
	set := hiding(rules.Selector{Labels: []string{"other"}})
	f := newFixture(t, set)
	if ids, _ := f.callList(t, "entities_list", `{}`, "entities", "entity_id"); slices.Contains(ids, "light.cellar") {
		t.Fatalf("the control lists light.cellar: %v", ids)
	}
	f = newFixture(t, set)
	f.home.vanished = map[string]bool{"light.cellar": true}
	if ids, _ := f.callList(t, "entities_list", `{}`, "entities", "entity_id"); slices.Contains(ids, "light.cellar") {
		t.Errorf("a vanished entity carrying a denied label is listed: %v", ids)
	}
}

// An entity whose area or device the registries do not hold cannot be decided
// by a rule over where it lies. A list leaves it out and counts why; the
// others stay. states_get names it with the missing ones, and a call that
// names it is refused. A lock on such a device takes nothing out of a list
// but itself: what it guards decides no read.
func TestAnEntityThatCannotBePlacedIsLeftOutOfAList(t *testing.T) {
	t.Parallel()
	for _, broken := range []func(h *home){
		func(h *home) { h.place = map[string]string{"light.cellar": "gone"} },
		func(h *home) { h.device = map[string]string{"light.cellar": "gone"} },
	} {
		f := newFixture(t, defaultRules())
		all, _ := f.callList(t, "entities_list", `{}`, "entities", "entity_id")
		broken(f.home)
		ids, _ := f.callList(t, "entities_list", `{}`, "entities", "entity_id")
		if len(ids) != len(all)-1 || slices.Contains(ids, "light.cellar") {
			t.Errorf("listed %v of %v", ids, all)
		}
		if last := lastRecord(t, &f); fmt.Sprint(last["omitted_by"]) != "map[unplaced:1]" || last["decision"] != "filtered" {
			t.Errorf("record = %v", last)
		}
		if _, data := f.callList(t, "states_get", `{"entity_ids":["light.cellar"]}`, "states", "entity_id"); string(data["missing"]) != `["light.cellar"]` {
			t.Errorf("missing = %s", data["missing"])
		}
		out := f.call(t, localClient, "light_turn_on", `{"entity_id":"light.cellar"}`)
		if last := lastRecord(t, &f); out.Output != nil || last["decision"] != "unresolved" {
			t.Errorf("a call that names it: %s, record %v", out.Output, last)
		}
	}
	f := newFixture(t, defaultRules())
	f.home.labels["lock.shed"], f.home.labels["switch.lamp"] = []string{}, []string{}
	f.home.device = map[string]string{"lock.shed": "gone"}
	if ids, _ := f.callList(t, "entities_list", `{}`, "entities", "entity_id"); !slices.Contains(ids, "switch.lamp") || slices.Contains(ids, "lock.shed") {
		t.Errorf("beside a lock on an unknown device: %v", ids)
	}
	out := f.call(t, localClient, "switch_turn_on", `{"entity_id":"switch.lamp"}`)
	if last := lastRecord(t, &f); out.Output != nil || last["decision"] != "unresolved" {
		t.Errorf("a switch whose guard cannot be told: %s, record %v", out.Output, last)
	}
}

// listArgs are arguments a listed read accepts; a tool not named takes {}.
var listArgs = map[string]string{
	"states_get": `{"entity_ids":["light.kitchen"]}`,
}

// filteredLists are the names of the catalogue's listed reads filtered
// item by item.
func filteredLists(t *testing.T) []string {
	t.Helper()
	var out []string
	tools := catalog.All()
	for i := range tools {
		if tools[i].Subjects.Source == catalog.SourceListed && !tools[i].Result.Whole {
			out = append(out, tools[i].Name)
		}
	}
	if len(out) == 0 {
		t.Fatal("the catalogue has no filtered list")
	}
	return out
}

func argsOf(tool string) string {
	if a, ok := listArgs[tool]; ok {
		return a
	}
	return `{}`
}

// assertRefusedUnread checks that the last call was refused because no
// rule allows it, and that nothing was read from Home Assistant.
func assertRefusedUnread(t *testing.T, f fixture, tool string, out gate.Outcome) {
	t.Helper()
	if out.Output != nil || out.Message != "the owner's rules do not allow this call" {
		t.Errorf("%s: output %s (%q), want none and the usual sentence", tool, out.Output, out.Message)
	}
	r := f.records(t)
	last := r[len(r)-1]
	if last["decision"] != "deny" || last["result"] != "refused: no rule allows it" || last["omitted"] != nil {
		t.Errorf("%s: record = %v, want deny, refused: no rule allows it, nothing omitted", tool, last)
	}
	if len(f.home.commands) != 0 {
		t.Errorf("%s: Home Assistant was read: %v", tool, f.home.commands)
	}
}

func TestListWithoutARuleAllowingReadIsRefused(t *testing.T) {
	t.Parallel()
	for _, tool := range filteredLists(t) {
		f := newFixture(t, nil)
		assertRefusedUnread(t, f, tool, f.call(t, localClient, tool, argsOf(tool)))
	}
}

func TestListIsRefusedWhenNoAllowApplies(t *testing.T) {
	t.Parallel()
	allow := rules.Rule{
		ID: "read", Enabled: true, Subject: rules.Selector{All: true},
		Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
	}
	otherClient := allow
	otherClient.Clients = rules.Clients{Client: rules.Names{"client-b"}}
	otherProfile := allow
	otherProfile.Clients = rules.Clients{Profile: rules.Names{rules.ProfileRemote}}
	off := allow
	off.Enabled = false
	closed := allow
	closed.Effect = rules.Deny
	cases := []struct {
		name string
		rule rules.Rule
	}{
		{"an allow for another client", otherClient},
		{"an allow for another profile", otherProfile},
		{"a disabled allow", off},
		{"a deny only", closed},
	}
	for _, tc := range cases {
		f := newFixture(t, []rules.Rule{tc.rule})
		assertRefusedUnread(t, f, tc.name, f.call(t, localClient, "entities_list", `{}`))
	}
	// The control: the same allow, for the caller, lets the list run.
	f := newFixture(t, []rules.Rule{allow})
	if out := f.call(t, localClient, "entities_list", `{}`); out.Output == nil {
		t.Errorf("entities_list with an allow for all: %s", out.Message)
	}
}

func TestListWithANarrowAllowIsFilteredNotRefused(t *testing.T) {
	t.Parallel()
	kitchen := rules.Rule{
		ID: "kitchen", Enabled: true, Clients: localOnly, Subject: rules.Selector{Areas: []string{"kitchen"}},
		Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
	}
	f := newFixture(t, []rules.Rule{kitchen})
	if ids, _ := f.callList(t, "entities_list", `{}`, "entities", "entity_id"); !slices.Equal(ids, []string{"light.kitchen"}) {
		t.Errorf("entities with the kitchen allowed = %v, want only light.kitchen", ids)
	}
	r := f.records(t)
	if last := r[len(r)-1]; last["decision"] != "filtered" || last["omitted"] == nil || last["omitted"].(float64) < 1 {
		t.Errorf("record = %v, want filtered with something omitted", last)
	}

	// An allow and a deny for all: the list runs and comes back empty.
	closed := rules.Rule{
		ID: "closed", Enabled: true, Clients: localOnly, Subject: rules.Selector{All: true},
		Classes: []rules.Class{rules.Read}, Effect: rules.Deny,
	}
	f = newFixture(t, []rules.Rule{kitchen, closed})
	if ids, _ := f.callList(t, "entities_list", `{}`, "entities", "entity_id"); len(ids) != 0 {
		t.Errorf("entities with everything denied = %v, want none", ids)
	}
	r = f.records(t)
	if last := r[len(r)-1]; last["decision"] != "filtered" || fmt.Sprint(last["rules"]) != "[closed]" {
		t.Errorf("record = %v, want filtered and decided by closed", last)
	}

	// The logbook cannot be filtered: a narrow allow does not open it.
	f = newFixture(t, []rules.Rule{kitchen})
	if out := f.call(t, localClient, "logbook_events", `{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-13T08:00:00Z"}`); out.Output != nil {
		t.Errorf("logbook with only the kitchen allowed returned %s", out.Output)
	}
	if slices.Contains(f.home.commands, "logbook/get_events") {
		t.Error("the logbook was read although its list could not be filtered")
	}
}
