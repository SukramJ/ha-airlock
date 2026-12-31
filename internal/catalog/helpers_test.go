// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/phrase"
)

// changeCases are the tools of tier R2.
// helperCases gives, for every helper domain, the arguments of a creation
// the domain accepts.
var helperCases = map[string]string{
	"input_boolean":  `{"name":"Movie night"}`,
	"input_button":   `{"name":"Ring"}`,
	"input_number":   `{"name":"Volume","min":0,"max":10}`,
	"input_text":     `{"name":"Note","mode":"text"}`,
	"input_select":   `{"name":"Mode","options":["home","away"]}`,
	"input_datetime": `{"name":"Wake","has_time":true}`,
	"counter":        `{"name":"Visits","maximum":null}`,
	"timer":          `{"name":"Tea","duration":"0:05:00"}`,
}

// changeCases are the tools of tier R2 and the kind each changes: three
// for every helper domain, and the registry tools.
var changeCases = func() map[string]catalog.Kind {
	cases := map[string]catalog.Kind{
		"area_create": catalog.KindArea, "area_update": catalog.KindArea,
		"label_create": catalog.KindLabel, "label_update": catalog.KindLabel,
		"entity_update": catalog.KindEntity,
		"scene_create":  catalog.KindScene, "scene_update": catalog.KindScene, "scene_delete": catalog.KindScene,
		"script_create": catalog.KindScript, "script_update": catalog.KindScript, "script_delete": catalog.KindScript,
		"automation_create": catalog.KindAutomation, "automation_update": catalog.KindAutomation,
		"automation_delete": catalog.KindAutomation,
		"dashboard_create":  catalog.KindDashboard, "dashboard_update": catalog.KindDashboard,
		"dashboard_save": catalog.KindDashboard, "dashboard_delete": catalog.KindDashboard,
	}
	for domain := range helperCases {
		for _, verb := range []string{"_create", "_update", "_delete"} {
			cases[domain+verb] = catalog.KindHelper
		}
	}
	return cases
}()

func TestChangeToolsAreExactlyTheDeclaredOnesWithTheirKinds(t *testing.T) {
	t.Parallel()
	found := 0
	for _, tool := range catalog.All() {
		kind, ok := changeCases[tool.Name]
		if ok != (tool.Tier == catalog.R2) {
			t.Errorf("tool %s (tier %s): the R2 tools and the cases of this test differ", tool.Name, tool.Tier)
		}
		if tool.Tier == catalog.R2 {
			found++
			if tool.Kind != kind {
				t.Errorf("tool %s has kind %q, want %q", tool.Name, tool.Kind, kind)
			}
		}
	}
	if found != len(changeCases) {
		t.Errorf("%d tools of tier R2, %d cases", found, len(changeCases))
	}
}

// helperHome is a Home Assistant with toggle helpers: stored items, and the
// registry entries of their entities. It records what it was sent.
type helperHome struct {
	// domain is the helpers' domain; input_boolean if empty.
	domain   string
	items    []map[string]any
	registry []map[string]any
	sent     []string
	// stateful makes create, update and delete change the stored items,
	// as Home Assistant does.
	stateful bool
	// related is what Home Assistant's search answers for an entity, by
	// entity id.
	related map[string]map[string][]string
}

func newHelperHome() *helperHome {
	return &helperHome{
		items: []map[string]any{
			{"id": "guest_mode", "name": "Guest mode", "icon": "mdi:account"},
			{"id": "party", "name": "Party"},
		},
		registry: []map[string]any{
			{"entity_id": "input_boolean.guests", "platform": "input_boolean", "unique_id": "guest_mode", "name": "Guests here", "original_name": "Guest mode"},
			{"entity_id": "input_boolean.party", "platform": "input_boolean", "unique_id": "party", "name": nil, "original_name": "Party"},
			{"entity_id": "input_boolean.from_yaml", "platform": "input_boolean", "unique_id": "", "name": nil, "original_name": "YAML"},
			{"entity_id": "input_boolean.other", "platform": "mqtt", "unique_id": "guest_mode", "name": nil, "original_name": "Other"},
			{"entity_id": "light.desk", "platform": "hue", "unique_id": "1", "name": nil, "original_name": "Desk"},
		},
	}
}

func (h *helperHome) Call(_ context.Context, command string, params, out any) error {
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	h.sent = append(h.sent, command+" "+string(raw))
	answer := func(v any) error {
		if out == nil {
			return nil
		}
		encoded, err := json.Marshal(v)
		if err != nil {
			return err
		}
		return json.Unmarshal(encoded, out)
	}
	if h.domain != "" {
		if rest, ok := strings.CutPrefix(command, h.domain+"/"); ok {
			command = "input_boolean/" + rest
		}
	}
	switch command {
	case "input_boolean/list":
		return answer(h.items)
	case "config/entity_registry/list":
		return answer(h.registry)
	case "config/entity_registry/get":
		var p struct {
			EntityID string `json:"entity_id"`
		}
		_ = json.Unmarshal(raw, &p)
		for _, entry := range h.registry {
			if entry["entity_id"] == p.EntityID {
				return answer(entry)
			}
		}
		return errors.New("home assistant command failed: not_found: Entity not found")
	case "search/related":
		var p struct {
			ItemType string `json:"item_type"`
			ItemID   string `json:"item_id"`
		}
		_ = json.Unmarshal(raw, &p)
		if p.ItemType != "entity" {
			return errors.New("unexpected search for " + p.ItemType)
		}
		// Core answers for an entity it does not hold as well.
		return answer(h.related[p.ItemID])
	case "input_boolean/create":
		domain := "input_boolean"
		if h.domain != "" {
			domain = h.domain
		}
		if h.stateful {
			item := map[string]any{}
			_ = json.Unmarshal(raw, &item)
			name, _ := item["name"].(string)
			id := strings.ReplaceAll(strings.ToLower(name), " ", "_")
			item["id"] = id
			h.items = append(h.items, item)
			h.registry = append(h.registry, map[string]any{"entity_id": domain + "." + id, "platform": domain, "unique_id": id, "name": nil})
			return answer(item)
		}
		h.registry = append(h.registry, map[string]any{"entity_id": domain + ".movie_night", "platform": domain, "unique_id": "movie_night"})
		return answer(map[string]any{"id": "movie_night", "name": "Movie night"})
	case "input_boolean/update", "input_boolean/delete":
		if h.stateful {
			item := map[string]any{}
			_ = json.Unmarshal(raw, &item)
			id := item[h.itemKey()]
			delete(item, h.itemKey())
			for i := range h.items {
				if h.items[i]["id"] == id {
					if strings.HasSuffix(command, "/delete") {
						h.items = append(h.items[:i], h.items[i+1:]...)
						h.registry = slices.DeleteFunc(h.registry, func(e map[string]any) bool { return e["unique_id"] == id && e["platform"] == h.domainOr() })
					} else {
						item["id"] = id
						h.items[i] = item
					}
					break
				}
			}
		}
		return answer(nil)
	default:
		return errors.New("unexpected command " + command)
	}
}

func (h *helperHome) domainOr() string {
	if h.domain != "" {
		return h.domain
	}
	return "input_boolean"
}

func (h *helperHome) itemKey() string { return h.domainOr() + "_id" }

// writes returns what the home was sent that changes something.
func (h *helperHome) writes() []string {
	var out []string
	for _, s := range h.sent {
		if !strings.Contains(strings.SplitN(s, " ", 2)[0], "/list") &&
			!strings.HasPrefix(s, "config/entity_registry/get") && !strings.HasPrefix(s, "search/related") {
			out = append(out, s)
		}
	}
	return out
}

func plan(t *testing.T, home *helperHome, name, args string) (catalog.Change, error) {
	t.Helper()
	tool, ok := catalog.Lookup(name)
	if !ok {
		t.Fatalf("no tool %s", name)
	}
	change, err := tool.Plan(context.Background(), declared(t, name, home, false), json.RawMessage(args))
	return declaredChange(t, name, change, false), err
}

func TestHelperListGivesEachHelperWithItsEntity(t *testing.T) {
	t.Parallel()
	home := newHelperHome()
	tool, _ := catalog.Lookup("input_boolean_list")

	out, err := tool.Handler(context.Background(), declared(t, "input_boolean_list", home, false), nil)

	want := `{"helpers":[{"entity_id":"input_boolean.guests","configuration":{"icon":"mdi:account","name":"Guest mode"}},` +
		`{"entity_id":"input_boolean.party","configuration":{"name":"Party"}}]}`
	if err != nil || string(out) != want {
		t.Fatalf("out = %s, %v\nwant  %s", out, err, want)
	}
	if _, err := tool.Handler(context.Background(), home, json.RawMessage(`{"domain":"timer"}`)); err == nil {
		t.Fatal("an argument was accepted")
	}
}

// The plan of a creation states the entity id the helper will get, and
// writes nothing.
func TestCreationIsPlannedFromTheArgumentsAndWritesOnlyWhenApplied(t *testing.T) {
	t.Parallel()
	home := newHelperHome()

	change, err := plan(t, home, "input_boolean_create", `{"name":"Movie night","initial":false}`)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if len(change.Before) != 0 || string(change.After) != `{"initial":false,"name":"Movie night"}` || change.Object != "" ||
		change.Name != "" || change.Sentence.In(phrase.English) != "Create the toggle helper input_boolean.movie_night" || len(home.writes()) != 0 {
		t.Fatalf("change = %+v, sent %v", change, home.sent)
	}

	object, result, err := change.Apply(context.Background(), home)
	if err != nil || object != "input_boolean.movie_night" || string(result) != `{"created":"input_boolean.movie_night"}` {
		t.Fatalf("apply = %s, %s, %v", object, result, err)
	}
	if got := home.writes(); len(got) != 1 || got[0] != `input_boolean/create {"initial":false,"name":"Movie night"}` {
		t.Fatalf("writes = %v", got)
	}
}

func TestUpdateIsPlannedAgainstTheStoredItemAndReplacesIt(t *testing.T) {
	t.Parallel()
	home := newHelperHome()

	change, err := plan(t, home, "input_boolean_update", `{"entity_id":"input_boolean.guests","name":"Visitors"}`)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if string(change.Before) != `{"icon":"mdi:account","name":"Guest mode"}` || string(change.After) != `{"name":"Visitors"}` ||
		change.Object != "input_boolean.guests" || change.Name != "Guests here" ||
		change.Sentence.In(phrase.English) != "Change the toggle helper input_boolean.guests" {
		t.Fatalf("change = %+v", change)
	}
	if got := home.writes(); len(got) != 0 {
		t.Fatalf("the plan wrote %v", got)
	}

	object, result, err := change.Apply(context.Background(), home)
	if err != nil || object != "input_boolean.guests" || string(result) != `{"changed":"input_boolean.guests"}` {
		t.Fatalf("apply = %s, %s, %v", object, result, err)
	}
	// The item is named by the id Home Assistant stores, which the client
	// never gave, and the icon it left out is not sent.
	if got := home.writes(); len(got) != 1 || got[0] != `input_boolean/update {"input_boolean_id":"guest_mode","name":"Visitors"}` {
		t.Fatalf("writes = %v", got)
	}
}

func TestDeletionIsPlannedWithWhatWillBeGone(t *testing.T) {
	t.Parallel()
	home := newHelperHome()

	change, err := plan(t, home, "input_boolean_delete", `{"entity_id":"input_boolean.party"}`)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if string(change.Before) != `{"name":"Party"}` || len(change.After) != 0 || change.Object != "input_boolean.party" ||
		change.Name != "Party" || change.Sentence.In(phrase.English) != "Delete the toggle helper input_boolean.party" {
		t.Fatalf("change = %+v", change)
	}

	if _, _, err := change.Apply(context.Background(), home); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if got := home.writes(); len(got) != 1 || got[0] != `input_boolean/delete {"input_boolean_id":"party"}` {
		t.Fatalf("writes = %v", got)
	}
}

func TestHelperToolsRefuseWhatTheyDoNotDeclare(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, tool, args string }{
		{"no name", "input_boolean_create", `{"icon":"mdi:account"}`},
		{"empty name", "input_boolean_create", `{"name":"  "}`},
		{"name too long", "input_boolean_create", `{"name":"` + strings.Repeat("x", 101) + `"}`},
		{"name with a line break", "input_boolean_create", `{"name":"a\nb"}`},
		{"name of the wrong type", "input_boolean_create", `{"name":7}`},
		{"icon of the wrong shape", "input_boolean_create", `{"name":"x","icon":"<script>"}`},
		{"initial not a boolean", "input_boolean_create", `{"name":"x","initial":"on"}`},
		{"initial null", "input_boolean_create", `{"name":"x","initial":null}`},
		{"unknown field", "input_boolean_create", `{"name":"x","labels":["airlock"]}`},
		{"an entity id for a creation", "input_boolean_create", `{"name":"x","entity_id":"input_boolean.x"}`},
		{"the item id chosen by the client", "input_boolean_update", `{"entity_id":"input_boolean.guests","name":"x","input_boolean_id":"party"}`},
		{"update without a name", "input_boolean_update", `{"entity_id":"input_boolean.guests","icon":"mdi:account"}`},
		{"update without an entity", "input_boolean_update", `{"name":"x"}`},
		{"entity of another domain", "input_boolean_update", `{"entity_id":"light.desk","name":"x"}`},
		{"entity that does not exist", "input_boolean_update", `{"entity_id":"input_boolean.nowhere","name":"x"}`},
		{"helper written in YAML", "input_boolean_update", `{"entity_id":"input_boolean.from_yaml","name":"x"}`},
		{"entity of another integration", "input_boolean_update", `{"entity_id":"input_boolean.other","name":"x"}`},
		{"delete with a field", "input_boolean_delete", `{"entity_id":"input_boolean.party","name":"x"}`},
		{"delete of another domain", "input_boolean_delete", `{"entity_id":"light.desk"}`},
		{"not an object", "input_boolean_create", `["name"]`},
	}
	for _, c := range cases {
		home := newHelperHome()
		if change, err := plan(t, home, c.tool, c.args); err == nil {
			t.Errorf("%s: planned %+v", c.name, change)
		}
		if got := home.writes(); len(got) != 0 {
			t.Errorf("%s: wrote %v", c.name, got)
		}
	}
}

// Each tool of tier R2 plans the way back from a change it made: what was
// created is deleted, what was changed gets its recorded state again, what
// was deleted is created again.
func TestHelperToolsPlanTheWayBack(t *testing.T) {
	t.Parallel()
	revert := func(home *helperHome, name, object, before, after string) (catalog.Change, error) {
		tool, _ := catalog.Lookup(name)
		change, err := tool.Revert(context.Background(), declared(t, name, home, true), catalog.Recorded{Object: object, Before: json.RawMessage(before), Held: json.RawMessage(after)})
		return declaredChange(t, name, change, true), err
	}

	home := newHelperHome()
	change, err := revert(home, "input_boolean_create", "input_boolean.party", "", `{"name":"Party"}`)
	if err != nil || string(change.Before) != `{"name":"Party"}` || len(change.After) != 0 {
		t.Fatalf("back from a creation: %+v, %v", change, err)
	}
	if _, _, err := change.Apply(context.Background(), home); err != nil || len(home.writes()) != 1 || home.writes()[0] != `input_boolean/delete {"input_boolean_id":"party"}` {
		t.Fatalf("writes = %v, %v", home.writes(), err)
	}

	home = newHelperHome()
	change, err = revert(home, "input_boolean_update", "input_boolean.guests", `{"name":"Earlier","initial":true}`, `{"icon":"mdi:account","name":"Guest mode"}`)
	if err != nil || string(change.Before) != `{"icon":"mdi:account","name":"Guest mode"}` || string(change.After) != `{"initial":true,"name":"Earlier"}` {
		t.Fatalf("back from a change: %+v, %v", change, err)
	}
	if _, _, err := change.Apply(context.Background(), home); err != nil || len(home.writes()) != 1 ||
		home.writes()[0] != `input_boolean/update {"initial":true,"input_boolean_id":"guest_mode","name":"Earlier"}` {
		t.Fatalf("writes = %v, %v", home.writes(), err)
	}

	home = newHelperHome()
	change, err = revert(home, "input_boolean_delete", "input_boolean.movie_night", `{"name":"Movie night"}`, "")
	if err != nil || len(change.Before) != 0 || string(change.After) != `{"name":"Movie night"}` {
		t.Fatalf("back from a deletion: %+v, %v", change, err)
	}
	object, _, err := change.Apply(context.Background(), home)
	if err != nil || object != "input_boolean.movie_night" || len(home.writes()) != 1 || home.writes()[0] != `input_boolean/create {"name":"Movie night"}` {
		t.Fatalf("writes = %v, object %s, %v", home.writes(), object, err)
	}

	// Refused: an object that exists again, and a recorded state with a
	// field this server does not write.
	home = newHelperHome()
	if _, err := revert(home, "input_boolean_delete", "input_boolean.party", `{"name":"Party"}`, ""); err == nil {
		t.Error("a deletion is taken back although the object exists")
	}
	if _, err := revert(home, "input_boolean_update", "input_boolean.guests", `{"name":"x","labels":["airlock"]}`, `{}`); err == nil {
		t.Error("a recorded state with an undeclared field is written back")
	}
	if len(home.writes()) != 0 {
		t.Errorf("wrote %v", home.writes())
	}
}

// The undo of a helper's deletion is refused once Home Assistant may have
// dropped what belonged to it. A deletion recorded without that is still
// taken back, but only under the entity id the helper had: one renamed
// since its creation would get another, and is deleted again.
func TestHelperDeletionIsTakenBackOnlyWhileItsEntityComesBack(t *testing.T) {
	t.Parallel()
	const name = "input_boolean_delete"
	tool, _ := catalog.Lookup(name)
	for label, c := range map[string]struct {
		rec     catalog.Recorded
		expired bool
		fails   string
		helpers int
	}{
		"in time":                    {rec: catalog.Recorded{Object: "input_boolean.hall", Age: catalog.DeletedEntryKept - time.Second}, helpers: 3},
		"too old":                    {rec: catalog.Recorded{Object: "input_boolean.hall", Age: catalog.DeletedEntryKept}, expired: true, helpers: 2},
		"recorded without its entry": {rec: catalog.Recorded{Object: "input_boolean.landing"}, fails: "input_boolean.hall instead of input_boolean.landing", helpers: 2},
	} {
		home := newHelperHome()
		home.stateful = true
		c.rec.Before = json.RawMessage(`{"name":"Hall"}`)
		change, err := tool.Revert(context.Background(), declared(t, name, home, true), c.rec)
		if errors.Is(err, catalog.ErrExpired) != c.expired {
			t.Errorf("%s: revert: %v", label, err)
		}
		if err == nil {
			_, _, err = declaredChange(t, name, change, true).Apply(context.Background(), declared(t, name, home, true))
			if (err != nil) != (c.fails != "") || (err != nil && !strings.Contains(err.Error(), c.fails)) {
				t.Errorf("%s: apply: %v", label, err)
			}
		}
		if len(home.items) != c.helpers {
			t.Errorf("%s: %d helpers are stored, want %d: %v", label, len(home.items), c.helpers, home.items)
		}
	}
}

// Every helper domain has the same four tools, and each reaches only its
// own domain's commands: a creation sends the checked fields, a change and
// a deletion name the stored item of the entity.
func TestEveryHelperDomainPlansAndWritesInItsOwnDomain(t *testing.T) {
	t.Parallel()
	for domain, args := range helperCases {
		home := newHelperHome()
		home.domain = domain
		// A stored text helper carries its mode; without it the helper
		// counts as one that holds a secret.
		home.items[0]["mode"] = "text"
		entity := domain + ".guests"
		home.registry = append(home.registry, map[string]any{"entity_id": entity, "platform": domain, "unique_id": "guest_mode", "name": nil, "original_name": "Guest mode"})
		if _, ok := catalog.Lookup(domain + "_list"); !ok {
			t.Errorf("%s: no list tool", domain)
		}

		change, err := plan(t, home, domain+"_create", args)
		if err != nil || len(change.Before) != 0 || change.Left == nil {
			t.Fatalf("%s: creation: %+v, %v", domain, change, err)
		}
		if got := home.writes(); len(got) != 0 {
			t.Fatalf("%s: planning wrote %v", domain, got)
		}
		if _, _, err := change.Apply(context.Background(), home); err != nil {
			t.Fatalf("%s: apply: %v", domain, err)
		}
		if got := home.writes(); len(got) != 1 || !strings.HasPrefix(got[0], domain+"/create {") {
			t.Fatalf("%s: creation wrote %v", domain, got)
		}

		var fields map[string]json.RawMessage
		if err := json.Unmarshal([]byte(args), &fields); err != nil {
			t.Fatal(err)
		}
		fields["entity_id"] = json.RawMessage(`"` + entity + `"`)
		updated, err := json.Marshal(fields)
		if err != nil {
			t.Fatal(err)
		}
		home.sent = nil
		change, err = plan(t, home, domain+"_update", string(updated))
		if err != nil || change.Object != entity {
			t.Fatalf("%s: change: %+v, %v", domain, change, err)
		}
		if _, _, err := change.Apply(context.Background(), home); err != nil {
			t.Fatalf("%s: apply: %v", domain, err)
		}
		if got := home.writes(); len(got) != 1 || !strings.HasPrefix(got[0], domain+"/update {") || !strings.Contains(got[0], `"`+domain+`_id":"guest_mode"`) {
			t.Fatalf("%s: change wrote %v", domain, got)
		}

		home.sent = nil
		change, err = plan(t, home, domain+"_delete", `{"entity_id":"`+entity+`"}`)
		if err != nil {
			t.Fatalf("%s: deletion: %v", domain, err)
		}
		if _, _, err := change.Apply(context.Background(), home); err != nil {
			t.Fatalf("%s: apply: %v", domain, err)
		}
		if got := home.writes(); len(got) != 1 || got[0] != domain+`/delete {"`+domain+`_id":"guest_mode"}` {
			t.Fatalf("%s: deletion wrote %v", domain, got)
		}
	}
}

// The input schema names every field the domain requires, so a client
// learns it before the call is refused.
func TestInputSchemaRequiresWhatTheDomainRequires(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{
		"input_number_create": `"required": ["name", "min", "max"]`,
		"input_number_update": `"required": ["entity_id", "name", "min", "max"]`,
		"input_select_create": `"required": ["name", "options"]`,
		"timer_create":        `"required": ["name"]`,
	} {
		tool, _ := catalog.Lookup(name)
		if !strings.Contains(string(tool.InputSchema), want) || !json.Valid(tool.InputSchema) {
			t.Errorf("%s: schema lacks %s or is not JSON:\n%s", name, want, tool.InputSchema)
		}
	}
}

// A text helper in the password mode holds a secret: its configuration is
// not returned, and it is neither changed nor deleted.
func TestTextHelperThatHoldsASecretIsWithheldAndNotChanged(t *testing.T) {
	t.Parallel()
	home := newHelperHome()
	home.domain = "input_text"
	home.items = []map[string]any{
		{"id": "door_code", "name": "Door code", "initial": "4711", "mode": "password"},
		{"id": "note", "name": "Note", "initial": "milk", "mode": "text"},
	}
	home.registry = []map[string]any{
		{"entity_id": "input_text.door_code", "platform": "input_text", "unique_id": "door_code", "name": nil, "original_name": "Door code"},
		{"entity_id": "input_text.note", "platform": "input_text", "unique_id": "note", "name": nil, "original_name": "Note"},
	}

	tool, _ := catalog.Lookup("input_text_list")
	out, err := tool.Handler(context.Background(), declared(t, "input_text_list", home, false), json.RawMessage(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(out); strings.Contains(got, "4711") || strings.Contains(got, "Door code") ||
		!strings.Contains(got, `{"entity_id":"input_text.door_code","withheld":"the helper holds a secret"}`) || !strings.Contains(got, `"initial":"milk"`) {
		t.Fatalf("list = %s", got)
	}
	for _, call := range [][2]string{
		{"input_text_update", `{"entity_id":"input_text.door_code","name":"Door code","mode":"text"}`},
		{"input_text_delete", `{"entity_id":"input_text.door_code"}`},
	} {
		change, err := plan(t, home, call[0], call[1])
		if err == nil || strings.Contains(err.Error(), "4711") || len(change.Before) != 0 {
			t.Errorf("%s: planned %+v, %v", call[0], change, err)
		}
	}
	if _, err := plan(t, home, "input_text_update", `{"entity_id":"input_text.note","name":"Note","mode":"text"}`); err != nil {
		t.Errorf("a text helper without a secret: %v", err)
	}
	if got := home.writes(); len(got) != 0 {
		t.Errorf("wrote %v", got)
	}
}

// Do refuses: this stand-in speaks no REST.
func (*helperHome) Do(context.Context, string, string, string, any, any) error {
	return errors.New("this stand-in speaks no REST")
}

// homeOf is newHelperHome for the helpers of domain: its items and their
// entities.
func homeOf(domain string) *helperHome {
	home := newHelperHome()
	home.domain, home.stateful = domain, true
	for i, id := range []string{"guest_mode", "party"} {
		item := map[string]any{}
		_ = json.Unmarshal([]byte(helperCases[domain]), &item)
		item["id"], item["name"] = id, []string{"Guest mode", "Party"}[i]
		home.items[i] = item
	}
	for _, entry := range home.registry {
		if entry["platform"] == "input_boolean" {
			entry["platform"] = domain
			entry["entity_id"] = strings.Replace(entry["entity_id"].(string), "input_boolean.", domain+".", 1)
		}
	}
	return home
}

// Every tool of every helper domain is driven through each part of its
// code — the plan, the write, the reading back and the way back — held
// to what it declares: the gate's confinement refuses nothing a helper
// tool needs.
func TestEveryHelperToolSendsOnlyWhatItDeclares(t *testing.T) {
	t.Parallel()
	for domain, fields := range helperCases {
		named := strings.Replace(fields, "{", `{"entity_id":"`+domain+`.guests",`, 1)
		steps := []struct {
			tool, args string
			undo       func(object string, change catalog.Change) (string, string, string)
		}{
			{tool: domain + "_create", args: fields, undo: func(object string, c catalog.Change) (string, string, string) {
				return object, "", string(c.After)
			}},
			{tool: domain + "_update", args: named, undo: func(object string, c catalog.Change) (string, string, string) {
				return object, string(c.Before), string(c.After)
			}},
			{tool: domain + "_delete", args: `{"entity_id":"` + domain + `.party"}`, undo: func(object string, c catalog.Change) (string, string, string) {
				return object, string(c.Before), ""
			}},
		}
		for _, step := range steps {
			home := homeOf(domain)
			change, err := plan(t, home, step.tool, step.args)
			if err != nil {
				t.Errorf("%s: plan: %v", step.tool, err)
				continue
			}
			object, _, err := change.Apply(context.Background(), home)
			if err != nil {
				t.Errorf("%s: apply: %v", step.tool, err)
				continue
			}
			if change.Left != nil {
				if _, err := change.Left(context.Background(), home, object); err != nil {
					t.Errorf("%s: left: %v", step.tool, err)
				}
			}

			// The way back starts from what the change left.
			tool, _ := catalog.Lookup(step.tool)
			object, before, after := step.undo(object, change)
			back, err := tool.Revert(context.Background(), declared(t, step.tool, home, true), catalog.Recorded{Object: object, Before: json.RawMessage(before), Held: json.RawMessage(after), Attached: change.Attached})
			if err != nil {
				t.Errorf("%s: revert: %v", step.tool, err)
				continue
			}
			back = declaredChange(t, step.tool, back, true)
			if _, _, err := back.Apply(context.Background(), home); err != nil {
				t.Errorf("%s: apply the way back: %v", step.tool, err)
			}
		}
	}
}

func (*helperHome) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}
