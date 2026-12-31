// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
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

// presentScene is the state the scene tools below read back: it switches
// light.kitchen, which carries the label airlock.
const presentScene = `{"name":"Evening","entities":{"light.kitchen":"on"}}`

// sceneReader is a tool of a kind that acts whose Revert reads the present
// state, or, where it posts, tries to write while it reads.
func sceneReader(name string, posts bool) catalog.Tool {
	return sceneReading(name, posts, presentScene)
}

// sceneReading is sceneReader with the present state it reads.
func sceneReading(name string, posts bool, present string) catalog.Tool {
	return catalog.Tool{
		Name: name, Tier: catalog.R2, Kind: catalog.KindScene, Class: rules.Configure(string(catalog.KindScene)),
		Subjects:  catalog.Subjects{Source: catalog.SourceCreated, Creates: "scene"},
		Endpoints: []catalog.Endpoint{catalog.REST(http.MethodGet, "/api/config/scene/config/{key}"), catalog.REST(http.MethodPost, "/api/config/scene/config/{key}")},
		Plan: func(context.Context, catalog.Core, json.RawMessage) (catalog.Change, error) {
			return catalog.Change{}, nil
		},
		Revert: func(ctx context.Context, core catalog.Core, rec catalog.Recorded) (catalog.Change, error) {
			if posts {
				if err := core.Do(ctx, http.MethodPost, "/api/config/scene/config/{key}", rec.Key, json.RawMessage(`{}`), nil); err != nil {
					return catalog.Change{}, err
				}
			}
			return catalog.Change{Sentence: phrase.Sentence{Form: phrase.Delete, Object: rec.Key}, Key: rec.Key, Before: json.RawMessage(present)}, nil
		},
	}
}

// restHome is the test's Home Assistant with a REST side that records
// every request and answers each.
type restHome struct {
	*home
	rest []string
}

func (h *restHome) Do(_ context.Context, method, path, key string, _, _ any) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.rest = append(h.rest, method+" "+path+"/"+key)
	return nil
}

func (h *restHome) requests() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.rest)
}

// noAudit fails the test on any record: a listing is a view.
type noAudit struct{ t *testing.T }

func (a noAudit) Append(context.Context, audit.Entry) (audit.Receipt, error) {
	a.t.Errorf("the listing wrote to the audit log")
	return audit.Receipt{}, nil
}

// localCaller looks every client up as one of the local profile.
func localCaller(client string) (rules.Caller, error) {
	return rules.Caller{Client: client, Profile: rules.ProfileLocal}, nil
}

// The listing reads only: a tool whose Revert writes while it reads is
// refused and its item is undecided, never allowed. A helper's change makes
// no item. A kind whose content check is taken away flags its item.
func TestWrittenReadsOnlyAndFailsClosed(t *testing.T) {
	t.Parallel()
	f := newFixture(t, defaultRules())
	core := &restHome{home: f.home}
	g := gate.New(gate.Config{
		End:   endNone,
		Audit: noAudit{t}, Core: core, Tools: append(catalog.All(), sceneReader("scene_reads", false), sceneReader("scene_posts", true)),
		Timeout: 5 * time.Second, Journal: f.journal, Rules: f.rules, App: testSlug,
	})
	ctx := context.Background()
	for _, c := range []changes.Change{
		{Client: "client-a", Tool: "scene_reads", Kind: string(catalog.KindScene), Key: "reads", After: json.RawMessage(presentScene)},
		{Client: "client-a", Tool: "scene_posts", Kind: string(catalog.KindScene), Key: "posts", After: json.RawMessage(presentScene)},
		{Client: "client-a", Tool: "helper_set", Kind: string(catalog.KindHelper), Object: "input_boolean.guest", After: json.RawMessage(`{"name":"x"}`)},
	} {
		if _, err := f.journal.Record(ctx, c); err != nil {
			t.Fatal(err)
		}
	}

	byKey := func(items []gate.Written) map[string]gate.Written {
		out := map[string]gate.Written{}
		for _, it := range items {
			out[it.Key] = it
		}
		return out
	}
	items := byKey(g.Written(ctx, defaultRules(), localCaller))
	if len(items) != 2 {
		t.Fatalf("items = %+v, want the two scenes and no helper", items)
	}
	// Control: the tool that only reads is decided, and allowed.
	// Its change holds no state before: a creation, whose undo deletes.
	if got := items["reads"]; got.State != gate.WrittenAllowed || len(got.Entities) != 1 || got.Entities[0].ID != "light.kitchen" || !got.Creation {
		t.Fatalf("the scene read back = %+v, want allowed with light.kitchen", got)
	}
	if got := items["posts"]; got.State != gate.WrittenUndecided {
		t.Fatalf("the scene whose reader posts = %+v, want undecided", got)
	}
	if sent := core.requests(); len(sent) != 0 {
		t.Fatalf("Home Assistant was sent %v", sent)
	}
	for _, command := range f.home.sent() {
		if !slices.Contains([]string{"get_states", "config/entity_registry/get", "config/entity_registry/get_entries"}, command) &&
			!strings.HasSuffix(command, "/list") && !strings.HasSuffix(command, "/list_composite_splits") {
			t.Fatalf("Home Assistant was sent the command %s", command)
		}
	}

	g.WithoutContentCheck(catalog.KindScene)
	items = byKey(g.Written(ctx, defaultRules(), localCaller))
	if got := items["reads"]; got.State != gate.WrittenFlagged || got.Decision != "content_unchecked" {
		t.Fatalf("a kind without a check = %+v, want flagged content_unchecked", got)
	}
}

// Whether an undo leaves an empty configuration is read from the state the
// change left in Home Assistant, as the list of changes reads it, not from
// the one it meant to write. The control is the same change that left what
// it wrote.
func TestWrittenReadsAnEmptyingUndoFromWhatTheChangeLeft(t *testing.T) {
	t.Parallel()
	const (
		none  = `{"dashboard":{"url_path":"airlock-energy"},"config":null}`
		wrote = `{"dashboard":{"url_path":"airlock-energy"},"config":{"views":[{}]}}`
	)
	for _, c := range []struct {
		name, left string
		empties    bool
	}{
		{"it left what it wrote", wrote, true},
		{"it left no configuration", none, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, defaultRules())
			g := gate.New(gate.Config{
				End:   endNone,
				Audit: noAudit{t}, Core: &restHome{home: f.home}, Tools: catalog.All(),
				Timeout: 5 * time.Second, Journal: f.journal, Rules: f.rules, App: testSlug,
			})
			ctx := context.Background()
			made, err := f.journal.Record(ctx, changes.Change{
				Client: "client-a", Tool: "dashboard_save", Kind: string(catalog.KindDashboard), Key: "airlock-energy",
				Before: json.RawMessage(none), After: json.RawMessage(wrote),
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := f.journal.Settle(ctx, made.ID, "", "", json.RawMessage(c.left)); err != nil {
				t.Fatal(err)
			}
			items := g.Written(ctx, defaultRules(), localCaller)
			if len(items) != 1 || items[0].UndoEmpties != c.empties {
				t.Errorf("items = %+v, want one with UndoEmpties %t", items, c.empties)
			}
		})
	}
}

// What a repeated write would meet before the content is met here too: a
// present state too large to put before the owner is flagged, and, while
// the App's slug is unknown, an item whose entity was never learned is
// flagged as the write of any entity would be.
func TestWrittenMeetsWhatARepeatedWriteMeetsBeforeTheContent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	large := `{"name":"` + strings.Repeat("x", approval.MaxDifferenceBytes/2) + `","entities":{"light.kitchen":"on"}}`
	for name, c := range map[string]struct {
		app, present, decision string
	}{
		"control":         {testSlug, presentScene, ""},
		"too large":       {testSlug, large, "too_large"},
		"own app unknown": {"", `{"name":"Evening","entities":{}}`, "own_app_unknown"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, defaultRules())
			g := gate.New(gate.Config{
				End:   endNone,
				Audit: noAudit{t}, Core: &restHome{home: f.home}, Tools: append(catalog.All(), sceneReading("scene_reads", false, c.present)),
				Timeout: 5 * time.Second, Journal: f.journal, Rules: f.rules, App: c.app,
			})
			if _, err := f.journal.Record(ctx, changes.Change{
				Client: "client-a", Tool: "scene_reads", Kind: string(catalog.KindScene), Key: "k", After: json.RawMessage(c.present),
			}); err != nil {
				t.Fatal(err)
			}
			items := g.Written(ctx, defaultRules(), localCaller)
			want := gate.WrittenFlagged
			if c.decision == "" {
				want = gate.WrittenAllowed
			}
			if len(items) != 1 || items[0].State != want || items[0].Decision != c.decision {
				for i := range items {
					t.Logf("item %d: %s %q", i, items[i].State, items[i].Decision)
				}
				t.Fatalf("%d items, want one %s %q", len(items), want, c.decision)
			}
		})
	}
}

// A draft is judged over the same reading as the set in force: an item
// whose decision the draft changes is listed with the draft's decision
// and the state it has now; an unchanged draft lists none but the item
// it cannot decide (its reader posts), whose difference is unknown. The
// reading only reads.
func TestWrittenUnderListsWhatADraftDecidesOtherwise(t *testing.T) {
	t.Parallel()
	f := newFixture(t, defaultRules())
	core := &restHome{home: f.home}
	g := gate.New(gate.Config{
		End:   endNone,
		Audit: noAudit{t}, Core: core, Tools: append(catalog.All(), sceneReader("scene_reads", false), sceneReader("scene_posts", true)),
		Timeout: 5 * time.Second, Journal: f.journal, Rules: f.rules, App: testSlug,
	})
	ctx := context.Background()
	for _, c := range []changes.Change{
		{Client: "client-a", Tool: "scene_reads", Kind: string(catalog.KindScene), Key: "reads", After: json.RawMessage(presentScene)},
		{Client: "client-a", Tool: "scene_posts", Kind: string(catalog.KindScene), Key: "posts", After: json.RawMessage(presentScene)},
	} {
		if _, err := f.journal.Record(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	deny := append(defaultRules(), rules.Rule{
		ID: "deny-kitchen", Enabled: true, Subject: rules.Selector{Entities: []string{"light.kitchen"}},
		Classes: []rules.Class{rules.Control}, Effect: rules.Deny,
	})

	if same, err := g.WrittenUnder(ctx, defaultRules(), defaultRules(), localCaller); err != nil ||
		len(same) != 1 || same[0].Key != "posts" || same[0].From != gate.WrittenUndecided || same[0].State != gate.WrittenUndecided {
		t.Fatalf("an unchanged draft lists %+v, %v; want only the undecided scene", same, err)
	}
	changed, err := g.WrittenUnder(ctx, defaultRules(), deny, localCaller)
	if err != nil {
		t.Fatal(err)
	}
	changed = slices.DeleteFunc(changed, func(c gate.WrittenChange) bool { return c.Key == "posts" })
	if len(changed) != 1 || changed[0].Key != "reads" || changed[0].From != gate.WrittenAllowed || changed[0].State != gate.WrittenFlagged ||
		changed[0].Decision != "deny" || changed[0].Place != `entities["light.kitchen"]` || !slices.Equal(changed[0].Rules, []string{"deny-kitchen"}) {
		t.Fatalf("the deny draft lists %+v, want the scene read back flagged by deny-kitchen at its entity", changed)
	}
	back, err := g.WrittenUnder(ctx, deny, defaultRules(), localCaller)
	back = slices.DeleteFunc(back, func(c gate.WrittenChange) bool { return c.Key == "posts" })
	if err != nil || len(back) != 1 || back[0].From != gate.WrittenFlagged || back[0].State != gate.WrittenAllowed {
		t.Fatalf("taking the deny back lists %+v, %v; want the scene allowed again", back, err)
	}
	if sent := core.requests(); len(sent) != 0 {
		t.Fatalf("Home Assistant was sent %v", sent)
	}
}

// editorSilent is a Home Assistant whose WebSocket commands answer with
// nothing and whose REST requests never answer: the entity registry is
// read, the automation editor is silent.
type editorSilent struct{ silentCore }

func (c *editorSilent) Call(context.Context, string, any, any) error { return nil }

// snapshotSilent is a Home Assistant whose automation editor holds every
// object as ha-airlock left it, whose entity registry lists each under its
// key, and which answers no other WebSocket command: every item is located
// and as left, and the registries' snapshot never comes.
type snapshotSilent struct{ silentCore }

func (c *snapshotSilent) Call(ctx context.Context, command string, body, out any) error {
	if command == "config/entity_registry/list" {
		return json.Unmarshal([]byte(`[
			{"entity_id":"automation.first","platform":"automation","unique_id":"first"},
			{"entity_id":"automation.second","platform":"automation","unique_id":"second"}]`), out)
	}
	return c.silentCore.Call(ctx, command, body, out)
}

func (c *snapshotSilent) Do(_ context.Context, _, _, key string, _, out any) error { //nolint:revive // the catalog.Core contract
	c.mu.Lock()
	c.keys = append(c.keys, key)
	c.mu.Unlock()
	return json.Unmarshal([]byte(`{"id":"`+key+`","alias":"B"}`), out)
}

// The card of what ha-airlock wrote waits for Home Assistant once, for
// all its items together, by the gate's own bound and not the page's:
// whichever read Home Assistant leaves unanswered, the card returns after
// one timeout, every item undecided, and once it is late the items after
// are not asked. A deletion whose object Home Assistant was not asked
// about in time is undecided too, never left out: the editor may hold it
// again, and then it runs.
func TestTheWrittenCardWaitsOnceForHomeAssistant(t *testing.T) {
	t.Parallel()
	const timeout = 400 * time.Millisecond
	for _, c := range []struct {
		name     string
		core     interface{ asked() []string }
		deletion bool
		asked    []string
	}{
		{"entity registry silent", &silentCore{}, false, nil},
		{"editor silent", &editorSilent{}, false, []string{"first"}},
		{"snapshot silent", &snapshotSilent{}, false, []string{"first", "second"}},
		{"editor silent on a deletion", &editorSilent{}, true, []string{"first"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			keys := []string{"first", "second"}
			if c.deletion {
				keys = keys[:1]
			}
			log, journal, _ := standingAutomations(t, keys...)
			if c.deletion {
				deleteAutomation(t, journal, "first")
			}
			g := gate.New(gate.Config{
				End:   endNone,
				Audit: log, Core: c.core.(catalog.Core), Tools: catalog.All(), Timeout: timeout, Journal: journal,
				Rules: &testRules{set: defaultRules()}, App: testSlug,
			})
			ctx, cancel := context.WithTimeout(context.Background(), 5*timeout)
			defer cancel()

			start := time.Now()
			items := g.Written(ctx, defaultRules(), localCaller)
			if took := time.Since(start); took >= timeout*3/2 {
				t.Errorf("the card took %v; want one timeout of %v", took, timeout)
			}
			if len(items) != len(keys) {
				t.Fatalf("items = %+v; want one for each of %v", items, keys)
			}
			for _, it := range items {
				if it.State != gate.WrittenUndecided {
					t.Errorf("%s is %q while Home Assistant does not answer; want undecided", it.Key, it.State)
				}
			}
			if asked := c.core.asked(); !slices.Equal(asked, c.asked) {
				t.Errorf("the editor was asked for %v; want %v", asked, c.asked)
			}
		})
	}
}

// deleteAutomation records the deletion of the named automation, made.
func deleteAutomation(t *testing.T, journal *changes.Journal, key string) {
	t.Helper()
	ctx := context.Background()
	c, err := journal.Record(ctx, changes.Change{
		Client: "client-a", Tool: "automation_delete", Kind: string(catalog.KindAutomation),
		Object: "automation." + key, Key: key, Before: json.RawMessage(`{"id":"` + key + `","alias":"B"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := journal.Settle(ctx, c.ID, c.Object, "", nil); err != nil {
		t.Fatal(err)
	}
}

func (*restHome) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}

func (*snapshotSilent) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}

// A scene the editor saved with a text's state that does not say the mode
// text may hold a password: a write of it is refused, and the listing says
// so. The control: the same scene whose entry states the mode text.
func TestWrittenFlagsAStateARepeatedWriteIsRefusedFor(t *testing.T) {
	t.Parallel()
	set := append(defaultRules(), rules.Rule{
		ID: "texts", Enabled: true, Clients: localOnly, Subject: rules.Selector{Domains: []string{"input_text"}},
		Classes: []rules.Class{rules.Control}, Effect: rules.Ask,
	})
	for attributes, want := range map[string]gate.WrittenState{
		``:               gate.WrittenFlagged,
		`,"mode":"text"`: gate.WrittenAllowed,
	} {
		f := newFixture(t, set)
		f.home.labels["input_text.note"] = nil
		f.home.states["input_text.note"] = "x"
		f.home.modes = map[string]string{"input_text.note": "text"}
		g := gate.New(gate.Config{
			End:   endNone,
			Audit: noAudit{t}, Core: textModeHome{&restHome{home: f.home}}, Timeout: 5 * time.Second, Journal: f.journal, Rules: f.rules, App: testSlug,
			Tools: append(catalog.All(), sceneReading("scene_reads", false, `{"name":"Evening","entities":{"input_text.note":{"state":"x"`+attributes+`}}}`)),
		})
		if _, err := f.journal.Record(context.Background(), changes.Change{
			Client: "client-a", Tool: "scene_reads", Kind: string(catalog.KindScene), Key: "reads", After: json.RawMessage(presentScene),
		}); err != nil {
			t.Fatal(err)
		}
		items := g.Written(context.Background(), set, localCaller)
		if len(items) != 1 || items[0].State != want || want == gate.WrittenFlagged && items[0].Decision != "content_refused" {
			t.Errorf("entry with %q: %+v, want %s", attributes, items, want)
		}
	}
}

// textModeHome states every entity in text mode.
type textModeHome struct{ *restHome }

func (h textModeHome) Call(ctx context.Context, command string, params, out any) error {
	if command != "get_states" {
		return h.restHome.Call(ctx, command, params, out)
	}
	return json.Unmarshal([]byte(`[{"entity_id":"input_text.note","state":"x","attributes":{"mode":"text"}}]`), out)
}
