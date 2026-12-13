// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// shownWritten is an item as api/v1/written lists it, with what the tests
// read of it.
type shownWritten struct {
	Kind         string   `json:"kind"`
	Object       string   `json:"object"`
	Key          string   `json:"key"`
	Change       string   `json:"change"`
	Client       string   `json:"client"`
	State        string   `json:"state"`
	Decision     string   `json:"decision"`
	Place        string   `json:"place"`
	Reason       string   `json:"reason"`
	Rules        []string `json:"rules"`
	ChangedSince bool     `json:"changed_since"`
	Creation     bool     `json:"creation"`
	Entities     []struct {
		ID    string   `json:"id"`
		Use   string   `json:"use"`
		Rules []string `json:"rules"`
	} `json:"entities"`
	View *struct {
		Rows []struct {
			Field   string `json:"field"`
			Changed bool   `json:"changed"`
		} `json:"rows"`
	} `json:"view"`
}

// written reads what ha-airlock wrote that acts, as the page lists it.
func (r *running) written(t *testing.T) []shownWritten {
	t.Helper()
	var out struct {
		RulesHash string         `json:"rules_hash"`
		Written   []shownWritten `json:"items"`
	}
	r.listed(t, "/api/v1/written", &out)
	if out.RulesHash == "" {
		t.Fatal("api/v1/written names no rule set")
	}
	r.entityKeysAsThePageReadsThem(t)
	return out.Written
}

// entityKeysAsThePageReadsThem asserts that every entity of the listing
// carries its fields under the names the page reads (web/src/api.ts):
// encoding/json matches names regardless of case, so decoding into
// shownWritten alone would accept "ID" for "id", which the page does not.
func (r *running) entityKeysAsThePageReadsThem(t *testing.T) {
	t.Helper()
	var raw struct {
		Written []struct {
			Entities []map[string]json.RawMessage `json:"entities"`
		} `json:"items"`
	}
	r.listed(t, "/api/v1/written", &raw)
	read := []string{"id", "name", "rules", "use"}
	for _, item := range raw.Written {
		for _, e := range item.Entities {
			if _, ok := e["id"]; !ok {
				t.Fatalf("api/v1/written: an entity without \"id\": %v", slices.Sorted(maps.Keys(e)))
			}
			for k := range e {
				if !slices.Contains(read, k) {
					t.Fatalf("api/v1/written: an entity field %q the page does not read", k)
				}
			}
		}
	}
}

// oneWritten reads the listing and asserts it holds exactly one item.
func (r *running) oneWritten(t *testing.T) shownWritten {
	t.Helper()
	items := r.written(t)
	if len(items) != 1 {
		t.Fatalf("api/v1/written lists %d items, want 1: %+v", len(items), items)
	}
	return items[0]
}

// writeServed makes a change the served way: the call parks, the
// administrator approves it on the page, the call is repeated. It returns
// the result of the repetition.
func (r *running) writeServed(t *testing.T, accessToken, tool string, args any) (text string, isError bool) {
	t.Helper()
	if text, _ := r.callToolWith(t, accessToken, tool, args); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("%s before the approval: %s", tool, text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 {
		t.Fatalf("%s: %d calls wait", tool, len(waiting))
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	return r.callToolWith(t, accessToken, tool, args)
}

// newestChange is the id of the newest change in the journal.
func (r *running) newestChange(t *testing.T) string {
	t.Helper()
	journal := r.journal(t)
	if len(journal) == 0 {
		t.Fatal("the journal is empty")
	}
	return journal[len(journal)-1].ID
}

// allowedAutomation is the stored automation of the tests below: what it
// names, the rules of automationRules open, each entity in one place.
func allowedAutomation(t *testing.T) string {
	t.Helper()
	return automationConfig(t, []any{lightOn("light.hidden")}, []any{turnOn("light.allowed")})
}

// writtenAutomation starts the automation server and renames the stored
// automation the served way, so that one change stands.
func writtenAutomation(t *testing.T) (r *running, accessToken string) {
	t.Helper()
	r, accessToken = startAutomationServer(t, map[string]string{automationKey: allowedAutomation(t)}, nil)
	if text, isError := r.writeServed(t, accessToken, "automation_update", map[string]any{"entity_id": "automation.evening", "name": "Late"}); isError {
		t.Fatalf("the served write failed: %s", text)
	}
	return r, accessToken
}

// uses lists an allowed item's entities as "id use rules".
func uses(item shownWritten) []string {
	out := make([]string, 0, len(item.Entities))
	for _, e := range item.Entities {
		out = append(out, e.ID+" "+e.Use+" "+strings.Join(e.Rules, ","))
	}
	slices.Sort(out)
	return out
}

// ADR 0008, the page: an automation written the served way is listed
// allowed, with its entities and the rules that allowed each (the
// control); once the rule that allowed its target is replaced by a deny,
// the same listing flags it with that rule and the target's place. The
// automation is still in Home Assistant: the flag changes nothing.
func TestServedWrittenAutomationIsFlaggedOnceARuleDeniesItsTarget(t *testing.T) {
	t.Parallel()
	r, accessToken := startAutomationServer(t, map[string]string{automationKey: allowedAutomation(t)}, nil)
	if items := r.written(t); len(items) != 0 {
		t.Fatalf("before any write the page lists %+v", items)
	}
	if text, isError := r.writeServed(t, accessToken, "automation_update", map[string]any{"entity_id": "automation.evening", "name": "Late"}); isError {
		t.Fatalf("the served write failed: %s", text)
	}
	item := r.oneWritten(t)
	want := []string{"light.allowed control control-airlock", "light.hidden read read-airlock"}
	if item.State != "allowed" || !slices.Equal(uses(item), want) || item.Kind != "automation" || item.Object != "automation.evening" ||
		item.Key != automationKey || item.Change != r.newestChange(t) || item.Client != testClientID || item.ChangedSince || item.Creation {
		t.Fatalf("after the write: %+v, entities %v, want allowed with %v", item, uses(item), want)
	}

	denyAllowed := `{"id":"deny-allowed","name":"Deny allowed","enabled":true,"clients":{},` +
		`"subject":{"entities":["light.allowed"]},"except":{},"classes":["control"],"effect":"deny"}`
	r.setRules(t, append(slices.Clone(automationRules), denyAllowed)...)
	item = r.oneWritten(t)
	if item.State != "flagged" || item.Decision != "deny" || !slices.Contains(item.Rules, "deny-allowed") ||
		item.Place != "actions[0].target.entity_id" || len(item.Entities) != 0 {
		t.Fatalf("after the deny: %+v, want flagged by deny-allowed at actions[0].target.entity_id", item)
	}
	if _, ok := r.storedAutomations()[automationKey]; !ok {
		t.Fatal("the flagged automation is gone from Home Assistant")
	}
}

// The object's own decision flags as well: a client that may no longer
// configure the automation has it flagged, though what it names is
// allowed.
func TestServedWrittenAutomationIsFlaggedOnceItsClientMayNotConfigureIt(t *testing.T) {
	t.Parallel()
	r, _ := writtenAutomation(t)
	denyConfigure := `{"id":"deny-configure","name":"Deny configure","enabled":true,"clients":{},` +
		`"subject":{"entities":["automation.evening"]},"except":{},"classes":["configure:automation"],"effect":"deny"}`
	r.setRules(t, append(slices.Clone(automationRules), denyConfigure)...)
	item := r.oneWritten(t)
	if item.State != "flagged" || item.Decision != "deny" || !slices.Contains(item.Rules, "deny-configure") || item.Place != "" {
		t.Fatalf("%+v, want flagged by deny-configure on the object itself", item)
	}
}

// actingCase is one kind that acts, as the tests below write it: the
// server, the update that renames its stored object to Late, and states
// named Late that hold one reason each to refuse it.
type actingCase struct {
	start  func(t *testing.T) (*running, string)
	tool   string
	entity string
	// rename is the update's arguments where they are not entity_id and
	// name.
	rename  map[string]any
	put     func(r *running, state string)
	reasons map[string]actingReason
}

type actingReason struct {
	state, decision string
}

func actingCases(t *testing.T) map[catalog.Kind]actingCase {
	t.Helper()
	// A lock is never named, also where it is only read.
	lock := map[string]any{"trigger": "state", "entity_id": "lock.x", "to": "unlocked"}
	template := map[string]any{"action": "light.turn_on", "target": map[string]any{"entity_id": "light.allowed"}, "data": map[string]any{"brightness": "{{ 1 }}"}}
	script := func(steps ...map[string]any) string {
		out, err := json.Marshal(map[string]any{"alias": "Late", "sequence": steps})
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	automation := func(triggers, actions []any) string {
		return strings.Replace(automationConfig(t, triggers, actions), `"alias":"Evening"`, `"alias":"Late"`, 1)
	}
	scene := func(entities string) string { return `{"id":"s1","name":"Late","entities":` + entities + `}` }
	return map[catalog.Kind]actingCase{
		catalog.KindScene: {
			start: func(t *testing.T) (*running, string) {
				t.Helper()
				r, accessToken := startSceneServer(t, map[string]string{"s1": `{"id":"s1","name":"Evening","entities":{"light.allowed":"on"}}`}, nil)
				entities := sceneEntities("null")
				entities["scene.evening"], entities["light.nowhere"] = storedSceneEntry, "null"
				listed := make([]string, 0, len(entities))
				for id, e := range entities {
					listed = append(listed, `"`+id+`":`+e)
				}
				r.home.Mu.Lock()
				r.home.CoreResults["config/entity_registry/get_entries"] = "{" + strings.Join(listed, ",") + "}"
				r.home.Mu.Unlock()
				return r, accessToken
			},
			tool: "scene_update", entity: "scene.evening",
			put: func(r *running, state string) { r.putScene("s1", state) },
			reasons: map[string]actingReason{
				"denied target":  {scene(`{"light.denied":"on"}`), "deny"},
				"lock minimum":   {scene(`{"lock.x":"locked"}`), "lock_minimum"},
				"unknown entity": {scene(`{"light.nowhere":"on"}`), "unknown_entity"},
				"template":       {scene(`{"light.allowed":{"state":"{{ 1 }}"}}`), "content_refused"},
			},
		},
		catalog.KindScript: {
			start: func(t *testing.T) (*running, string) {
				t.Helper()
				return startScriptServer(t, map[string]string{"evening": scriptConfig(t, turnOn("light.allowed"))}, nil)
			},
			tool: "script_update", entity: "script.evening",
			put: func(r *running, state string) { r.putScript("evening", state) },
			reasons: map[string]actingReason{
				"denied target":         {script(turnOn("light.denied")), "deny"},
				"read-denied condition": {script(stateIs("light.denied", "on")), "deny"},
				"lock minimum":          {script(stateIs("lock.x", "unlocked")), "lock_minimum"},
				"unknown entity":        {script(turnOn("light.nowhere")), "unknown_entity"},
				"template":              {script(template), "content_refused"},
			},
		},
		catalog.KindDashboard: {
			start: func(t *testing.T) (*running, string) {
				t.Helper()
				return startDashboardServer(t, storedTile(t, "light.allowed", false))
			},
			tool: "dashboard_update", rename: map[string]any{"url_path": "airlock-energy", "title": "Late"},
			put: func(r *running, state string) { r.putConfig("airlock-energy", state) },
			reasons: map[string]actingReason{
				"denied target":  {storedTile(t, "light.denied", true), "deny"},
				"lock minimum":   {storedTile(t, "lock.x", false), "lock_minimum"},
				"unknown entity": {storedTile(t, "light.nowhere", false), "unknown_entity"},
				"custom card":    {customCanary, "content_refused"},
			},
		},
		catalog.KindAutomation: {
			start: func(t *testing.T) (*running, string) {
				t.Helper()
				return startAutomationServer(t, map[string]string{automationKey: allowedAutomation(t)}, nil)
			},
			tool: "automation_update", entity: "automation.evening",
			put: func(r *running, state string) { r.putAutomation(state) },
			reasons: map[string]actingReason{
				"denied target":       {automation([]any{lightOn("light.allowed")}, []any{turnOn("light.denied")}), "deny"},
				"read-denied trigger": {automation([]any{lightOn("light.denied")}, []any{turnOn("light.allowed")}), "deny"},
				"lock minimum":        {automation([]any{lock}, []any{turnOn("light.allowed")}), "lock_minimum"},
				"unknown entity":      {automation([]any{lightOn("light.allowed")}, []any{turnOn("light.nowhere")}), "unknown_entity"},
				"template":            {automation([]any{lightOn("light.allowed")}, []any{template}), "content_refused"},
			},
		},
	}
}

// One verdict, two ways: for each kind that acts and each reason, what the
// owner edited into the object after ha-airlock wrote it is flagged with
// the decision and the place that the audit record of a repeated update of
// the same state names.
func TestServedWrittenItemIsDecidedAsARepeatedWriteIs(t *testing.T) {
	t.Parallel()
	cases := actingCases(t)
	for _, kind := range catalog.Kinds() {
		if _, ok := cases[kind]; kind.Acts() && !ok {
			t.Errorf("the kind %s acts and has no case", kind)
		}
	}
	for kind, c := range cases {
		for name, reason := range c.reasons {
			t.Run(string(kind)+"/"+name, func(t *testing.T) {
				t.Parallel()
				r, accessToken := c.start(t)
				rename := map[string]any{"entity_id": c.entity, "name": "Late"}
				if c.rename != nil {
					rename = c.rename
				}
				if text, isError := r.writeServed(t, accessToken, c.tool, rename); isError {
					t.Fatalf("the served write failed: %s", text)
				}
				if item := r.oneWritten(t); item.State != "allowed" {
					t.Fatalf("control: before the edit %+v, want allowed", item)
				}
				c.put(r, reason.state)
				item := r.oneWritten(t)
				if item.State != "flagged" || item.Decision != reason.decision || item.Place == "" || !item.ChangedSince {
					t.Fatalf("after the edit: %+v, want flagged %s at a place, changed since", item, reason.decision)
				}
				text, isError := r.callToolWith(t, accessToken, c.tool, rename)
				decision, _, result := r.lastRecord(t, c.tool)
				if !isError || decision != item.Decision || !strings.Contains(result, item.Place) {
					t.Fatalf("the repeated write: isError = %t, %q, %q (%s); the page: %q at %q", isError, decision, result, text, item.Decision, item.Place)
				}
			})
		}
	}
}

// Fail closed: registries that cannot be read and Core answering 500 on
// the read leave the item undecided; a client no longer approved flags
// it. None is allowed.
func TestServedWrittenItemThatCannotBeDecidedIsNeverAllowed(t *testing.T) {
	t.Parallel()
	r, _ := writtenAutomation(t)
	if item := r.oneWritten(t); item.State != "allowed" {
		t.Fatalf("control: %+v, want allowed", item)
	}
	r.home.Mu.Lock()
	entries := r.home.CoreResults["config/entity_registry/get_entries"]
	r.home.CoreResults["config/entity_registry/get_entries"] = `"unreadable"`
	r.home.Mu.Unlock()
	if item := r.oneWritten(t); item.State != "undecided" {
		t.Fatalf("registries unreadable: %+v, want undecided", item)
	}
	// The entity was renamed in Home Assistant: the automation is found by
	// its key, its recorded entity no longer exists, and a rule over its
	// labels or area could not be asked about it.
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/get_entries"] = strings.Replace(entries, `"automation.evening":{`, `"automation.evening":null,"x":{`, 1)
	r.home.Mu.Unlock()
	if item := r.oneWritten(t); item.State != "undecided" {
		t.Fatalf("its entity renamed: %+v, want undecided", item)
	}
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/get_entries"] = entries
	r.home.FailConfigGets = true
	r.home.Mu.Unlock()
	if item := r.oneWritten(t); item.State != "undecided" {
		t.Fatalf("Core answers 500: %+v, want undecided", item)
	}
	r.home.Mu.Lock()
	r.home.FailConfigGets = false
	r.home.Mu.Unlock()

	var listed struct {
		Clients []shownClient `json:"clients"`
	}
	r.listed(t, "/api/v1/clients", &listed)
	for _, c := range listed.Clients {
		if got := r.revoke(t, c.Grant); got.status != http.StatusOK {
			t.Fatalf("revoke: status %d: %s", got.status, got.body)
		}
	}
	if item := r.oneWritten(t); item.State != "flagged" || item.Decision != "client_unknown" {
		t.Fatalf("a client no longer approved: %+v, want flagged client_unknown", item)
	}
}

// An object is found by its editor key, never by the entity id its change
// recorded: once the owner renamed its entity and another automation took
// the old id, the item is decided on the renamed entity, and when the
// editor no longer holds it (moved to a package) it is undecided under
// the renamed entity rather than left out.
func TestServedWrittenFindsTheObjectByItsKey(t *testing.T) {
	t.Parallel()
	r, _ := writtenAutomation(t)
	if item := r.oneWritten(t); item.State != "allowed" || item.Object != "automation.evening" {
		t.Fatalf("control: %+v, want allowed on automation.evening", item)
	}
	renamed := strings.Replace(storedAutomationEntry, `"automation.evening"`, `"automation.evening_renamed"`, 1)
	other := strings.Replace(storedAutomationEntry, `"unique_id":"`+automationKey+`"`, `"unique_id":"1800000000000"`, 1)
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/list"] = "[" + other + "," + renamed + "]"
	entries := r.home.CoreResults["config/entity_registry/get_entries"]
	r.home.CoreResults["config/entity_registry/get_entries"] = strings.Replace(entries, `"automation.evening":`+storedAutomationEntry,
		`"automation.evening":`+other+`,"automation.evening_renamed":`+renamed, 1)
	r.home.Mu.Unlock()
	if item := r.oneWritten(t); item.State != "allowed" || item.Object != "automation.evening_renamed" {
		t.Fatalf("its entity renamed, the old id taken: %+v, want allowed on automation.evening_renamed", item)
	}

	r.home.Mu.Lock()
	stored := r.home.Automations[automationKey]
	delete(r.home.Automations, automationKey)
	r.home.Mu.Unlock()
	if item := r.oneWritten(t); item.State != "undecided" || item.Object != "automation.evening_renamed" {
		t.Fatalf("moved to a package and renamed: %+v, want undecided on automation.evening_renamed", item)
	}

	// No entity holds the key any more: the editor's object has no entity,
	// so it cannot be asked about; the entity that holds the old id is not
	// it.
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/list"] = "[" + other + "]"
	r.home.Mu.Unlock()
	if items := r.written(t); len(items) != 0 {
		t.Fatalf("the editor holds it not and no entity holds its key: %+v, want it left out", items)
	}
	// The editor holds it again, still with no entity for its key: it is
	// not decided on the other automation that holds the recorded id.
	r.putAutomation(stored)
	if item := r.oneWritten(t); item.State != "undecided" || !strings.Contains(item.Reason, automationKey) {
		t.Fatalf("the editor holds it and no entity holds its key: %+v, want undecided naming the key", item)
	}
}

// The items are the objects whose change stands: a failed write makes
// none; of two changes of one object the newer stands, and after its undo
// the older; an edit in Home Assistant shows as changed since, with its
// row; an object the editor no longer holds is not decided while its
// entity stands, left out once that is gone too or stands for another
// editor key, and listed again once it is back; once every change is undone there is no item.
func TestServedWrittenListsTheStandingChangeOfEachObject(t *testing.T) {
	t.Parallel()
	r, accessToken := startAutomationServer(t, map[string]string{automationKey: allowedAutomation(t)}, nil)
	r.home.Mu.Lock()
	r.home.RefuseConfigPost = true
	r.home.Mu.Unlock()
	if _, isError := r.writeServed(t, accessToken, "automation_update", map[string]any{"entity_id": "automation.evening", "name": "Failed"}); !isError {
		t.Fatal("the refused write did not fail")
	}
	if items := r.written(t); len(items) != 0 {
		t.Fatalf("a failed write is listed: %+v", items)
	}
	r.home.Mu.Lock()
	r.home.RefuseConfigPost = false
	r.home.Mu.Unlock()

	for _, name := range []string{"Late", "Later"} {
		if text, isError := r.writeServed(t, accessToken, "automation_update", map[string]any{"entity_id": "automation.evening", "name": name}); isError {
			t.Fatalf("write %s: %s", name, text)
		}
	}
	journal := r.journal(t)
	older, newer := journal[len(journal)-2].ID, journal[len(journal)-1].ID
	if item := r.oneWritten(t); item.Change != newer || item.ChangedSince {
		t.Fatalf("two changes of one object: %+v, want the newer %s", item, newer)
	}

	held := r.storedAutomations()[automationKey]
	r.putAutomation(strings.Replace(held, `"alias":"Later"`, `"alias":"Edited"`, 1))
	item := r.oneWritten(t)
	if !item.ChangedSince || item.View == nil || !slices.ContainsFunc(item.View.Rows, func(row struct {
		Field   string `json:"field"`
		Changed bool   `json:"changed"`
	},
	) bool {
		return row.Field == "alias" && row.Changed
	}) {
		t.Fatalf("an edit in Home Assistant: %+v, want changed since with the alias row", item)
	}
	r.putAutomation(held)

	if got := r.undo(t, newer); got.status != http.StatusOK {
		t.Fatalf("undo the newer: status %d: %s", got.status, got.body)
	}
	if item := r.oneWritten(t); item.Change != older {
		t.Fatalf("after the newer is undone: %+v, want the older %s", item, older)
	}

	// The editor's file no longer holds the automation, but its entity is
	// still there (moved to a package, say): it may still act, so it is
	// not decided rather than left out.
	r.home.Mu.Lock()
	stored := r.home.Automations[automationKey]
	delete(r.home.Automations, automationKey)
	entries := r.home.CoreResults["config/entity_registry/get_entries"]
	r.home.Mu.Unlock()
	if item := r.oneWritten(t); item.State != "undecided" || item.Change != older {
		t.Fatalf("an automation the editor no longer holds whose entity stands: %+v, want the older undecided", item)
	}
	// Deleted the way Core's editor deletes: the entity goes with it.
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/get_entries"] = strings.Replace(entries, `"automation.evening":`+storedAutomationEntry, `"automation.evening":null`, 1)
	r.home.Mu.Unlock()
	if items := r.written(t); len(items) != 0 {
		t.Fatalf("an automation Home Assistant no longer holds is listed: %+v", items)
	}
	// Another automation has since taken the entity id: the entity stands,
	// but under another editor key, so the object of the change is gone.
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/get_entries"] = strings.Replace(entries, `"unique_id":"`+automationKey+`"`, `"unique_id":"1800000000000"`, 1)
	r.home.Mu.Unlock()
	if items := r.written(t); len(items) != 0 {
		t.Fatalf("an automation whose entity id another automation took is listed: %+v", items)
	}
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/get_entries"] = entries
	r.home.Mu.Unlock()
	r.putAutomation(stored)
	if item := r.oneWritten(t); item.Change != older {
		t.Fatalf("the automation back in Home Assistant: %+v, want the older %s listed again", item, older)
	}

	if got := r.undo(t, older); got.status != http.StatusOK {
		t.Fatalf("undo the older: status %d: %s", got.status, got.body)
	}
	if items := r.written(t); len(items) != 0 {
		t.Fatalf("once every change is undone the page lists %+v", items)
	}
}

// The listing only reads: Home Assistant is sent GETs and reading commands
// only, the audit log gains no record and nothing waits for the owner.
func TestServedWrittenOnlyReads(t *testing.T) {
	t.Parallel()
	r, _ := writtenAutomation(t)
	r.onlyReads(t, "the listing", func() {
		if item := r.oneWritten(t); item.State != "allowed" {
			t.Fatalf("control: %+v, want allowed", item)
		}
	})
}

// onlyReads runs do and asserts that it sent Home Assistant nothing but
// GETs and reading commands, and at least one; that the audit log has no
// new record; and that nothing waits for the owner.
func (r *running) onlyReads(t *testing.T, what string, do func()) {
	t.Helper()
	r.home.Mu.Lock()
	requests, commands := len(r.home.CoreRequests), len(r.home.CoreCommands)
	r.home.Mu.Unlock()
	audited := r.auditText(t)

	do()

	r.home.Mu.Lock()
	sentREST, sentCommands := slices.Clone(r.home.CoreRequests[requests:]), slices.Clone(r.home.CoreCommands[commands:])
	r.home.Mu.Unlock()
	if len(sentREST) == 0 {
		t.Fatalf("control: %s read nothing from Home Assistant", what)
	}
	for _, request := range sentREST {
		if !strings.HasPrefix(request, http.MethodGet+" ") {
			t.Errorf("%s sent %s", what, request)
		}
	}
	for _, command := range sentCommands {
		if command != "get_states" && command != "config/entity_registry/get_entries" && !strings.HasSuffix(command, "/list") &&
			!strings.HasSuffix(command, "/get") && !strings.HasSuffix(command, "/list_composite_splits") {
			t.Errorf("%s sent the command %s", what, command)
		}
	}
	if now := r.auditText(t); now != audited {
		t.Errorf("%s wrote to the audit log:\n%s", what, strings.TrimPrefix(now, audited))
	}
	if waiting := r.approvals(t); len(waiting) != 0 {
		t.Errorf("%s parked a call: %+v", what, waiting)
	}
}

// The page names the place of the use a rule denies: an automation that
// triggers on the entity it targets is flagged at the target once control
// of it is denied, not at the trigger that names it first.
func TestServedWrittenAutomationIsFlaggedAtTheDeniedUse(t *testing.T) {
	t.Parallel()
	stored := automationConfig(t, []any{lightOn("light.allowed")}, []any{map[string]any{"delay": 1}, turnOn("light.allowed")})
	r, accessToken := startAutomationServer(t, map[string]string{automationKey: stored}, nil)
	if text, isError := r.writeServed(t, accessToken, "automation_update", map[string]any{"entity_id": "automation.evening", "name": "Late"}); isError {
		t.Fatalf("the served write failed: %s", text)
	}
	if item := r.oneWritten(t); item.State != "allowed" {
		t.Fatalf("after the write: %+v, want allowed", item)
	}
	r.setRules(t, append(slices.Clone(automationRules), denyAllowedControl)...)
	if item := r.oneWritten(t); item.State != "flagged" || item.Decision != "deny" || item.Place != "actions[1].target.entity_id" {
		t.Fatalf("after the deny: %+v, want flagged at actions[1].target.entity_id", item)
	}
}

// The rules check lists what the draft would flag of what ha-airlock
// wrote, judged over one reading of Home Assistant: a draft that denies
// the automation's target lists it, from allowed to flagged, with the
// rule and the target's place. A draft that changes an unrelated rule,
// and the set in force itself, list none (the negative control). Where
// the registries cannot be read the check says so, never an empty list
// as if nothing would change. The check only reads, as the listing does.
func TestServedRulesCheckListsWhatTheDraftWouldFlag(t *testing.T) {
	t.Parallel()
	r, _ := writtenAutomation(t)
	base := r.ruleSet(t).Hash
	unrelated := `{"id":"deny-unrelated","name":"Deny unrelated","enabled":true,"clients":{},` +
		`"subject":{"entities":["light.unmatched"]},"except":{},"classes":["control"],"effect":"deny"}`

	var checked shownCheck
	r.onlyReads(t, "the check", func() {
		checked = r.checkRules(t, base, ruleText(append(slices.Clone(automationRules), denyAllowedControl)...))
	})
	if len(checked.Written) != 1 || checked.WrittenUnread != "" {
		t.Fatalf("the deny draft: %+v, unread %q; want one item", checked.Written, checked.WrittenUnread)
	}
	if got := checked.Written[0]; got.Object != "automation.evening" || got.From != "allowed" || got.State != "flagged" || got.Decision != "deny" ||
		got.Place != "actions[0].target.entity_id" || !slices.Equal(got.Rules, []string{"deny-allowed"}) {
		t.Fatalf("the deny draft lists %+v, want automation.evening from allowed to flagged by deny-allowed at its target", got)
	}
	for name, text := range map[string]string{
		"unrelated rule": ruleText(append(slices.Clone(automationRules), unrelated)...),
		"the set itself": ruleText(automationRules...),
	} {
		if got := r.checkRules(t, base, text); got.Written == nil || len(got.Written) != 0 || got.WrittenUnread != "" {
			t.Fatalf("%s: lists %+v, unread %q; want an empty list", name, got.Written, got.WrittenUnread)
		}
	}

	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/get_entries"] = `"unreadable"`
	r.home.Mu.Unlock()
	if got := r.checkRules(t, base, ruleText(append(slices.Clone(automationRules), denyAllowedControl)...)); got.WrittenUnread == "" || len(got.Written) != 0 {
		t.Fatalf("registries unreadable: lists %+v, unread %q; want why", got.Written, got.WrittenUnread)
	}
	if item := r.oneWritten(t); item.State != "undecided" {
		t.Fatalf("registries unreadable, the listing: %+v, want undecided", item)
	}
}

// A client that holds a local and a remote grant has what it wrote decided
// as a repeated write through its local grant would be, the only profile
// a write passes (ADR 0023): allowed while the rules allow it, flagged
// once a rule denies a target, in the listing and in the rules check of a
// draft alike, and flagged remote_profile once only the remote grant is
// left, also where its entity was renamed and the item would otherwise be
// undecided: a remote client cannot write it again whatever the object.
// It is never left undecided for holding two.
func TestServedWrittenByAClientOfTwoProfilesIsDecidedAsItsLocalGrant(t *testing.T) {
	t.Parallel()
	r, _ := writtenAutomation(t)
	r.authorize(t, rules.ProfileRemote)
	var listed struct {
		Clients []shownClient `json:"clients"`
	}
	r.listed(t, "/api/v1/clients", &listed)
	profiles := make([]string, 0, len(listed.Clients))
	for _, c := range listed.Clients {
		profiles = append(profiles, c.Profile)
	}
	slices.Sort(profiles)
	if !slices.Equal(profiles, []string{rules.ProfileLocal, rules.ProfileRemote}) {
		t.Fatalf("the client holds grants of %v, want local and remote", profiles)
	}
	if item := r.oneWritten(t); item.State != "allowed" || item.Decision != "" {
		t.Fatalf("a client of two profiles: %+v, want allowed", item)
	}
	checked := r.checkRules(t, r.ruleSet(t).Hash, ruleText(append(slices.Clone(automationRules), denyAllowedControl)...))
	if len(checked.Written) != 1 || checked.Written[0].From != "allowed" || checked.Written[0].State != "flagged" || checked.Written[0].Decision != "deny" {
		t.Fatalf("the rules check for a client of two profiles: %+v, unread %q; want one item from allowed to flagged by deny", checked.Written, checked.WrittenUnread)
	}

	denyAllowed := `{"id":"deny-allowed","name":"Deny allowed","enabled":true,"clients":{},` +
		`"subject":{"entities":["light.allowed"]},"except":{},"classes":["control"],"effect":"deny"}`
	r.setRules(t, append(slices.Clone(automationRules), denyAllowed)...)
	if item := r.oneWritten(t); item.State != "flagged" || item.Decision != "deny" || !slices.Contains(item.Rules, "deny-allowed") {
		t.Fatalf("a client of two profiles after the deny: %+v, want flagged by deny-allowed", item)
	}

	r.setRules(t, automationRules...)
	for _, c := range listed.Clients {
		if c.Profile != rules.ProfileLocal {
			continue
		}
		if got := r.revoke(t, c.Grant); got.status != http.StatusOK {
			t.Fatalf("revoke: status %d: %s", got.status, got.body)
		}
	}
	if item := r.oneWritten(t); item.State != "flagged" || item.Decision != "remote_profile" {
		t.Fatalf("a client left with its remote grant: %+v, want flagged remote_profile", item)
	}
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/get_entries"] = strings.Replace(r.home.CoreResults["config/entity_registry/get_entries"],
		`"automation.evening":{`, `"automation.evening":null,"x":{`, 1)
	r.home.Mu.Unlock()
	if item := r.oneWritten(t); item.State != "flagged" || item.Decision != "remote_profile" {
		t.Fatalf("a remote client's item whose entity was renamed: %+v, want flagged remote_profile", item)
	}
	for _, item := range r.written(t) {
		if strings.Contains(item.Reason, "grants of different profiles") {
			t.Fatalf("an item carries the error's text: %+v", item)
		}
	}
}
