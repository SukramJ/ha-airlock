// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// helpers is the configuration two test tools change: helper_set replaces
// the helper an entity stands for, helper_new creates one.
type helpers struct {
	mu     sync.Mutex
	states map[string]string
	plans  int
	// journalled is how many changes the journal held when the last write
	// was made.
	journalled int
	fail       error
	// holds, if set, is what Home Assistant stores for a write in place of
	// the state it was sent, as it does where a field has a default.
	holds string
	// unreadable makes reading the state after a write fail.
	unreadable bool
	// restored are the fields of a deleted entry Home Assistant gives
	// helper_new back, as its read-back reports them; none by default.
	restored []string
	// failBack makes a deletion fail, as the take-back of a creation is.
	failBack bool
}

// readBack is helper_new's read-back of what Home Assistant registered.
func (h *helpers) readBack(context.Context, catalog.Core, string) ([]string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.restored, nil
}

// left reads the state an object is in, as the state a write left.
func (h *helpers) left(_ context.Context, _ catalog.Core, object string) (json.RawMessage, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.unreadable {
		return nil, errors.New("home assistant does not answer")
	}
	return json.RawMessage(h.states[object]), nil
}

func (h *helpers) state(entity string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.states[entity]
}

func (h *helpers) set(entity, state string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.states[entity] = state
}

func (h *helpers) tools(f *fixture) []catalog.Tool {
	decode := func(args json.RawMessage) (entity, after string, err error) {
		var in struct {
			EntityID string `json:"entity_id"`
			Name     string `json:"name"`
		}
		if err := json.Unmarshal(args, &in); err != nil {
			return "", "", err
		}
		state, err := json.Marshal(map[string]string{"name": in.Name})
		return in.EntityID, string(state), err
	}
	write := func(entity, after string) func(context.Context, catalog.Core) (string, json.RawMessage, error) {
		return func(context.Context, catalog.Core) (string, json.RawMessage, error) {
			h.mu.Lock()
			defer h.mu.Unlock()
			h.journalled = len(f.journal.List())
			if h.fail != nil {
				return "", nil, h.fail
			}
			h.states[entity] = after
			if h.holds != "" {
				h.states[entity] = h.holds
			}
			return entity, json.RawMessage(`{"password":"` + secretInResult + `","done":true}`), nil
		}
	}
	// replace plans putting the object into the given state; an empty
	// state deletes it.
	replace := func(object string, state json.RawMessage) (catalog.Change, error) {
		h.mu.Lock()
		defer h.mu.Unlock()
		present, ok := h.states[object]
		if !ok {
			return catalog.Change{}, errors.New("there is no such helper")
		}
		apply := write(object, string(state))
		if len(state) == 0 {
			apply = func(context.Context, catalog.Core) (string, json.RawMessage, error) {
				h.mu.Lock()
				defer h.mu.Unlock()
				if h.failBack {
					return "", nil, errors.New("home assistant refused the deletion")
				}
				delete(h.states, object)
				return object, json.RawMessage(`{}`), nil
			}
		}
		var left func(context.Context, catalog.Core, string) (json.RawMessage, error)
		if len(state) != 0 {
			left = h.left
		}
		return catalog.Change{Sentence: phrase.Sentence{Form: phrase.Run, Object: "take_back"}, Object: object, Before: json.RawMessage(present), After: state, Apply: apply, Left: left}, nil
	}
	named := catalog.Subjects{Source: catalog.SourceNamed, Of: rules.TargetEntity, Named: func(args json.RawMessage) ([]string, error) {
		entity, _, err := decode(args)
		return []string{entity}, err
	}}
	class := rules.Configure(string(catalog.KindHelper))
	return []catalog.Tool{
		{
			Name: "helper_drop", Tier: catalog.R2, Kind: catalog.KindHelper, Class: class, Subjects: named,
			Plan: func(_ context.Context, _ catalog.Core, args json.RawMessage) (catalog.Change, error) {
				entity, _, err := decode(args)
				if err != nil {
					return catalog.Change{}, err
				}
				return replace(entity, nil)
			},
			// A deletion is taken back by creating the helper again; Home
			// Assistant registers its entity without labels.
			Revert: func(_ context.Context, _ catalog.Core, rec catalog.Recorded) (catalog.Change, error) {
				h.mu.Lock()
				defer h.mu.Unlock()
				if _, ok := h.states[rec.Object]; ok {
					return catalog.Change{}, errors.New("it exists again")
				}
				return catalog.Change{Sentence: phrase.Sentence{Form: phrase.Run, Object: "create_again"}, After: rec.Before, Apply: func(context.Context, catalog.Core) (string, json.RawMessage, error) {
					h.mu.Lock()
					defer h.mu.Unlock()
					h.states[rec.Object] = string(rec.Before)
					f.home.setLabels(rec.Object)
					return rec.Object, json.RawMessage(`{}`), nil
				}}, nil
			},
		},
		{
			Name: "helper_set", Tier: catalog.R2, Kind: catalog.KindHelper, Class: class, Subjects: named,
			Revert: func(_ context.Context, _ catalog.Core, rec catalog.Recorded) (catalog.Change, error) {
				return replace(rec.Object, rec.Before)
			},
			Plan: func(_ context.Context, _ catalog.Core, args json.RawMessage) (catalog.Change, error) {
				entity, after, err := decode(args)
				if err != nil {
					return catalog.Change{}, err
				}
				h.mu.Lock()
				defer h.mu.Unlock()
				h.plans++
				before, ok := h.states[entity]
				if !ok {
					return catalog.Change{}, errors.New("there is no such helper")
				}
				return catalog.Change{
					Sentence: phrase.Sentence{Form: phrase.Change, Noun: phrase.Noun{English: "helper", Article: "a", German: "Helfer", Gender: phrase.Masculine}, Object: entity}, Object: entity, Name: "Guests",
					Before: json.RawMessage(before), After: json.RawMessage(after), Apply: write(entity, after), Left: h.left,
				}, nil
			},
		},
		{
			Name: "helper_new", Tier: catalog.R2, Kind: catalog.KindHelper, Class: class,
			Subjects: catalog.Subjects{Source: catalog.SourceCreated, Creates: "input_boolean"},
			Revert: func(_ context.Context, _ catalog.Core, rec catalog.Recorded) (catalog.Change, error) {
				return replace(rec.Object, nil)
			},
			Plan: func(_ context.Context, _ catalog.Core, args json.RawMessage) (catalog.Change, error) {
				_, after, err := decode(args)
				if err != nil {
					return catalog.Change{}, err
				}
				apply := write("input_boolean.new", after)
				return catalog.Change{
					Sentence: phrase.Sentence{Form: phrase.Create, Noun: phrase.Noun{English: "helper", Article: "a", German: "Helfer", Gender: phrase.Masculine}}, After: json.RawMessage(after),
					Restored: h.readBack,
					Apply: func(ctx context.Context, core catalog.Core) (string, json.RawMessage, error) {
						// Home Assistant registers the entity of a new helper.
						f.home.setLabels("input_boolean.new", "kitchen")
						return apply(ctx, core)
					},
				}, nil
			},
		},
	}
}

// changing returns a fixture whose Home Assistant holds one helper the
// rules of changeRules open, input_boolean.guest, and one they do not,
// input_boolean.private.
func changing(t *testing.T, set []rules.Rule) (*fixture, *helpers) {
	t.Helper()
	return changingLogged(t, nil, set)
}

// changingLogged is changing whose gate appends through wrap, as
// newLoggedFixture.
func changingLogged(t *testing.T, wrap func(gate.Appender) gate.Appender, set []rules.Rule, extra ...catalog.Tool) (*fixture, *helpers) {
	t.Helper()
	h := &helpers{states: map[string]string{
		"input_boolean.guest":   `{"name":"Guests"}`,
		"input_boolean.private": `{"name":"Private"}`,
	}}
	var f fixture
	f = newLoggedFixture(t, wrap, set, append(h.tools(&f), extra...)...)
	f.home.setLabels("input_boolean.guest", "airlock")
	f.home.setLabels("input_boolean.private", "kitchen")
	return &f, h
}

const setGuest = `{"entity_id":"input_boolean.guest","name":"Visitors"}`

func TestChangeWaitsWithItsDifferenceAndIsMadeAfterApproval(t *testing.T) {
	t.Parallel()
	f, h := changing(t, changeRules())

	if out := f.call(t, localClient, "helper_set", setGuest); !out.Waiting || out.Allowed || h.state("input_boolean.guest") != `{"name":"Guests"}` {
		t.Fatalf("first call = %+v, state %s", out, h.state("input_boolean.guest"))
	}
	pending := f.approvals.Pending()
	if len(pending) != 1 || pending[0].Change == nil {
		t.Fatalf("pending = %+v", pending)
	}
	shown := pending[0].Change
	if shown.Kind != "helper" || shown.Object != "input_boolean.guest" || shown.Name != "Guests" ||
		string(shown.Before) != `{"name":"Guests"}` || string(shown.After) != `{"name":"Visitors"}` || shown.Note != phrase.None ||
		pending[0].Sentence.In(phrase.English) != "Change the helper input_boolean.guest" {
		t.Fatalf("the owner is shown %+v, %q", shown, pending[0].Sentence.In(phrase.English))
	}
	if len(f.journal.List()) != 0 {
		t.Fatal("a change was journalled before it was approved")
	}
	f.decide(t, true)

	out := f.call(t, localClient, "helper_set", setGuest)
	if !out.Allowed || out.Output == nil || h.state("input_boolean.guest") != `{"name":"Visitors"}` {
		t.Fatalf("call after approval = %+v, state %s", out, h.state("input_boolean.guest"))
	}
	if strings.Contains(string(out.Output), secretInResult) {
		t.Fatalf("the result of a change left unredacted: %s", out.Output)
	}
	if h.journalled != 1 {
		t.Fatalf("the journal held %d changes when the write was made, want 1", h.journalled)
	}
	journal := f.journal.List()
	if len(journal) != 1 || journal[0].Object != "input_boolean.guest" || journal[0].Kind != "helper" || journal[0].Tool != "helper_set" ||
		journal[0].Client != localClient.Client || string(journal[0].Before) != `{"name":"Guests"}` ||
		string(journal[0].After) != `{"name":"Visitors"}` || journal[0].Failed != "" {
		t.Fatalf("journal = %+v", journal)
	}
	before, _ := changes.Hash(journal[0].Before)
	after, _ := changes.Hash(journal[0].After)
	records := f.records(t)
	last, _ := records[len(records)-1]["result"].(string)
	if want := "; change " + journal[0].ID + ", before " + before + ", after " + after; !strings.HasPrefix(last, "ok: ") || !strings.HasSuffix(last, want) {
		t.Fatalf("audit result = %q, want it to end with %q", last, want)
	}
	// An update gets no label: only what ha-airlock created does.
	if got := f.home.labelsOf("input_boolean.guest"); len(got) != 1 || got[0] != "airlock" {
		t.Fatalf("labels after an update = %v", got)
	}
	// The approval was for one call.
	if out := f.call(t, localClient, "helper_set", `{"entity_id":"input_boolean.guest","name":"Guests"}`); !out.Waiting {
		t.Fatalf("a second change ran without an approval: %+v", out)
	}
}

// An approval is for replacing the state the owner was shown. If the object
// is another by the time the call is repeated, the change is not made, and
// the owner is shown the new difference.
func TestApprovalDoesNotApplyOnceTheObjectHasChanged(t *testing.T) {
	t.Parallel()
	f, h := changing(t, changeRules())
	f.call(t, localClient, "helper_set", setGuest)
	f.decide(t, true)
	h.set("input_boolean.guest", `{"name":"Renamed by hand"}`)

	out := f.call(t, localClient, "helper_set", setGuest)

	if !out.Waiting || out.Allowed || h.state("input_boolean.guest") != `{"name":"Renamed by hand"}` || len(f.journal.List()) != 0 {
		t.Fatalf("call = %+v, state %s, journal %d", out, h.state("input_boolean.guest"), len(f.journal.List()))
	}
	shown := make([]string, 0, 1)
	for _, p := range f.approvals.Pending() {
		shown = append(shown, string(p.Change.Before))
	}
	if len(shown) != 1 || shown[0] != `{"name":"Renamed by hand"}` {
		t.Fatalf("the owner is shown %v as the present state", shown)
	}
}

func TestKindNoRuleOpensIsRefusedBeforeHomeAssistantIsRead(t *testing.T) {
	t.Parallel()
	denied := append(changeRules(), rules.Rule{
		ID: "no-helpers", Enabled: true, Subject: rules.Selector{All: true},
		Classes: []rules.Class{rules.Configure(string(catalog.KindHelper))}, Effect: rules.Deny,
	})
	for name, set := range map[string][]rules.Rule{
		"no rule for the kind":  defaultRules(),
		"kind denied":           denied,
		"another kind open":     with(defaultRules(), rules.Ask, rules.Configure(string(catalog.KindScene))),
		"for the other profile": {{ID: "remote", Enabled: true, Clients: rules.Clients{Profile: rules.Names{rules.ProfileRemote}}, Subject: rules.Selector{All: true}, Classes: []rules.Class{rules.Configure(string(catalog.KindHelper))}, Effect: rules.Ask}},
	} {
		f, h := changing(t, set)
		out := f.call(t, localClient, "helper_set", setGuest)
		if out.Allowed || out.Waiting || h.plans != 0 || len(f.approvals.Pending()) != 0 {
			t.Errorf("%s: call = %+v, plans = %d", name, out, h.plans)
		}
		if r := f.records(t)[0]; r["decision"] != "deny" || !strings.HasPrefix(r["result"].(string), "refused: ") {
			t.Errorf("%s: record = %v", name, r)
		}
	}
}

func TestObjectNoRuleSelectsIsNotChanged(t *testing.T) {
	t.Parallel()
	const setPrivate = `{"entity_id":"input_boolean.private","name":"Open"}`
	f, h := changing(t, changeRules())
	out := f.call(t, localClient, "helper_set", setPrivate)
	if out.Allowed || out.Waiting || len(f.approvals.Pending()) != 0 || h.plans != 0 {
		t.Fatalf("call for an object no rule selects = %+v", out)
	}
	if r := f.records(t)[0]; r["decision"] != "deny" {
		t.Fatalf("record = %v", r)
	}

	f, h = changing(t, with(defaultRules(), rules.Allow, rules.Configure(string(catalog.KindHelper))))
	if out := f.call(t, localClient, "helper_set", setPrivate); !out.Waiting {
		t.Fatalf("with every helper open: %+v", out)
	}
	// Allowed is not approved: a change always waits for the owner.
	if h.state("input_boolean.private") != `{"name":"Private"}` {
		t.Fatal("the object was changed without an approval")
	}
}

func TestChangeIsNotMadeWhenTheJournalCannotRecordIt(t *testing.T) {
	t.Parallel()
	f, h := changing(t, changeRules())
	f.call(t, localClient, "helper_set", setGuest)
	f.decide(t, true)
	if err := os.RemoveAll(f.journalDir); err != nil {
		t.Fatal(err)
	}

	out := f.call(t, localClient, "helper_set", setGuest)

	if out.Allowed || out.Waiting || h.state("input_boolean.guest") != `{"name":"Guests"}` || !strings.Contains(out.Message, "not made") {
		t.Fatalf("call = %+v, state %s", out, h.state("input_boolean.guest"))
	}
	records := f.records(t)
	if last := records[len(records)-1]["result"]; last != "refused: the change could not be recorded in the journal" {
		t.Fatalf("audit result = %v", last)
	}
}

func TestWriteThatFailsIsNotedInTheJournal(t *testing.T) {
	t.Parallel()
	f, h := changing(t, changeRules())
	h.fail = errors.New("home assistant refused: token abcdefgh12345678abcdefgh12345678 is not valid")
	f.call(t, localClient, "helper_set", setGuest)
	f.decide(t, true)

	out := f.call(t, localClient, "helper_set", setGuest)

	if out.Output != nil || !strings.Contains(out.Message, "home assistant refused") || h.state("input_boolean.guest") != `{"name":"Guests"}` {
		t.Fatalf("call = %+v", out)
	}
	journal := f.journal.List()
	if len(journal) != 1 || !strings.Contains(journal[0].Failed, "home assistant refused") {
		t.Fatalf("journal = %+v", journal)
	}
}

// A creation is decided by the domain it creates, shown to the owner, and
// made; nothing is labelled afterwards.
func TestCreatedObjectIsMadeAndNotLabelled(t *testing.T) {
	t.Parallel()
	f, h := changing(t, changeRules())
	const create = `{"name":"Party"}`

	if out := f.call(t, localClient, "helper_new", create); !out.Waiting {
		t.Fatalf("first call = %+v", out)
	}
	shown := f.approvals.Pending()[0].Change
	if len(shown.Before) != 0 || string(shown.After) != `{"name":"Party"}` || shown.Object != "" || shown.Note != phrase.None {
		t.Fatalf("the owner is shown %+v", shown)
	}
	f.decide(t, true)

	if out := f.call(t, localClient, "helper_new", create); !out.Allowed || h.state("input_boolean.new") != `{"name":"Party"}` {
		t.Fatalf("call after approval = %+v", out)
	}
	if got := f.home.labelsOf("input_boolean.new"); len(got) != 1 || got[0] != "kitchen" || len(f.home.updates) != 0 {
		t.Fatalf("labels of the new object = %v, registry writes %v; want only what Home Assistant gave it", got, f.home.updates)
	}
	if journal := f.journal.List(); len(journal) != 1 || journal[0].Object != "input_boolean.new" || len(journal[0].Before) != 0 {
		t.Fatalf("journal = %+v", journal)
	}
}

func TestChangeAboveTheBoundIsRefusedNotCut(t *testing.T) {
	t.Parallel()
	f, _ := changing(t, changeRules())
	args := `{"entity_id":"input_boolean.guest","name":"` + strings.Repeat("x", approval.MaxDifferenceBytes) + `"}`

	out := f.call(t, localClient, "helper_set", args)

	if out.Allowed || out.Waiting || len(f.approvals.Pending()) != 0 {
		t.Fatalf("call = %+v", out)
	}
	if r := f.records(t)[0]; r["decision"] != "too_large" {
		t.Fatalf("record = %v", r)
	}
}

// A tool of tier R2 changes something through its plan only. One without a
// plan, or with another way to run, is refused whatever the policy says.
func TestToolOfR2ThatDoesNotDeclareItsChangeIsRefused(t *testing.T) {
	t.Parallel()
	ran := false
	run := func(context.Context, catalog.Core, json.RawMessage) (json.RawMessage, error) {
		ran = true
		return json.RawMessage(`{}`), nil
	}
	plan := func(context.Context, catalog.Core, json.RawMessage) (catalog.Change, error) {
		return catalog.Change{Sentence: phrase.Sentence{Form: phrase.Run, Object: "x"}, After: json.RawMessage(`{}`), Apply: func(context.Context, catalog.Core) (string, json.RawMessage, error) {
			ran = true
			return "", json.RawMessage(`{}`), nil
		}}, nil
	}
	back := func(context.Context, catalog.Core, catalog.Recorded) (catalog.Change, error) {
		return catalog.Change{}, nil
	}
	cases := map[string]catalog.Tool{
		"no plan":           {Tier: catalog.R2, Kind: catalog.KindHelper, Handler: run, Revert: back},
		"no kind":           {Tier: catalog.R2, Plan: plan, Revert: back},
		"no way back":       {Tier: catalog.R2, Kind: catalog.KindHelper, Plan: plan},
		"a handler as well": {Tier: catalog.R2, Kind: catalog.KindHelper, Plan: plan, Revert: back, Handler: run},
		"an action as well": {Tier: catalog.R2, Kind: catalog.KindHelper, Plan: plan, Revert: back, Act: func(json.RawMessage, catalog.Facts) (catalog.Action, error) { return catalog.Action{}, nil }},
		"a plan that is empty": {Tier: catalog.R2, Kind: catalog.KindHelper, Revert: back, Plan: func(context.Context, catalog.Core, json.RawMessage) (catalog.Change, error) {
			return catalog.Change{Sentence: phrase.Sentence{Form: phrase.Run, Object: "x"}}, nil
		}},
	}
	for name, tool := range cases {
		tool.Name, tool.Class = "odd", rules.Configure(string(catalog.KindHelper))
		tool.Subjects = catalog.Subjects{Source: catalog.SourceCreated, Creates: "input_boolean"}
		f := newFixture(t, changeRules(), tool)
		out := f.call(t, localClient, "odd", `{}`)
		if out.Allowed || out.Waiting || ran {
			t.Errorf("%s: call = %+v, ran = %t", name, out, ran)
		}
		if r := f.records(t)[0]; r["decision"] != "undeclared_change" {
			t.Errorf("%s: record = %v", name, r)
		}
	}
}

func TestNoConfigurationIsChangedWithoutAJournal(t *testing.T) {
	t.Parallel()
	f, h := changing(t, changeRules())
	without := gate.New(gate.Config{
		End:   endNone,
		Audit: unrecorded{}, Core: f.home, Tools: h.tools(f),
		Timeout: 5 * time.Second, Approvals: f.approvals, Rules: f.rules, App: testSlug,
	})

	out, err := without.Call(context.Background(), localClient, "helper_set", json.RawMessage(setGuest))

	if err != nil || out.Allowed || out.Waiting || h.plans != 0 || !strings.Contains(out.Message, "makes none") {
		t.Fatalf("call = %+v, %v, plans = %d", out, err, h.plans)
	}
}

// unrecorded is an audit log that keeps nothing.
type unrecorded struct{}

func (unrecorded) Append(context.Context, audit.Entry) (audit.Receipt, error) {
	return audit.Receipt{}, nil
}

// made runs one change through approval and returns its journal entry.
func made(t *testing.T, f *fixture, tool, args string) changes.Change {
	t.Helper()
	f.call(t, localClient, tool, args)
	f.decide(t, true)
	if out := f.call(t, localClient, tool, args); !out.Allowed || out.Output == nil {
		t.Fatalf("%s did not run: %+v", tool, out)
	}
	return f.journal.List()[0]
}

// What a tool says of one change is shown in place of the kind's own
// remark, and the identity it states reaches the journal and the undo.
func TestAChangeCarriesItsNoteAndItsIdentity(t *testing.T) {
	t.Parallel()
	var undone catalog.Recorded
	f, _ := changingLogged(t, nil, changeRules(), catalog.Tool{
		Name: "helper_narrow", Tier: catalog.R2, Kind: catalog.KindHelper, Class: rules.Configure(string(catalog.KindHelper)),
		Subjects: catalog.Subjects{Source: catalog.SourceNamed, Of: rules.TargetEntity, Named: func(json.RawMessage) ([]string, error) {
			return []string{"input_boolean.guest"}, nil
		}},
		Plan: func(context.Context, catalog.Core, json.RawMessage) (catalog.Change, error) {
			return catalog.Change{
				Sentence: phrase.Sentence{Form: phrase.Run, Object: "narrow"}, Object: "input_boolean.guest",
				Identity: "entry/guest", Note: phrase.HelperValueMoves,
				Before: json.RawMessage(`{"max":10}`), After: json.RawMessage(`{"max":5}`),
				Apply: func(context.Context, catalog.Core) (string, json.RawMessage, error) {
					return "input_boolean.guest", json.RawMessage(`{}`), nil
				},
			}, nil
		},
		Revert: func(_ context.Context, _ catalog.Core, rec catalog.Recorded) (catalog.Change, error) {
			undone = rec
			return catalog.Change{}, errors.New("enough")
		},
	})
	if out := f.call(t, localClient, "helper_narrow", `{}`); !out.Waiting {
		t.Fatalf("first call = %+v", out)
	}
	if note := f.approvals.Pending()[0].Change.Note; note != phrase.HelperValueMoves {
		t.Errorf("note = %v", note)
	}
	f.decide(t, true)
	if out := f.call(t, localClient, "helper_narrow", `{}`); !out.Allowed {
		t.Fatalf("call after approval = %+v", out)
	}
	change := f.journal.List()[0]
	_ = f.gate.Undo(context.Background(), change.ID, changes.Admin{ID: "admin-1"})
	if change.Identity != "entry/guest" || undone.Identity != "entry/guest" {
		t.Errorf("the journal holds the identity %q, the undo was given %q", change.Identity, undone.Identity)
	}
}

func lastRecord(t *testing.T, f *fixture) map[string]any {
	t.Helper()
	records := f.records(t)
	return records[len(records)-1]
}

func TestUndoWritesTheStateBeforeBackOnceAndIsRecorded(t *testing.T) {
	t.Parallel()
	f, h := changing(t, changeRules())
	change := made(t, f, "helper_set", setGuest)

	if err := f.gate.Undo(context.Background(), change.ID, changes.Admin{ID: "admin-1"}); err != nil {
		t.Fatalf("undo: %v", err)
	}

	if h.state("input_boolean.guest") != `{"name":"Guests"}` {
		t.Fatalf("state after the undo = %s", h.state("input_boolean.guest"))
	}
	if got, _ := f.journal.Get(change.ID); got.Undone == nil || got.Undone.By != "admin-1" {
		t.Fatalf("journal after the undo = %+v", got)
	}
	r := lastRecord(t, f)
	if r["event"] != "change_undone" || r["approver"] != "admin-1" || r["tool"] != "helper_set" || r["client"] != localClient.Client ||
		r["result"] != "ok: change "+change.ID+" undone, object input_boolean.guest" {
		t.Fatalf("audit record = %v", r)
	}

	h.set("input_boolean.guest", `{"name":"Visitors"}`)
	if err := f.gate.Undo(context.Background(), change.ID, changes.Admin{ID: "admin-1"}); !errors.Is(err, changes.ErrUndone) {
		t.Fatalf("second undo: %v", err)
	}
	if h.state("input_boolean.guest") != `{"name":"Visitors"}` {
		t.Fatal("a change was undone twice")
	}
}

// An undo is for the object as the change left it. If someone has changed
// it since, writing the earlier state back would undo their work too.
func TestUndoWritesNothingIfTheObjectHasChangedSince(t *testing.T) {
	t.Parallel()
	f, h := changing(t, changeRules())
	change := made(t, f, "helper_set", setGuest)
	h.set("input_boolean.guest", `{"name":"Renamed by hand"}`)

	err := f.gate.Undo(context.Background(), change.ID, changes.Admin{ID: "admin-1"})

	if !errors.Is(err, gate.ErrChangedSince) || h.state("input_boolean.guest") != `{"name":"Renamed by hand"}` {
		t.Fatalf("undo: %v, state %s", err, h.state("input_boolean.guest"))
	}
	if got, _ := f.journal.Get(change.ID); got.Undone != nil {
		t.Fatal("the journal says the change was undone")
	}
	r := lastRecord(t, f)
	if result, _ := r["result"].(string); r["event"] != "change_not_undone" || !strings.HasPrefix(result, "not undone: ") {
		t.Fatalf("audit record = %v", r)
	}
}

// Home Assistant may hold another state than it was sent: a default filled
// in, a number in another form. The journal keeps the state read back, and
// the undo compares against that one.
func TestUndoComparesAgainstTheStateHomeAssistantHeldAfterTheChange(t *testing.T) {
	t.Parallel()
	f, h := changing(t, changeRules())
	const held = `{"name":"Visitors","step":1}`
	h.holds = held
	change := made(t, f, "helper_set", setGuest)

	if got, _ := f.journal.Get(change.ID); string(got.After) != `{"name":"Visitors"}` || string(got.Left) != held {
		t.Fatalf("journal: asked for %s, read back %s", got.After, got.Left)
	}
	h.mu.Lock()
	h.holds = ""
	h.mu.Unlock()
	if err := f.gate.Undo(context.Background(), change.ID, changes.Admin{ID: "admin-1"}); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if h.state("input_boolean.guest") != `{"name":"Guests"}` {
		t.Fatalf("state after the undo = %s", h.state("input_boolean.guest"))
	}
}

// If the state cannot be read back, the change stands, the audit record
// says so, and the journal keeps the state that was asked for.
func TestChangeWhoseStateCannotBeReadBackIsStillRecorded(t *testing.T) {
	t.Parallel()
	f, h := changing(t, changeRules())
	h.unreadable = true
	change := made(t, f, "helper_set", setGuest)

	if got, _ := f.journal.Get(change.ID); got.Left != nil || got.Failed != "" || string(got.Held()) != `{"name":"Visitors"}` {
		t.Fatalf("journal = %+v", got)
	}
	if result, _ := lastRecord(t, f)["result"].(string); !strings.Contains(result, "could not be read back") {
		t.Fatalf("audit result = %q", result)
	}
}

func TestUndoOfACreationDeletesWhatWasCreated(t *testing.T) {
	t.Parallel()
	f, h := changing(t, changeRules())
	change := made(t, f, "helper_new", `{"name":"Party"}`)

	if err := f.gate.Undo(context.Background(), change.ID, changes.Admin{ID: "admin-1"}); err != nil {
		t.Fatalf("undo: %v", err)
	}

	h.mu.Lock()
	_, exists := h.states["input_boolean.new"]
	h.mu.Unlock()
	if exists {
		t.Fatal("the created object is still there")
	}
}

// A deleted object comes back as it was; nothing labels it.
func TestUndoOfADeletionCreatesTheObjectAgain(t *testing.T) {
	t.Parallel()
	f, h := changing(t, changeRules())
	change := made(t, f, "helper_drop", `{"entity_id":"input_boolean.guest"}`)

	if err := f.gate.Undo(context.Background(), change.ID, changes.Admin{ID: "admin-1"}); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if h.state("input_boolean.guest") != `{"name":"Guests"}` {
		t.Fatal("the helper was not created again")
	}
	if got := f.home.labelsOf("input_boolean.guest"); len(got) != 0 || len(f.home.updates) != 0 {
		t.Errorf("labels after the undo = %v, registry writes %v", got, f.home.updates)
	}
}

func TestThereIsNothingToUndoForAChangeThatWasNotMade(t *testing.T) {
	t.Parallel()
	f, h := changing(t, changeRules())
	h.fail = errors.New("home assistant refused")
	f.call(t, localClient, "helper_set", setGuest)
	f.decide(t, true)
	f.call(t, localClient, "helper_set", setGuest)
	h.mu.Lock()
	h.fail = nil
	h.mu.Unlock()
	failed := f.journal.List()[0]

	if err := f.gate.Undo(context.Background(), failed.ID, changes.Admin{ID: "admin-1"}); !errors.Is(err, gate.ErrNotMade) {
		t.Fatalf("undo of a failed change: %v", err)
	}
	if err := f.gate.Undo(context.Background(), "no-such-change", changes.Admin{ID: "admin-1"}); !errors.Is(err, changes.ErrUnknown) {
		t.Fatalf("undo of an unknown change: %v", err)
	}
	if h.state("input_boolean.guest") != `{"name":"Guests"}` {
		t.Fatal("something was written")
	}
}

// Taking a change back is the administrator's way out: it works while the
// kill switch is engaged.
func TestUndoWorksWhileTheServerIsHalted(t *testing.T) {
	t.Parallel()
	f, h := changing(t, changeRules())
	change := made(t, f, "helper_set", setGuest)
	f.halted.Store(true)

	if err := f.gate.Undo(context.Background(), change.ID, changes.Admin{ID: "admin-1"}); err != nil || h.state("input_boolean.guest") != `{"name":"Guests"}` {
		t.Fatalf("undo while halted: %v, state %s", err, h.state("input_boolean.guest"))
	}
}

// undoOnly is the command the probing helper declares for its way back
// only: a read, so that the plan of the way back may send it too.
const undoOnly = "helper_undo/list"

// declaredWrite is a write the probing helper declares.
const declaredWrite = "helper/update"

// probing returns the fixture of changing with helper_set declaring
// undoOnly for its way back, and its code sending it at the stage named:
// "plan", "apply" or "left" on the way forward, "revert" or "undo apply"
// on the way back. refused reports whether the gate refused it there.
func probing(t *testing.T, at string) (f *fixture, refused func() bool) {
	t.Helper()
	h := &helpers{states: map[string]string{"input_boolean.guest": `{"name":"Guests"}`}}
	var fx fixture
	var mu sync.Mutex
	var wasRefused bool
	probe := func(where string, ctx context.Context, core catalog.Core) {
		command := undoOnly
		switch {
		case where == "plan" && at == "plan write", where == "revert" && at == "revert write":
			command = declaredWrite
		case where != at:
			return
		}
		err := core.Call(ctx, command, nil, nil)
		mu.Lock()
		defer mu.Unlock()
		wasRefused = errors.Is(err, gate.ErrUndeclared)
	}
	wrap := func(change catalog.Change, apply, left string) catalog.Change {
		if inner := change.Apply; inner != nil {
			change.Apply = func(ctx context.Context, core catalog.Core) (string, json.RawMessage, error) {
				probe(apply, ctx, core)
				return inner(ctx, core)
			}
		}
		if inner := change.Left; inner != nil {
			change.Left = func(ctx context.Context, core catalog.Core, object string) (json.RawMessage, error) {
				probe(left, ctx, core)
				return inner(ctx, core, object)
			}
		}
		return change
	}
	tools := h.tools(&fx)
	for i := range tools {
		tool := &tools[i]
		if tool.Name != "helper_set" {
			continue
		}
		tool.Endpoints = []catalog.Endpoint{catalog.Command(undoOnly).UndoOnly(), catalog.Command(declaredWrite)}
		plan, revert := tool.Plan, tool.Revert
		tool.Plan = func(ctx context.Context, core catalog.Core, args json.RawMessage) (catalog.Change, error) {
			probe("plan", ctx, core)
			change, err := plan(ctx, core, args)
			return wrap(change, "apply", "left"), err
		}
		tool.Revert = func(ctx context.Context, core catalog.Core, rec catalog.Recorded) (catalog.Change, error) {
			probe("revert", ctx, core)
			change, err := revert(ctx, core, rec)
			return wrap(change, "undo apply", ""), err
		}
	}
	fx = newFixture(t, changeRules(), tools...)
	fx.home.setLabels("input_boolean.guest", "airlock")
	return &fx, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return wasRefused
	}
}

// An endpoint a tool declares for undo only is refused wherever the gate
// hands the tool's code a connection on the way forward — the plan, the
// write, the reading back — and passes on the way back.
func TestUndoOnlyEndpointPassesOnTheWayBackOnly(t *testing.T) {
	t.Parallel()
	for _, at := range []string{"plan", "apply", "left"} {
		f, refused := probing(t, at)
		f.call(t, localClient, "helper_set", setGuest)
		if at != "plan" {
			f.decide(t, true)
			f.call(t, localClient, "helper_set", setGuest)
		}
		if r := lastRecord(t, f); !refused() || r["decision"] != "undeclared_endpoint" {
			t.Errorf("%s: refused %t, record %v", at, refused(), r)
		}
		if slices.Contains(f.home.sent(), undoOnly) {
			t.Errorf("%s: Home Assistant received %s on the way forward", at, undoOnly)
		}
	}
	for _, at := range []string{"revert", "undo apply"} {
		f, refused := probing(t, at)
		change := made(t, f, "helper_set", setGuest)
		if err := f.gate.Undo(context.Background(), change.ID, changes.Admin{ID: "admin-1"}); err != nil || refused() {
			t.Errorf("%s: undo %v, refused %t", at, err, refused())
		}
		if !slices.Contains(f.home.sent(), undoOnly) {
			t.Errorf("%s: Home Assistant did not receive %s on the way back", at, undoOnly)
		}
	}
}

// sent returns the commands the home received.
func (h *home) sent() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.commands)
}

// A plan is made before the approval, on the way forward and on the way
// back: what it sends goes over a connection that passes reads only, even
// a write the tool declares.
func TestPlanSendsHomeAssistantNoWriteEvenADeclaredOne(t *testing.T) {
	t.Parallel()
	f, refused := probing(t, "plan write")
	f.call(t, localClient, "helper_set", setGuest)
	if r := lastRecord(t, f); !refused() || r["decision"] != "undeclared_endpoint" || len(f.approvals.Pending()) != 0 {
		t.Errorf("plan: refused %t, record %v", refused(), r)
	}
	if slices.Contains(f.home.sent(), declaredWrite) {
		t.Errorf("Home Assistant received %s from a plan", declaredWrite)
	}

	f, refused = probing(t, "revert write")
	change := made(t, f, "helper_set", setGuest)
	if err := f.gate.Undo(context.Background(), change.ID, changes.Admin{ID: "admin-1"}); !errors.Is(err, gate.ErrUndeclared) || !refused() {
		t.Errorf("revert: undo %v, refused %t", err, refused())
	}
	if slices.Contains(f.home.sent(), declaredWrite) {
		t.Errorf("Home Assistant received %s from the plan of the way back", declaredWrite)
	}
}

// undoLeaving takes the change id back while Home Assistant stores holds
// in place of the state the undo sends, as it does where it fills in a
// default: the undo does not restore the state before exactly.
func undoLeaving(t *testing.T, f *fixture, h *helpers, id, holds string) {
	t.Helper()
	h.mu.Lock()
	h.holds = holds
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		h.holds = ""
		h.mu.Unlock()
	}()
	if err := f.gate.Undo(context.Background(), id, changes.Admin{ID: "admin-1"}); err != nil {
		t.Fatalf("undo of %s: %v", id, err)
	}
}

// An undo that does not restore its state before exactly leaves the
// object as no change left it. An older change of the object is still
// undone over it, when that state is what ha-airlock's own undo left,
// read back, of a later change that started from the state the older one
// left: through any number of such undos, of that object only, and never
// over an undo whose result was not read.
func TestUndoPlanFollowsTheStatesItsOwnUndosLeft(t *testing.T) {
	t.Parallel()
	const (
		visitors  = `{"name":"Visitors"}`
		guests    = `{"name":"Guests"}`
		filledIn  = `{"name":"Visitors","step":1}`
		filledTwo = `{"name":"Visitors","step":2}`
	)
	t.Run("one undo left another state", func(t *testing.T) {
		t.Parallel()
		f, h := changing(t, changeRules())
		older := made(t, f, "helper_set", setGuest)
		later := made(t, f, "helper_set", `{"entity_id":"input_boolean.guest","name":"Later"}`)
		undoLeaving(t, f, h, later.ID, filledIn)
		if got, _ := f.journal.Get(later.ID); string(got.Undone.Left) != filledIn {
			t.Fatalf("the journal keeps %s as what the undo left, want %s", got.Undone.Left, filledIn)
		}
		if err := f.gate.Undo(context.Background(), older.ID, changes.Admin{ID: "admin-1"}); err != nil {
			t.Fatalf("undo of the older change: %v", err)
		}
		if h.state("input_boolean.guest") != guests {
			t.Fatalf("state after the undo = %s", h.state("input_boolean.guest"))
		}
	})
	t.Run("two undos, the newer one taken back last", func(t *testing.T) {
		t.Parallel()
		f, h := changing(t, changeRules())
		older := made(t, f, "helper_set", setGuest)
		second := made(t, f, "helper_set", `{"entity_id":"input_boolean.guest","name":"Second"}`)
		undoLeaving(t, f, h, second.ID, filledIn)
		third := made(t, f, "helper_set", `{"entity_id":"input_boolean.guest","name":"Third"}`)
		undoLeaving(t, f, h, third.ID, filledTwo)
		if err := f.gate.Undo(context.Background(), older.ID, changes.Admin{ID: "admin-1"}); err != nil {
			t.Fatalf("undo of the oldest change over two undos: %v", err)
		}
	})
	t.Run("a link of another object", func(t *testing.T) {
		t.Parallel()
		f, h := changing(t, changeRules())
		h.set("input_boolean.other", visitors)
		f.home.setLabels("input_boolean.other", "airlock")
		older := made(t, f, "helper_set", setGuest)
		other := made(t, f, "helper_set", `{"entity_id":"input_boolean.other","name":"Other"}`)
		undoLeaving(t, f, h, other.ID, filledIn)
		h.set("input_boolean.guest", filledIn)
		if err := f.gate.Undo(context.Background(), older.ID, changes.Admin{ID: "admin-1"}); !errors.Is(err, gate.ErrChangedSince) {
			t.Fatalf("undo over a state another object's undo left: %v", err)
		}
	})
	t.Run("an undo whose result was not read", func(t *testing.T) {
		t.Parallel()
		f, h := changing(t, changeRules())
		older := made(t, f, "helper_set", setGuest)
		later := made(t, f, "helper_set", `{"entity_id":"input_boolean.guest","name":"Later"}`)
		h.mu.Lock()
		h.unreadable = true
		h.mu.Unlock()
		undoLeaving(t, f, h, later.ID, filledIn)
		h.mu.Lock()
		h.unreadable = false
		h.mu.Unlock()
		if got, _ := f.journal.Get(later.ID); got.Undone == nil || len(got.Undone.Left) != 0 {
			t.Fatalf("the journal keeps %+v", got.Undone)
		}
		if result, _ := lastRecord(t, f)["result"].(string); !strings.Contains(result, "the state the undo left could not be read back") {
			t.Fatalf("audit result = %q", result)
		}
		if err := f.gate.Undo(context.Background(), older.ID, changes.Admin{ID: "admin-1"}); !errors.Is(err, gate.ErrChangedSince) {
			t.Fatalf("undo over an undo whose result was not read: %v", err)
		}
	})
	t.Run("an undo that restores exactly", func(t *testing.T) {
		t.Parallel()
		f, h := changing(t, changeRules())
		older := made(t, f, "helper_set", setGuest)
		later := made(t, f, "helper_set", `{"entity_id":"input_boolean.guest","name":"Later"}`)
		undoLeaving(t, f, h, later.ID, "")
		if h.state("input_boolean.guest") != visitors {
			t.Fatalf("state after the later undo = %s", h.state("input_boolean.guest"))
		}
		if err := f.gate.Undo(context.Background(), older.ID, changes.Admin{ID: "admin-1"}); err != nil {
			t.Fatalf("undo of the older change: %v", err)
		}
	})
}
