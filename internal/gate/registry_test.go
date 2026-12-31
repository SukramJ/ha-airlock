// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// registryRules adds to defaultRules that areas and labels are changed
// with approval, and the entities of the kitchen too.
func registryRules() []rules.Rule {
	return append(defaultRules(),
		rules.Rule{
			ID: "change-registries", Enabled: true, Clients: localOnly, Subject: rules.Selector{All: true},
			Classes: []rules.Class{rules.Configure(string(catalog.KindArea)), rules.Configure(string(catalog.KindLabel))},
			Effect:  rules.Ask,
		},
		rules.Rule{
			ID: "change-kitchen", Enabled: true, Clients: localOnly, Subject: rules.Selector{Areas: []string{"kitchen"}},
			Classes: []rules.Class{rules.Configure(string(catalog.KindEntity))}, Effect: rules.Ask,
		},
	)
}

// placeFrom reads a placement from the test tools' arguments.
func placeFrom(key string) func(json.RawMessage) (resolve.Placement, error) {
	return func(args json.RawMessage) (resolve.Placement, error) {
		var in map[string]*string
		if err := json.Unmarshal(args, &in); err != nil {
			return resolve.Placement{}, err
		}
		v, ok := in[key]
		if !ok {
			return resolve.Placement{}, nil
		}
		if v == nil {
			v = new(string)
		}
		if key == "area" {
			return resolve.Placement{Area: v}, nil
		}
		return resolve.Placement{Floor: v}, nil
	}
}

// registryTools are tools of the kinds area, label and entity whose
// objects live in the test's own map, not in Home Assistant: what the gate
// does around them is under test, not the tools. The plan of a tool
// changes the object `object` names, which is the one `id` names unless a
// test makes them differ.
func registryTools(states map[string]string) []catalog.Tool {
	set := func(_ context.Context, _ catalog.Core, args json.RawMessage) (catalog.Change, error) {
		var in struct {
			ID     string `json:"id"`
			Object string `json:"object"`
			Name   string `json:"name"`
		}
		if err := json.Unmarshal(args, &in); err != nil {
			return catalog.Change{}, err
		}
		if in.Object == "" {
			in.Object = in.ID
		}
		after := `{"name":"` + in.Name + `"}`
		return catalog.Change{
			Sentence: phrase.Sentence{Form: phrase.Run, Object: "change " + in.Object}, Object: in.Object, Before: json.RawMessage(states[in.Object]), After: json.RawMessage(after),
			Apply: func(context.Context, catalog.Core) (string, json.RawMessage, error) {
				states[in.Object] = after
				return in.Object, json.RawMessage(`{}`), nil
			},
		}, nil
	}
	create := func(id string) func(context.Context, catalog.Core, json.RawMessage) (catalog.Change, error) {
		return func(context.Context, catalog.Core, json.RawMessage) (catalog.Change, error) {
			return catalog.Change{
				Sentence: phrase.Sentence{Form: phrase.Run, Object: "create " + id}, After: json.RawMessage(`{"name":"New"}`),
				Apply: func(context.Context, catalog.Core) (string, json.RawMessage, error) {
					states[id] = `{"name":"New"}`
					return id, json.RawMessage(`{}`), nil
				},
			}, nil
		}
	}
	back := func(_ context.Context, _ catalog.Core, rec catalog.Recorded) (catalog.Change, error) {
		return catalog.Change{
			Sentence: phrase.Sentence{Form: phrase.Run, Object: "take_back"}, Object: rec.Object, Before: json.RawMessage(states[rec.Object]), After: rec.Before,
			Apply: func(context.Context, catalog.Core) (string, json.RawMessage, error) {
				states[rec.Object] = string(rec.Before)
				return rec.Object, json.RawMessage(`{}`), nil
			},
		}, nil
	}
	named := func(args json.RawMessage) ([]string, error) {
		var in struct {
			ID string `json:"id"`
		}
		err := json.Unmarshal(args, &in)
		return []string{in.ID}, err
	}
	configure := func(kind catalog.Kind) rules.Class { return rules.Configure(string(kind)) }
	return []catalog.Tool{
		{
			Name: "area_set", Tier: catalog.R2, Kind: catalog.KindArea, Plan: set, Revert: back, Class: configure(catalog.KindArea),
			Subjects: catalog.Subjects{Source: catalog.SourceNamed, Of: rules.TargetArea, Named: named, Places: placeFrom("floor")},
		},
		{
			Name: "area_new", Tier: catalog.R2, Kind: catalog.KindArea, Plan: create("garden"), Revert: back, Class: configure(catalog.KindArea),
			Subjects: catalog.Subjects{Source: catalog.SourceCreated, Of: rules.TargetArea, Places: placeFrom("floor")},
		},
		{
			Name: "label_set", Tier: catalog.R2, Kind: catalog.KindLabel, Plan: set, Revert: back, Class: configure(catalog.KindLabel),
			Subjects: catalog.Subjects{Source: catalog.SourceNamed, Of: rules.TargetLabel, Named: named},
		},
		{
			Name: "label_new", Tier: catalog.R2, Kind: catalog.KindLabel, Plan: create("party"), Revert: back, Class: configure(catalog.KindLabel),
			Subjects: catalog.Subjects{Source: catalog.SourceCreated},
		},
		{
			Name: "entity_set", Tier: catalog.R2, Kind: catalog.KindEntity, Plan: set, Revert: back, Class: configure(catalog.KindEntity),
			Subjects: catalog.Subjects{Source: catalog.SourceNamed, Of: rules.TargetEntity, Named: named, Places: placeFrom("area")},
		},
	}
}

func registries(t *testing.T, set []rules.Rule) (f *fixture, states map[string]string) {
	t.Helper()
	states = map[string]string{
		"kitchen": `{"name":"Kitchen"}`, "cellar": `{"name":"Cellar"}`,
		"airlock": `{"name":"airlock"}`, "other": `{"name":"Other"}`,
		"light.kitchen": `{"name":"Kitchen ceiling"}`, "light.cellar": `{"name":"Cellar"}`,
		"switch.ha_airlock": `{"name":"ha-airlock"}`,
	}
	built := newFixture(t, set, registryTools(states)...)
	return &built, states
}

func openLog(t *testing.T, f *fixture) *audit.Log {
	t.Helper()
	f.auditPath = filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(f.auditPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = log.Close() })
	return log
}

// A label a rule names is changed by no tool, whatever the rules open:
// renaming it would change what the rule selects. A disabled rule and an
// exception count, for they select once the rule is on.
func TestALabelARuleNamesIsNotChanged(t *testing.T) {
	t.Parallel()
	disabled := registryRules()
	disabled[1].Enabled = false
	except := append(registryRules(), rules.Rule{
		ID: "not-other", Enabled: true, Subject: rules.Selector{All: true}, Except: rules.Selector{Labels: []string{"other"}},
		Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
	})
	for name, c := range map[string]struct {
		set   []rules.Rule
		label string
	}{"in a subject": {registryRules(), "airlock"}, "in a disabled rule": {disabled, "airlock"}, "in an exception": {except, "other"}} {
		f, states := registries(t, c.set)
		out := f.call(t, localClient, "label_set", `{"id":"`+c.label+`","name":"anything"}`)
		if out.Waiting || out.Allowed || len(f.approvals.Pending()) != 0 || states[c.label] == `{"name":"anything"}` {
			t.Fatalf("%s: a change of the label %s: %+v", name, c.label, out)
		}
		if r := lastRecord(t, f); r["decision"] != "rule_label" {
			t.Fatalf("%s: record = %v", name, r)
		}
	}
	f, _ := registries(t, registryRules())
	if out := f.call(t, localClient, "label_set", `{"id":"other","name":"Others"}`); !out.Waiting {
		t.Fatalf("a change of a label no rule names: %+v", out)
	}
}

// A rule may name a label that does not exist yet. A new label could be
// given its id by Home Assistant, so none is created then.
func TestNoLabelIsCreatedWhileALabelARuleNamesIsMissing(t *testing.T) {
	t.Parallel()
	f, _ := registries(t, registryRules())
	f.home.registry = []string{"other"}
	out := f.call(t, localClient, "label_new", `{}`)
	if out.Waiting || out.Allowed || !strings.Contains(out.Message, "does not exist") {
		t.Fatalf("a creation while airlock is missing: %+v", out)
	}
	if strings.Contains(out.Message, "airlock") {
		t.Errorf("the client is told which label the rules name: %q", out.Message)
	}
	if r := lastRecord(t, f); r["decision"] != "rule_label" || !strings.Contains(fmt.Sprint(r["result"]), "the label airlock ") {
		t.Fatalf("record = %v", r)
	}

	f, _ = registries(t, registryRules())
	made(t, f, "label_new", `{}`)
	if len(f.home.updates) != 0 {
		t.Fatalf("registry writes after a label creation = %v: nothing is labelled any more", f.home.updates)
	}
}

// Home Assistant gives a new area its id from its name as well: while an
// area a rule names, in its subject or its exception, is missing, none is
// created, for the new one could take the place the rule waits for. A
// change of an area that is there is not held. The record names the area,
// the client is not told it.
func TestNoAreaIsCreatedWhileAnAreaARuleNamesIsMissing(t *testing.T) {
	t.Parallel()
	in := append(registryRules(), rules.Rule{
		ID: "guest", Enabled: true, Subject: rules.Selector{Areas: []string{"vault"}}, Classes: []rules.Class{rules.Control}, Effect: rules.Deny,
	})
	except := append(registryRules(), rules.Rule{
		ID: "guest", Subject: rules.Selector{All: true}, Except: rules.Selector{Areas: []string{"vault"}}, Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
	})
	for name, set := range map[string][]rules.Rule{"in a subject": in, "in a disabled rule's exception": except} {
		f, _ := registries(t, set)
		out := f.call(t, localClient, "area_new", `{}`)
		if out.Waiting || out.Allowed || !strings.Contains(out.Message, "does not exist") || strings.Contains(out.Message, "vault") {
			t.Errorf("%s: a creation while the area is missing: %+v", name, out)
		}
		if r := lastRecord(t, f); r["decision"] != "rule_label" || !strings.Contains(fmt.Sprint(r["result"]), "the area vault ") {
			t.Errorf("%s: record = %v", name, r)
		}
		if out := f.call(t, localClient, "area_set", `{"id":"kitchen","name":"Galley"}`); !out.Waiting {
			t.Errorf("%s: a change of an area: %+v", name, out)
		}
	}
	f, _ := registries(t, in)
	f.home.areas["vault"] = nil
	if out := f.call(t, localClient, "area_new", `{}`); !out.Waiting {
		t.Fatalf("a creation with the area there: %+v", out)
	}
}

// The owner may name a label in a rule after ha-airlock changed it. An undo
// would then change it, so it is refused; the rules are read when the undo
// is asked for, and its record names the set it was decided under.
func TestUndoOfAChangeToALabelARuleNowNamesIsRefused(t *testing.T) {
	t.Parallel()
	f, states := registries(t, registryRules())
	change := made(t, f, "label_set", `{"id":"other","name":"Others"}`)

	naming := append(registryRules(), rules.Rule{
		ID: "others", Enabled: false, Subject: rules.Selector{Labels: []string{"other"}}, Classes: []rules.Class{rules.Control}, Effect: rules.Deny,
	})
	f.rules.put(naming)
	if err := f.gate.Undo(context.Background(), change.ID, changes.Admin{ID: "admin-1"}); !errors.Is(err, gate.ErrRuleLabel) || states["other"] != `{"name":"Others"}` {
		t.Fatalf("undo: %v, state %s", err, states["other"])
	}
	if r := lastRecord(t, f); r["event"] != "change_not_undone" || r["rules_hash"] != setHash(naming) {
		t.Fatalf("the refused undo does not name the set it was decided under: %v", r)
	}
	f.rules.broken.Store(true)
	if err := f.gate.Undo(context.Background(), change.ID, changes.Admin{ID: "admin-1"}); !errors.Is(err, gate.ErrRulesUnread) {
		t.Fatalf("undo while the rules are broken: %v", err)
	}
	if r := lastRecord(t, f); r["rules_hash"] != nil || !strings.Contains(r["result"].(string), "rules cannot be read") {
		t.Fatalf("an undo refused while the rules are broken names a set: %v", r)
	}
	f.rules.broken.Store(false)
	f.rules.put(registryRules())
	if err := f.gate.Undo(context.Background(), change.ID, changes.Admin{ID: "admin-1"}); err != nil || states["other"] != `{"name":"Other"}` {
		t.Fatalf("undo once no rule names it: %v, state %s", err, states["other"])
	}
	if r := lastRecord(t, f); r["rules_hash"] != setHash(registryRules()) {
		t.Fatalf("the undo does not name the set it was decided under: %v", r)
	}
}

// A call that moves an entity is decided where it leaves it too: the
// entities of the kitchen may be changed, but not moved out of it.
func TestAnEntityMovedWhereNoRuleAllowsItIsRefused(t *testing.T) {
	t.Parallel()
	f, states := registries(t, registryRules())
	for args, want := range map[string]bool{
		`{"id":"light.kitchen","name":"K"}`:                       true,
		`{"id":"light.kitchen","name":"K","area":"kitchen"}`:      true,
		`{"id":"light.kitchen","name":"K","area":"cellar"}`:       false,
		`{"id":"light.cellar","name":"C","area":"kitchen"}`:       false,
		`{"id":"light.kitchen","name":"K","area":null}`:           false,
		`{"id":"light.kitchen","name":"K","area":"no_such_area"}`: false,
	} {
		out := f.call(t, localClient, "entity_set", args)
		if out.Waiting != want || out.Allowed {
			t.Errorf("%s: %+v, want waiting %t", args, out, want)
		}
	}
	if states["light.kitchen"] != `{"name":"Kitchen ceiling"}` {
		t.Fatalf("an entity was changed without an approval: %s", states["light.kitchen"])
	}
	// Moved out of the kitchen while the approval waited, the entity is
	// not changed.
	f, states = registries(t, registryRules())
	args := `{"id":"light.kitchen","name":"K"}`
	f.call(t, localClient, "entity_set", args)
	f.decide(t, true)
	f.home.moveTo("light.kitchen", "cellar")
	if out := f.call(t, localClient, "entity_set", args); out.Allowed || states["light.kitchen"] != `{"name":"Kitchen ceiling"}` {
		t.Fatalf("an entity moved out of the kitchen after the approval was changed: %+v", out)
	}
	if r := lastRecord(t, f); r["result"] != "refused: no rule allows it" || len(f.approvals.Pending()) != 0 {
		t.Fatalf("record = %v", r)
	}
}

// An area is decided on its floor before and after, and a creation on the
// floor it is given. The owner is told that the entities move along.
func TestAnAreaIsDecidedOnItsFloorBeforeAndAfter(t *testing.T) {
	t.Parallel()
	ground := append(defaultRules(), rules.Rule{
		ID: "ground-floor", Enabled: true, Clients: localOnly, Subject: rules.Selector{Floors: []string{"ground"}},
		Classes: []rules.Class{rules.Configure(string(catalog.KindArea))}, Effect: rules.Ask,
	})
	f, _ := registries(t, ground)
	for _, c := range []struct {
		tool, args string
		want       bool
	}{
		{"area_set", `{"id":"kitchen","name":"K"}`, true},
		{"area_set", `{"id":"cellar","name":"C"}`, false},
		{"area_set", `{"id":"kitchen","name":"K","floor":"basement"}`, false},
		{"area_set", `{"id":"cellar","name":"C","floor":"ground"}`, false},
		{"area_new", `{"name":"G","floor":"ground"}`, true},
		{"area_new", `{"name":"G"}`, false},
	} {
		if out := f.call(t, localClient, c.tool, c.args); out.Waiting != c.want || out.Allowed {
			t.Errorf("%s %s: %+v, want waiting %t", c.tool, c.args, out, c.want)
		}
	}

	f, _ = registries(t, registryRules())
	f.call(t, localClient, "area_set", `{"id":"kitchen","name":"K","floor":"basement"}`)
	if note := f.approvals.Pending()[0].Change.Note; note != phrase.AreaFloorMoves {
		t.Fatalf("the owner is not told that the entities move along: %d", note)
	}
}

// A plan that changes another object than the arguments name, the one the
// rules decided, is refused before anything is parked.
func TestAPlanThatChangesAnotherObjectThanWasDecidedIsRefused(t *testing.T) {
	t.Parallel()
	f, states := registries(t, registryRules())
	out := f.call(t, localClient, "entity_set", `{"id":"light.kitchen","object":"light.cellar","name":"C"}`)
	if out.Waiting || out.Allowed || len(f.approvals.Pending()) != 0 || states["light.cellar"] != `{"name":"Cellar"}` {
		t.Fatalf("call = %+v", out)
	}
	if r := lastRecord(t, f); r["decision"] != "undeclared_change" {
		t.Fatalf("record = %v", r)
	}
}

// ha-airlock's own App is changed and controlled by no call, whatever a
// rule says; a read of it is not refused by that. Where its slug is not
// known, no entity is changed or controlled at all.
func TestTheOwnAppIsNeverControlledOrChanged(t *testing.T) {
	t.Parallel()
	open := with(registryRules(), rules.Allow, rules.Control, rules.Configure(string(catalog.KindEntity)))
	f, states := registries(t, open)
	for tool, args := range map[string]string{
		"switch_turn_off": `{"entity_id":"switch.ha_airlock"}`,
		"entity_set":      `{"id":"switch.ha_airlock","name":"x"}`,
	} {
		out := f.call(t, localClient, tool, args)
		if out.Allowed || out.Waiting || len(f.home.called()) != 0 || states["switch.ha_airlock"] != `{"name":"ha-airlock"}` {
			t.Fatalf("%s on the App's own entity: %+v", tool, out)
		}
		if r := lastRecord(t, f); r["decision"] != "own_app" {
			t.Fatalf("%s: record = %v", tool, r)
		}
	}
	if out := f.call(t, localClient, "switch_turn_off", `{"entity_id":"light.kitchen"}`); out.Allowed {
		t.Fatalf("a light through the switch tool: %+v", out)
	}

	g := gate.New(gate.Config{
		End:   endNone,
		Audit: openLog(t, f), Core: f.home, Timeout: 5 * time.Second, Tools: catalog.All(), Rules: f.rules,
	})
	f.gate = g
	if out := f.call(t, localClient, "light_turn_on", kitchenOn); out.Allowed || out.Waiting {
		t.Fatalf("control without the App's slug: %+v", out)
	}
	if r := lastRecord(t, f); r["decision"] != "own_app_unknown" {
		t.Fatalf("record = %v", r)
	}
	f.gate = gate.New(gate.Config{
		End:   endNone,
		Audit: openLog(t, f), Core: f.home, Timeout: 5 * time.Second, Rules: f.rules,
		Tools: append(registryTools(states), catalog.All()...), Approvals: f.approvals, Journal: f.journal,
	})
	for tool, args := range map[string]string{"area_new": `{"name":"G"}`, "label_set": `{"id":"other","name":"O"}`} {
		if out := f.call(t, localClient, tool, args); out.Allowed || out.Waiting {
			t.Fatalf("%s without the App's slug: %+v", tool, out)
		}
		if r := lastRecord(t, f); r["decision"] != "own_app_unknown" {
			t.Fatalf("%s: record = %v", tool, r)
		}
	}
	if out := f.call(t, localClient, "system_log_list", `{}`); !out.Allowed {
		t.Fatalf("a diagnosis without the App's slug: %+v", out)
	}
}

// A group passes control on to its members, which no rule was asked
// about; the App's own switch could be one of them. No group is
// controlled, whatever a rule says.
func TestAGroupIsNotControlled(t *testing.T) {
	t.Parallel()
	f := newFixture(t, with(defaultRules(), rules.Allow, rules.Control))
	out := f.call(t, localClient, "switch_turn_off", `{"entity_id":"switch.all_lights"}`)
	if out.Allowed || out.Waiting || len(f.home.called()) != 0 {
		t.Fatalf("a group was controlled: %+v", out)
	}
	if r := lastRecord(t, &f); r["decision"] != "forwards" {
		t.Fatalf("record = %v", r)
	}
	// The same rule lets a switch that is no group run.
	f.home.mu.Lock()
	f.home.labels["switch.ha_airlock_test"] = []string{}
	f.home.mu.Unlock()
	if out := f.call(t, localClient, "switch_turn_off", `{"entity_id":"switch.ha_airlock_test"}`); !out.Allowed {
		t.Fatalf("a switch that is no group: %+v", out)
	}
}

// A call that moves an entity into an area is placed twice, where the
// entity is and where the call would leave it. Where only the second
// placement fails — the entity has no registry entry, or the area is not
// in the registry — a client that no rule lets change entities is refused
// by the rules, in the words it is told for an entity that does not exist:
// the refusal does not tell it which entities have an entry or which areas
// exist. Where a rule would let the call go on, the move that cannot be
// placed stops it as unresolved, and nothing waits for the owner.
func TestAMoveThatCannotBePlacedIsRefusedByTheRulesFirst(t *testing.T) {
	t.Parallel()
	moves := map[string]string{
		"an entity without a registry entry": `{"id":"light.yaml","area":"kitchen"}`,
		"an area the registry does not hold": `{"id":"light.cellar","area":"nowhere"}`,
	}
	f, _ := registries(t, defaultRules())
	missing := f.call(t, localClient, "entity_set", `{"id":"light.unknown","name":"x"}`)
	if missing.Allowed || missing.Waiting || lastRecord(t, f)["decision"] != "deny" {
		t.Fatalf("an entity that does not exist: %+v, record %v", missing, lastRecord(t, f))
	}
	for name, args := range moves {
		out := f.call(t, localClient, "entity_set", args)
		r := lastRecord(t, f)
		if out.Allowed || out.Waiting || out.Message != missing.Message || r["decision"] != "deny" || r["result"] != "refused: no rule allows it" {
			t.Errorf("no rule, %s: %+v, record %v; want the refusal of an entity that does not exist, %q", name, out, r, missing.Message)
		}
	}

	f, _ = registries(t, with(defaultRules(), rules.Ask, rules.Configure(string(catalog.KindEntity))))
	for name, args := range moves {
		out := f.call(t, localClient, "entity_set", args)
		if r := lastRecord(t, f); out.Allowed || out.Waiting || r["decision"] != "unresolved" {
			t.Errorf("an asking rule, %s: %+v, record %v; want unresolved", name, out, r)
		}
	}
	if len(f.approvals.Pending()) != 0 || len(f.home.called()) != 0 {
		t.Errorf("%d requests wait, %d services called; want none", len(f.approvals.Pending()), len(f.home.called()))
	}
}

// rule returns a rule for every client over the subject, of the effect
// for the class.
func rule(id string, subject rules.Selector, class rules.Class, effect rules.Effect) rules.Rule {
	return rules.Rule{ID: id, Enabled: true, Subject: subject, Classes: []rules.Class{class}, Effect: effect}
}

// An area id Home Assistant does not hold is, to the rules, an area with
// nothing but its id: a client that no rule lets change areas is refused
// in the words of an area that exists, a rule over a floor does not match
// it, and a rule that names it decides it. Where a rule would let the call
// go on, the absent area stops it as unresolved, and nothing waits.
func TestAnAreaThatDoesNotExistIsRefusedByTheRulesFirst(t *testing.T) {
	t.Parallel()
	area := rules.Configure(string(catalog.KindArea))
	f, _ := registries(t, defaultRules())
	present := f.call(t, localClient, "area_set", `{"id":"kitchen","name":"K"}`)
	if r := lastRecord(t, f); present.Allowed || present.Waiting || r["decision"] != "deny" || r["result"] != "refused: no rule allows it" {
		t.Fatalf("an area that exists, no rule: %+v, record %v", present, r)
	}
	out := f.call(t, localClient, "area_set", `{"id":"nowhere","name":"N"}`)
	if r := lastRecord(t, f); out.Allowed || out.Waiting || out.Message != present.Message || r["decision"] != "deny" || r["result"] != "refused: no rule allows it" {
		t.Errorf("an area that does not exist, no rule: %+v, record %v; want %q", out, r, present.Message)
	}

	f, _ = registries(t, append(defaultRules(), rule("ground-floor", rules.Selector{Floors: []string{"ground"}}, area, rules.Ask)))
	for _, args := range []string{`{"id":"nowhere","name":"N"}`, `{"id":"nowhere","name":"N","floor":"ground"}`} {
		if out := f.call(t, localClient, "area_set", args); out.Allowed || out.Waiting || lastRecord(t, f)["decision"] != "deny" {
			t.Errorf("a floor rule, %s: %+v, record %v; want deny", args, out, lastRecord(t, f))
		}
	}

	f, _ = registries(t, append(with(defaultRules(), rules.Allow, area), rule("deny-nowhere", rules.Selector{Areas: []string{"nowhere"}}, area, rules.Deny)))
	out = f.call(t, localClient, "area_set", `{"id":"nowhere","name":"N"}`)
	if r := lastRecord(t, f); out.Allowed || out.Waiting || r["decision"] != "deny" || !strings.Contains(fmt.Sprint(r["rules"]), "deny-nowhere") {
		t.Errorf("a rule that denies the absent area: %+v, record %v; want deny by deny-nowhere", out, r)
	}

	// Moved onto a floor a rule denies, the absent area is decided where
	// the call would leave it too.
	f, _ = registries(t, append(with(defaultRules(), rules.Allow, area), rule("deny-ground", rules.Selector{Floors: []string{"ground"}}, area, rules.Deny)))
	out = f.call(t, localClient, "area_set", `{"id":"nowhere","name":"N","floor":"ground"}`)
	if r := lastRecord(t, f); out.Allowed || out.Waiting || r["decision"] != "deny" || !strings.Contains(fmt.Sprint(r["rules"]), "deny-ground") {
		t.Errorf("an absent area moved onto a floor a rule denies: %+v, record %v; want deny by deny-ground", out, r)
	}

	f, _ = registries(t, append(defaultRules(), rule("ask-nowhere", rules.Selector{Areas: []string{"nowhere"}}, area, rules.Ask)))
	out = f.call(t, localClient, "area_set", `{"id":"nowhere","name":"N"}`)
	if r := lastRecord(t, f); out.Allowed || out.Waiting || r["decision"] != "unresolved" || len(f.approvals.Pending()) != 0 {
		t.Errorf("a rule that asks about the absent area: %+v, record %v, %d waiting; want unresolved, none waiting", out, r, len(f.approvals.Pending()))
	}
}

// A move into an area Home Assistant does not hold is decided as a move
// into an area that holds nothing but its id: where the rule covers the
// entity only where it is, the client is refused in the words of a move
// into an area that exists; where it covers the entity anywhere, the
// absent area stops the call as unresolved; and a rule that names the
// absent area decides it.
func TestAMoveIntoAnAreaThatDoesNotExistIsDecidedAsIntoOneNoRuleCovers(t *testing.T) {
	t.Parallel()
	entity := rules.Configure(string(catalog.KindEntity))
	f, _ := registries(t, append(defaultRules(), rule("cellar", rules.Selector{Areas: []string{"cellar"}}, entity, rules.Ask)))
	present := f.call(t, localClient, "entity_set", `{"id":"light.cellar","area":"kitchen"}`)
	if r := lastRecord(t, f); present.Allowed || present.Waiting || r["decision"] != "deny" {
		t.Fatalf("a move into an area no rule covers: %+v, record %v", present, r)
	}
	out := f.call(t, localClient, "entity_set", `{"id":"light.cellar","area":"nowhere"}`)
	if r := lastRecord(t, f); out.Allowed || out.Waiting || out.Message != present.Message || r["decision"] != "deny" {
		t.Errorf("a move into an area that does not exist: %+v, record %v; want %q", out, r, present.Message)
	}

	lights := rule("lights", rules.Selector{Domains: []string{"light"}}, entity, rules.Ask)
	f, _ = registries(t, append(defaultRules(), lights))
	out = f.call(t, localClient, "entity_set", `{"id":"light.cellar","area":"nowhere"}`)
	if r := lastRecord(t, f); out.Allowed || out.Waiting || r["decision"] != "unresolved" || len(f.approvals.Pending()) != 0 {
		t.Errorf("a rule over the domain: %+v, record %v, %d waiting; want unresolved, none waiting", out, r, len(f.approvals.Pending()))
	}

	f, _ = registries(t, append(defaultRules(), lights, rule("deny-nowhere", rules.Selector{Areas: []string{"nowhere"}}, entity, rules.Deny)))
	out = f.call(t, localClient, "entity_set", `{"id":"light.cellar","area":"nowhere"}`)
	if r := lastRecord(t, f); out.Allowed || out.Waiting || r["decision"] != "deny" || !strings.Contains(fmt.Sprint(r["rules"]), "deny-nowhere") {
		t.Errorf("a rule that denies the absent area: %+v, record %v; want deny by deny-nowhere", out, r)
	}
}

// A move is placed over the one read of the entity's registry entry that
// places it where it is. When that read fails, the registries cannot be
// read: the call is unresolved before the rules, as any other read error.
// Failing only a later read, the fixture shows the move is decided where
// it reads.
func TestAMoveWhoseReadFailsIsUnresolvedBeforeTheRules(t *testing.T) {
	t.Parallel()
	for from, want := range map[int]string{1: "unresolved", 2: "deny"} {
		f, _ := registries(t, defaultRules())
		f.home.mu.Lock()
		f.home.failFrom = map[string]int{"config/entity_registry/get": from}
		f.home.mu.Unlock()
		out := f.call(t, localClient, "entity_set", `{"id":"light.cellar","area":"kitchen"}`)
		if r := lastRecord(t, f); out.Allowed || out.Waiting || r["decision"] != want {
			t.Errorf("the registry entry failing from its read %d on: %+v, record %v; want %s", from, out, r, want)
		}
	}
}

// A move is decided over one read of the entity's registry entry: where
// the entity lies now and where the call leaves it are one state of the
// registry. An entity registered between two reads would be decided
// without the area it lies in now, and a rule that denies that area would
// not match. Here the registry answers not_found to the first read and
// holds the entity, in an area a rule denies, from the second on: the
// call is decided over the entity without an entry, which cannot be
// moved, and stops as unresolved, with nothing waiting, after one read.
// The control is the entity registered from the first read: denied.
func TestAMoveIsDecidedOnOneReadOfTheEntity(t *testing.T) {
	t.Parallel()
	entity := rules.Configure(string(catalog.KindEntity))
	set := append(defaultRules(), rule("ask-all", rules.Selector{All: true}, entity, rules.Ask),
		rule("deny-cellar", rules.Selector{Areas: []string{"cellar"}}, entity, rules.Deny))
	for appears, want := range map[int]string{2: "unresolved", 1: "deny"} {
		f, _ := registries(t, set)
		f.home.mu.Lock()
		f.home.appearsFrom = map[string]int{"light.cellar": appears}
		f.home.mu.Unlock()
		out := f.call(t, localClient, "entity_set", `{"id":"light.cellar","area":"kitchen"}`)
		r := lastRecord(t, f)
		if out.Allowed || out.Waiting || r["decision"] != want || len(f.approvals.Pending()) != 0 {
			t.Errorf("registered from read %d: %+v, record %v, %d waiting; want %s, none waiting", appears, out, r, len(f.approvals.Pending()), want)
		}
		f.home.mu.Lock()
		reads := count(f.home.commands, "config/entity_registry/get")
		f.home.mu.Unlock()
		if reads != 1 {
			t.Errorf("registered from read %d: the entry was read %d times; want once", appears, reads)
		}
	}
}

// What decides a call and what shows the decision on the page read the
// same two facts; both sources of them must stay a Registry.
var (
	_ gate.Registry = (*resolve.Registries)(nil)
	_ gate.Registry = (*resolve.Snapshot)(nil)
)
