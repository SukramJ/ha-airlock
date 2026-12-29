// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/worksession"
)

// sessionAdmin is who opens the sessions of these tests.
const sessionAdmin = "session-admin"

// askAsked asks for the control of light.asked and input_boolean.asked.
const askAsked = `{"id":"ask-asked","name":"Ask asked","enabled":true,"clients":{},` +
	`"subject":{"entities":["light.asked","input_boolean.asked"]},"except":{},"classes":["control"],"effect":"ask"}`

// allowDesk allows the control of light.desk and of two helpers.
const allowDesk = `{"id":"allow-desk","name":"Allow desk","enabled":true,"clients":{},` +
	`"subject":{"entities":["light.desk","input_boolean.old","input_boolean.theirs"]},"except":{},"classes":["control"],"effect":"allow"}`

// askTheirs asks for the control of input_boolean.theirs, of another client.
const askTheirs = `{"id":"ask-theirs","name":"Ask theirs","enabled":true,"clients":{"client":"https://other.test/metadata.json"},` +
	`"subject":{"entities":["input_boolean.theirs"]},"except":{},"classes":["control"],"effect":"ask"}`

// readKitchen and readAttic name an area each, one as the exception.
const (
	readKitchen = `{"id":"read-kitchen","name":"Read kitchen","enabled":true,"clients":{},` +
		`"subject":{"areas":["kitchen"]},"except":{},"classes":["read"],"effect":"allow"}`
	readAttic = `{"id":"read-attic","name":"Read but the attic","enabled":true,"clients":{},` +
		`"subject":{"domains":["light"]},"except":{"areas":["attic"]},"classes":["read"],"effect":"allow"}`
)

// denyHeld denies the control of input_boolean.held.
const denyHeld = `{"id":"deny-held","name":"Deny held","enabled":true,"clients":{},` +
	`"subject":{"entities":["input_boolean.held"]},"except":{},"classes":["control"],"effect":"deny"}`

// working is a server with a store of the work session at hand.
type working struct {
	*running
	store *worksession.Store
	token string
	// ahead is how far the session's clock is put forward.
	ahead *atomic.Int64
}

// startWorking starts the server as main builds it, with every kind of
// configuration opened with approval, objects of each that were there before,
// and one local client. No session is open.
func startWorking(t *testing.T, change func(*environment)) *working {
	t.Helper()
	w := &working{ahead: &atomic.Int64{}}
	start := time.Now()
	w.running = startServerIn(t, `{"public_url":"`+publicURL+`"}`, func(env *environment) {
		env.onSessions = func(s *worksession.Store) { w.store = s }
		env.sessionClock = func() (time.Time, time.Duration) {
			now := time.Now().Add(time.Duration(w.ahead.Load()))
			return now.Round(0), now.Sub(start)
		}
		if change != nil {
			change(env)
		}
	})
	var listed, byID []string //nolint:prealloc // a handful
	for _, id := range []string{"light.desk", "light.asked", "lock.door"} {
		entry := sceneEntity(id, "demo", "null", "null", "null")
		listed, byID = append(listed, entry), append(byID, `"`+id+`":`+entry)
	}
	for _, key := range []string{"old", "asked", "theirs", "held", "unruled"} {
		id := "input_boolean." + key
		entry := strings.Replace(sceneEntity(id, "input_boolean", "null", "null", "null"), `{`, `{"unique_id":"`+key+`",`, 1)
		listed, byID = append(listed, entry), append(byID, `"`+id+`":`+entry)
	}
	w.home.Mu.Lock()
	w.home.Helpers = map[string]map[string]string{"input_boolean": {"old": `{"name":"Old"}`, "asked": `{"name":"Asked"}`, "theirs": `{"name":"Theirs"}`, "held": `{"name":"Held"}`, "unruled": `{"name":"Unruled"}`}}
	w.home.Dashboards = map[string]string{"airlock-energy": energyDashboard}
	w.home.DashboardConfigs = map[string]string{"airlock-energy": storedTile(t, "light.desk", false)}
	w.home.Scenes = map[string]string{}
	for command, result := range map[string]string{
		"config/entity_registry/list":        "[" + strings.Join(listed, ",") + "]",
		"config/entity_registry/get_entries": "{" + strings.Join(byID, ",") + "}",
		"config/entity_registry/update":      `{}`,
		"config/area_registry/list":          "[" + kitchenArea + "," + denArea + "," + strings.Replace(denArea, `"den"`, `"attic"`, 1) + "]",
		"config/area_registry/create":        denArea,
		"config/area_registry/update":        kitchenArea,
		"config/floor_registry/list":         `[{"floor_id":"up","name":"Up","level":1,"icon":null,"aliases":[]}]`,
		"config/label_registry/list":         labels,
		"config/label_registry/create":       `{"label_id":"new","name":"New"}`,
		"config/label_registry/update":       `{"label_id":"spare","name":"Reserve"}`,
	} {
		w.home.CoreResults[command] = result
	}
	w.home.Mu.Unlock()
	w.setRules(t, workingRules()...)
	w.token = w.authorize(t, "local")
	return w
}

func workingRules() []string {
	set := []string{ //nolint:prealloc // a handful
		readEverything, askAsked, allowDesk, askTheirs, denyHeld, readKitchen, readAttic,
	}
	for _, kind := range []string{"helper", "area", "label", "entity", "dashboard", "scene"} {
		set = append(set, opens(kind, everything))
	}
	return set
}

// open opens a session with everything ticked, as the page will.
func (w *working) open(t *testing.T) string {
	t.Helper()
	id, err := w.store.Open(t.Context(), &worksession.Request{
		Client: testClientID, Profile: rules.ProfileLocal, RulesHash: w.ruleSet(t).Hash,
		Scope:   worksession.Scope{Registries: true, Dashboards: true, Acting: true, Existing: true, Backup: true, Control: true},
		Numbers: worksession.Maxima(),
	}, sessionAdmin)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return id
}

// ran calls the tool and reports whether it ran, or else waits for the owner;
// any other answer fails the test.
func (w *working) ran(t *testing.T, tool string, args map[string]any) bool {
	t.Helper()
	text, isError := w.callToolWith(t, w.token, tool, args)
	if isError {
		t.Fatalf("%s: %s", tool, text)
	}
	return !strings.HasPrefix(text, "NOT RUN YET")
}

// must is ran for a call that has to run.
func (w *working) must(t *testing.T, tool string, args map[string]any) {
	t.Helper()
	if !w.ran(t, tool, args) {
		t.Fatalf("%s waits for the owner", tool)
	}
}

// sessionEnd returns the reasons of the ends on record.
func (w *working) sessionEnds(t *testing.T) []string {
	t.Helper()
	var out []string //nolint:prealloc // a handful
	for _, e := range w.auditEvents(t, worksession.EventEnded) {
		var how struct {
			Reason string `json:"reason"`
		}
		if err := json.Unmarshal(e["arguments"], &how); err != nil {
			t.Fatal(err)
		}
		out = append(out, how.Reason)
	}
	return out
}

func named(more ...any) map[string]any {
	out := map[string]any{}
	for i := 0; i < len(more); i += 2 {
		out[more[i].(string)] = more[i+1] //nolint:forcetypeassert // a test's own keys
	}
	return out
}

// In an open session a covered change runs without an approval of its own;
// its intent, its outcome and nothing else name the session and who opened
// it. The control: the same call without a session waits.
func TestServedSessionRunsWhatItCovers(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		tool string
		args map[string]any
	}{
		{"input_boolean_create", named("name", "Guests")},
		{"input_boolean_update", named("entity_id", "input_boolean.old", "name", "Older")},
		{"input_boolean_update", named("entity_id", "input_boolean.theirs", "name", "Theirs", "icon", "mdi:home")},
		{"area_create", named("name", "Den")},
		{"area_update", named("area_id", "den", "name", "Cook")},
		{"label_create", named("name", "New")},
		{"label_update", named("label_id", "spare", "name", "Reserve")},
		{"entity_update", named("entity_id", "light.desk", "name", "Desk lamp")},
		{"entity_update", named("entity_id", "light.asked", "icon", "mdi:lamp")},
		{"dashboard_create", named("url_path", "airlock-new", "title", "New", "config", tileConfig("light.desk", true))},
		{"dashboard_update", named("url_path", "airlock-energy", "title", "Power")},
		{"dashboard_save", named("url_path", "airlock-energy", "config", dashboardHeading)},
	} {
		t.Run(c.tool, func(t *testing.T) {
			t.Parallel()
			w := startWorking(t, nil)
			if w.ran(t, c.tool, c.args) {
				t.Fatal("it runs without a session")
			}
			id := w.open(t)
			w.must(t, c.tool, c.args)
			if waiting := w.approvals(t); len(waiting) != 0 {
				t.Errorf("the owner is still asked: %+v", waiting)
			}
			records, _ := w.callRecords(t, c.tool)
			if len(records) != 2 {
				t.Fatalf("%d records, want intent and outcome: %+v", len(records), records)
			}
			for _, r := range records {
				if r.Session != id || r.Approver != sessionAdmin || r.Decision != string(rules.Ask) {
					t.Errorf("record names session %q, approver %q, decision %q", r.Session, r.Approver, r.Decision)
				}
			}
			if records[0].Phase != audit.PhaseIntent || !strings.HasPrefix(records[1].Result, "ok:") {
				t.Errorf("not an intent and its outcome: %+v", records)
			}
			if made := w.changes(t); len(made) != 1 {
				t.Errorf("the journal holds %d changes", len(made))
			}
		})
	}
}

// What no session covers waits with everything ticked (ADR 0057, decision
// 5). The controls are the rows of the test above: the same tools run there.
func TestServedSessionLeavesToTheOwnerWhatOnlyTheyCanAnswer(t *testing.T) {
	t.Parallel()
	w := startWorking(t, nil)
	w.open(t)
	for name, c := range map[string]struct {
		tool string
		args map[string]any
	}{
		"a guarded entity":                         {"entity_update", named("entity_id", "lock.door", "icon", "mdi:door")},
		"an entity moved":                          {"entity_update", named("entity_id", "light.desk", "area_id", "kitchen")},
		"an entity taken out of its area":          {"entity_update", named("entity_id", "light.desk", "area_id", nil)},
		"an area moved":                            {"area_update", named("area_id", "kitchen", "floor_id", "up")},
		"a name for an entity that is asked about": {"entity_update", named("entity_id", "light.asked", "name", "Desk lamp")},
		"the settings of a helper asked about":     {"input_boolean_update", named("entity_id", "input_boolean.asked", "name", "Asked", "initial", true)},
		"the settings of a helper that is denied":  {"input_boolean_update", named("entity_id", "input_boolean.held", "name", "Held", "initial", true)},
		"the settings of a helper no rule opens":   {"input_boolean_update", named("entity_id", "input_boolean.unruled", "name", "Unruled", "initial", true)},
		"a name for an area the rules name":        {"area_update", named("area_id", "kitchen", "name", "Garage")},
		"a name for an area a rule excepts":        {"area_update", named("area_id", "attic", "name", "Garage")},
		"a name another client's rule asks about":  {"input_boolean_update", named("entity_id", "input_boolean.theirs", "name", "Desk lamp")},
		"a dashboard that switches an asked one":   {"dashboard_save", named("url_path", "airlock-energy", "config", tileConfig("light.asked", true))},
		"a helper that was there deleted":          {"input_boolean_delete", named("entity_id", "input_boolean.old")},
		"a dashboard that was there deleted":       {"dashboard_delete", named("url_path", "airlock-energy")},
	} {
		if w.ran(t, c.tool, c.args) {
			t.Errorf("%s: %s runs", name, c.tool)
			continue
		}
		// One client has five calls waiting at most.
		waiting := w.approvals(t)
		if len(waiting) != 1 {
			t.Fatalf("%s: %d calls wait", name, len(waiting))
		}
		if got := w.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
			t.Fatalf("approve: %d %s", got.status, got.body)
		}
	}
	if used := w.store.Current(t.Context()).Used; used.Writes != 0 {
		t.Errorf("a call that waits is counted: %+v", used)
	}
}

// A session deletes what it created while that is as the session left it.
// Another object under the identifier, and one the owner changed, wait.
func TestServedSessionDeletesItsOwnAsItLeftIt(t *testing.T) {
	t.Parallel()
	create := named("name", "Guests")
	remove := named("entity_id", "input_boolean.guests")
	put := func(w *working, config string) {
		w.home.Mu.Lock()
		defer w.home.Mu.Unlock()
		w.home.Helpers["input_boolean"]["guests"] = config
	}
	for name, c := range map[string]struct {
		between func(t *testing.T, w *working)
		runs    bool
	}{
		"as created": {func(*testing.T, *working) {}, true},
		"changed by the session": {func(t *testing.T, w *working) {
			t.Helper()
			w.must(t, "input_boolean_update", named("entity_id", "input_boolean.guests", "name", "Visitors"))
		}, true},
		"changed by the owner": {func(_ *testing.T, w *working) { put(w, `{"name":"Guests","icon":"mdi:home"}`) }, false},
		"changed by the owner, then by the session": {func(t *testing.T, w *working) {
			t.Helper()
			put(w, `{"name":"Guests","icon":"mdi:home"}`)
			if w.ran(t, "input_boolean_update", named("entity_id", "input_boolean.guests", "name", "Visitors")) {
				t.Error("settings the owner made are changed")
			}
		}, false},
		"undone, and the same made again by the owner": {func(t *testing.T, w *working) {
			t.Helper()
			w.home.Mu.Lock()
			made, list := w.home.Helpers["input_boolean"]["guests"], w.home.CoreResults["config/entity_registry/list"]
			w.home.Mu.Unlock()
			if got := w.undo(t, w.changes(t)[0].ID); got.status != http.StatusOK {
				t.Fatalf("undo: %d %s", got.status, got.body)
			}
			put(w, made)
			w.home.Mu.Lock()
			defer w.home.Mu.Unlock()
			w.home.CoreResults["config/entity_registry/list"] = list
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := startWorking(t, nil)
			w.open(t)
			w.must(t, "input_boolean_create", create)
			c.between(t, w)
			if got := w.ran(t, "input_boolean_delete", remove); got != c.runs {
				t.Errorf("the deletion runs = %t, want %t", got, c.runs)
			}
		})
	}
}

// What an administrator decided on a call itself comes before the session: a
// denial from before it stands, and an approval uses up nothing of it.
func TestServedDecisionOnTheCallComesBeforeTheSession(t *testing.T) {
	t.Parallel()
	args := named("name", "New")
	for name, approve := range map[string]bool{"approved": true, "denied": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := startWorking(t, nil)
			if w.ran(t, "label_create", args) {
				t.Fatal("it runs without a session")
			}
			if got := w.decide(t, w.approvals(t)[0].ID, approve); got.status != http.StatusOK {
				t.Fatalf("decide: %d %s", got.status, got.body)
			}
			w.open(t)
			_, isError := w.callToolWith(t, w.token, "label_create", args)
			if written := len(w.sentCore("config/label_registry/create")); isError == approve || (written == 1) != approve {
				t.Errorf("isError = %t, %d written", isError, written)
			}
			if used := w.store.Current(t.Context()).Used; used.Writes != 0 {
				t.Errorf("the session is used: %+v", used)
			}
		})
	}
}

// What ends a session ends it in the running server, on record with its
// reason, and the next call waits or is refused.
func TestServedSessionEndsWithItsCause(t *testing.T) {
	t.Parallel()
	covered := named("label_id", "spare", "name", "Reserve")
	ok := func(t *testing.T, got page) {
		t.Helper()
		if got.status != http.StatusOK {
			t.Fatalf("status %d: %s", got.status, got.body)
		}
	}
	for reason, c := range map[worksession.Reason]struct {
		cause func(t *testing.T, w *working)
		env   func(*environment)
	}{
		worksession.ReasonKillSwitch: {cause: func(t *testing.T, w *working) {
			t.Helper()
			ok(t, w.setHalt(t, true))
			ok(t, w.setHalt(t, false))
		}},
		worksession.ReasonRules: {cause: func(t *testing.T, w *working) {
			t.Helper()
			w.setRules(t, workingRules()[1:]...)
		}},
		worksession.ReasonDenied: {cause: func(t *testing.T, w *working) {
			t.Helper()
			if w.ran(t, "input_boolean_delete", named("entity_id", "input_boolean.old")) {
				t.Fatal("the deletion runs")
			}
			ok(t, w.decide(t, w.approvals(t)[0].ID, false))
		}},
		worksession.ReasonRevoked: {cause: func(t *testing.T, w *working) {
			t.Helper()
			var clients struct {
				Clients []struct {
					Grant string `json:"grant"`
				} `json:"clients"`
			}
			w.listed(t, "/api/v1/clients", &clients)
			if len(clients.Clients) != 1 {
				t.Fatalf("%d clients", len(clients.Clients))
			}
			ok(t, w.revoke(t, clients.Clients[0].Grant))
			w.token = w.authorize(t, "local")
		}},
		worksession.ReasonProfile: {cause: func(t *testing.T, w *working) {
			t.Helper()
			w.authorize(t, "remote")
		}},
		worksession.ReasonRefused: {cause: func(t *testing.T, w *working) {
			t.Helper()
			// Arguments that are none, a tool's own error and a read refused
			// are no refused write.
			for range 5 {
				_, _ = w.callToolWith(t, w.token, "label_update", named("bogus", 1))
				if text, isError := w.callToolWith(t, w.token, "history_read", named("start_time", time.Now().Add(-time.Hour).UTC().Format(time.RFC3339), "entity_ids", []string{"light.gone"})); !isError {
					t.Fatalf("the read is not refused: %s", text)
				}
				_, _ = w.callToolWith(t, w.token, "label_update", named("label_id", "gone", "name", "X"))
			}
			for range 5 {
				if w.store.Current(t.Context()) == nil {
					t.Fatal("the session ended before the fifth refusal")
				}
				if _, isError := w.callToolWith(t, w.token, "switch_turn_on", named("entity_id", "switch.unmatched")); !isError {
					t.Fatal("the call is not refused")
				}
			}
		}},
		worksession.ReasonTime: {
			cause: func(t *testing.T, w *working) {
				t.Helper()
				w.ahead.Store(int64(3 * time.Hour))
				for deadline := time.Now().Add(5 * time.Second); len(w.sessionEnds(t)) == 0 && time.Now().Before(deadline); {
					time.Sleep(10 * time.Millisecond)
				}
			},
			env: func(env *environment) { env.sweepEvery = 10 * time.Millisecond },
		},
	} {
		t.Run(string(reason), func(t *testing.T) {
			t.Parallel()
			w := startWorking(t, c.env)
			w.open(t)
			w.must(t, "label_update", covered)
			c.cause(t, w)
			// Read from the log first: asking the store could end it.
			if got := w.sessionEnds(t); !slices.Equal(got, []string{string(reason)}) {
				t.Fatalf("ends on record: %v", got)
			}
			if w.ran(t, "label_update", covered) {
				t.Error("a call still runs")
			}
		})
	}
}

// ending is the connection of a tool during whose work the session ends:
// before the first write reaches it, or once it was sent.
type ending struct {
	catalog.Core
	first string
	after bool
	end   func()
}

func (e ending) Call(ctx context.Context, command string, params, out any) error { //nolint:revive // the interface's
	if command == e.first && !e.after {
		e.end()
	}
	err := e.Core.Call(ctx, command, params, out)
	if command == e.first && e.after {
		e.end()
	}
	return err //nolint:wrapcheck // a stand-in
}

// The session is asked once more directly before the write is sent: ended by
// then, nothing is sent and nothing stays to undo. Ended between two requests
// of one write, the write is finished.
func TestServedSessionThatEndsBeforeTheWriteSendsNothing(t *testing.T) {
	t.Parallel()
	for name, after := range map[string]bool{"before the write": false, "within the write": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var w *working
			w = startWorking(t, func(env *environment) {
				env.tools = slices.Clone(env.tools)
				i := slices.IndexFunc(env.tools, func(tool catalog.Tool) bool { return tool.Name == "dashboard_create" })
				plan := env.tools[i].Plan
				env.tools[i].Plan = func(ctx context.Context, core catalog.Core, args json.RawMessage) (catalog.Change, error) {
					change, err := plan(ctx, core, args)
					apply := change.Apply
					change.Apply = func(ctx context.Context, core catalog.Core) (string, json.RawMessage, error) {
						return apply(ctx, ending{core, "lovelace/dashboards/create", after, func() {
							_ = w.store.EndAny(ctx, worksession.ReasonKillSwitch)
						}})
					}
					return change, err
				}
			})
			w.open(t)
			text, isError := w.callToolWith(t, w.token, "dashboard_create", named("url_path", "airlock-new", "title", "New", "config", dashboardHeading))
			created, saved := len(w.lovelaceSent("lovelace/dashboards/create")), len(w.lovelaceSent("lovelace/config/save"))
			if after {
				if isError || created != 1 || saved != 1 {
					t.Errorf("created %d, saved %d: %s", created, saved, text)
				}
				return
			}
			if !isError || created+saved != 0 {
				t.Errorf("isError = %t, created %d, saved %d: %s", isError, created, saved, text)
			}
			records, _ := w.callRecords(t, "dashboard_create")
			if made := w.changes(t); len(made) != 1 || !strings.Contains(made[0].Failed, "nothing was written") {
				t.Errorf("the journal does not say that nothing was written: %+v", made)
			}
			if len(records) != 2 || !strings.HasPrefix(records[1].Result, "refused: the work session ended") {
				t.Errorf("records: %+v", records)
			}
			if made := w.changes(t); len(made) != 1 || made[0].Undoable {
				t.Errorf("the journal offers to undo what was not made: %+v", made)
			}
		})
	}
}

// A session does not outlive the server: the next start ends it on record.
func TestServedStartEndsTheSessionTheStopLeft(t *testing.T) {
	t.Parallel()
	w := startWorking(t, nil)
	w.open(t)
	w.stop()
	if got := w.sessionEnds(t); len(got) != 0 {
		t.Fatalf("ends on record at the stop: %v", got)
	}
	again := &working{running: launch(t, launchSpec{home: w.home, dataDir: w.dataDir, options: `{"public_url":"` + publicURL + `"}`})}
	if got := again.sessionEnds(t); !slices.Equal(got, []string{string(worksession.ReasonRestart)}) {
		t.Errorf("ends on record: %v", got)
	}
}

// Beside what a session covers, a call that the session's own tick would
// cover waits while no tool of its kind declares it.
func TestServedSessionCoversOnlyDeclaredTools(t *testing.T) {
	t.Parallel()
	w := startWorking(t, nil)
	w.open(t)
	if w.ran(t, "scene_create", named("name", "Night", "entities", named("light.desk", "on"))) {
		t.Error("a scene is written")
	}
}
