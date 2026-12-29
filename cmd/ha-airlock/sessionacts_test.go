// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/worksession"
)

// actingCalls are, for each kind that acts, the calls that create one, change
// one and delete one of the entity, with the steps where it has some.
type actingCalls struct {
	kind   string
	create func(steps ...any) map[string]any
	change func(entity string, steps ...any) map[string]any
	rename func(entity string) map[string]any
}

func sceneOf(steps []any) map[string]any {
	entities := map[string]any{}
	for _, s := range steps {
		target := s.(map[string]any)["target"].(map[string]any) //nolint:forcetypeassert // a test's own steps
		entities[target["entity_id"].(string)] = "on"           //nolint:forcetypeassert // as above
	}
	return entities
}

func actingKinds() []actingCalls {
	return []actingCalls{
		{
			"scene", func(steps ...any) map[string]any { return named("name", "Night", "entities", sceneOf(steps)) },
			func(entity string, steps ...any) map[string]any {
				return named("entity_id", entity, "entities", sceneOf(steps))
			},
			func(entity string) map[string]any { return named("entity_id", entity, "name", "Late") },
		},
		{
			"script", func(steps ...any) map[string]any {
				return named("object_id", "night", "name", "Night", "sequence", steps)
			},
			func(entity string, steps ...any) map[string]any {
				return named("entity_id", entity, "sequence", steps)
			},
			func(entity string) map[string]any { return named("entity_id", entity, "name", "Late") },
		},
		{
			"automation", func(steps ...any) map[string]any {
				return named("name", "Night", "triggers", []any{lightOn("light.desk")}, "actions", steps)
			},
			func(entity string, steps ...any) map[string]any {
				return named("entity_id", entity, "actions", steps)
			},
			func(entity string) map[string]any { return named("entity_id", entity, "name", "Late") },
		},
	}
}

// madeEntity is the entity of the session's newest change.
func (w *working) madeEntity(t *testing.T, kind string) string {
	t.Helper()
	w.home.Mu.Lock()
	defer w.home.Mu.Unlock()
	var entries []struct {
		EntityID string `json:"entity_id"`
	}
	if err := json.Unmarshal([]byte(w.home.CoreResults["config/entity_registry/list"]), &entries); err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.EntityID, kind+".") && e.EntityID != kind+".old" && e.EntityID != kind+".asked" {
			return e.EntityID
		}
	}
	t.Fatalf("no %s was made", kind)
	return ""
}

// Under the tick for what acts a session creates scenes, scripts and
// automations, and changes and deletes its own. One that was there before
// waits, and runs under the tick for existing ones. The control of the first
// is the call before the session.
func TestServedSessionCoversWhatActs(t *testing.T) {
	t.Parallel()
	for _, k := range actingKinds() {
		t.Run(k.kind, func(t *testing.T) {
			t.Parallel()
			w := startWorking(t, nil)
			create := k.create(turnOn("light.desk"))
			if w.ran(t, k.kind+"_create", create) {
				t.Fatal("it runs without a session")
			}
			if got := w.tryOpen(t, testClientID, worksession.Scope{Acting: true}); got.status != http.StatusOK {
				t.Fatalf("open: %d %s", got.status, got.body)
			}
			w.must(t, k.kind+"_create", create)
			made := w.madeEntity(t, k.kind)
			w.must(t, k.kind+"_update", k.rename(made))
			w.must(t, k.kind+"_delete", named("entity_id", made))
			existing := func(entity string) bool {
				t.Helper()
				changed := w.ran(t, k.kind+"_update", k.rename(entity))
				if deleted := w.ran(t, k.kind+"_delete", named("entity_id", entity)); deleted != changed {
					t.Errorf("changed %t, deleted %t", changed, deleted)
				}
				return changed
			}
			if existing(k.kind + ".old") {
				t.Error("one that was there before is changed without its tick")
			}
			id := w.session(t).Open.ID
			for _, action := range []string{"end", "undo", "acknowledge"} {
				if got := w.onSession(t, action, id); got.status != http.StatusOK {
					t.Fatalf("%s: %d %s", action, got.status, got.body)
				}
			}
			if got := w.tryOpen(t, testClientID, worksession.Scope{Acting: true, Existing: true}); got.status != http.StatusOK {
				t.Fatalf("open: %d %s", got.status, got.body)
			}
			if !existing(k.kind + ".old") {
				t.Error("one that was there before waits under its tick")
			}
			if used := w.session(t).Open.Used; used.Existing != 1 || used.Writes != 2 {
				t.Errorf("used %+v, want one existing object by two calls", used)
			}
			id = w.session(t).Open.ID
			if got := w.onSession(t, "end", id); got.status != http.StatusOK {
				t.Fatalf("end: %d %s", got.status, got.body)
			}
			if got := w.onSession(t, "undo", id); got.status != http.StatusOK || strings.TrimSpace(got.body) != `{"undone":2,"left":0,"differs":0}` {
				t.Errorf("undo: %d %s", got.status, got.body)
			}
		})
	}
}

// With every tick, what acts still waits where only the owner can answer for
// it: content that uses an entity the rules ask about, a message, and the
// name of one whose run waits for the owner. The control: the same change
// without it runs.
func TestServedSessionLeavesToTheOwnerWhatActsUnasked(t *testing.T) {
	t.Parallel()
	hello := message(map[string]any{"message": "Hello"}, "notify.phone")
	for _, k := range actingKinds() {
		t.Run(k.kind, func(t *testing.T) {
			t.Parallel()
			w := startWorking(t, nil)
			w.open(t)
			waits := map[string]struct {
				tool string
				args map[string]any
			}{
				"created with an asked entity": {"_create", k.create(turnOn("light.asked"))},
				"changed to an asked entity":   {"_update", k.change(k.kind+".old", turnOn("light.asked"))},
				"one asked about renamed":      {"_update", k.rename(k.kind + ".asked")},
			}
			// No rule asks for the run, but what it sets may: that is read only
			// when it runs.
			if w.ran(t, "entity_update", named("entity_id", k.kind+".old", "name", "Hall light")) {
				t.Error("an entity that runs configuration is renamed")
			}
			// One client has five calls waiting at most.
			for _, waiting := range w.approvals(t) {
				if got := w.decide(t, waiting.ID, true); got.status != http.StatusOK {
					t.Fatalf("approve: %d %s", got.status, got.body)
				}
			}
			w.must(t, "entity_update", named("entity_id", k.kind+".old", "icon", "mdi:home"))
			if k.kind != "scene" {
				waits["created with a message"] = struct {
					tool string
					args map[string]any
				}{"_create", k.create(hello)}
				waits["changed to a message"] = struct {
					tool string
					args map[string]any
				}{"_update", k.change(k.kind+".old", hello)}
			}
			for name, c := range waits {
				if w.ran(t, k.kind+c.tool, c.args) {
					t.Errorf("%s: it runs", name)
				}
			}
			w.must(t, k.kind+"_update", k.change(k.kind+".asked", turnOn("light.desk"), turnOn("light.desk")))
			w.must(t, k.kind+"_create", k.create(turnOn("light.desk")))
			if used := w.used(t); used != 3 {
				t.Errorf("%d calls counted, want 3", used)
			}
		})
	}
}

// Beyond the number of new automations and of existing objects a call waits,
// and the session stays open for the rest.
func TestServedSessionKeepsItsNumbersOfWhatActs(t *testing.T) {
	t.Parallel()
	w := startWorking(t, nil)
	numbers := worksession.Numbers{Minutes: 30, Writes: 30, Automations: 1, Existing: 1}
	if got := w.tryOpenWith(t, testClientID, worksession.Scope{Acting: true, Existing: true}, numbers); got.status != http.StatusOK {
		t.Fatalf("open: %d %s", got.status, got.body)
	}
	automation := func(name string) map[string]any {
		return named("name", name, "triggers", []any{lightOn("light.desk")}, "actions", []any{turnOn("light.desk")})
	}
	w.must(t, "automation_create", automation("One"))
	if w.ran(t, "automation_create", automation("Two")) {
		t.Error("a second automation is created")
	}
	w.must(t, "script_update", named("entity_id", "script.old", "name", "Late"))
	w.must(t, "script_update", named("entity_id", "script.old", "name", "Later"))
	if w.ran(t, "scene_update", named("entity_id", "scene.old", "name", "Late")) {
		t.Error("a second existing object is changed")
	}
	w.must(t, "scene_create", named("name", "Night", "entities", named("light.desk", "on")))
}

// The control a rule asks about, the start and stop of a named App and one
// backup run under their ticks, on record with the session, and the review
// lists each as what no undo takes back. Without the ticks each waits.
func TestServedSessionActsUnderItsTicks(t *testing.T) {
	t.Parallel()
	calls := []struct {
		tool string
		args map[string]any
	}{
		{"light_turn_on", named("entity_id", "light.asked")},
		{"app_restart", named("app", "core_samba")},
		{"backup_create", named()},
	}
	w := startWorking(t, nil)
	if got := w.tryOpen(t, testClientID, worksession.Scope{Registries: true, Dashboards: true, Acting: true, Existing: true}); got.status != http.StatusOK {
		t.Fatalf("open: %d %s", got.status, got.body)
	}
	for _, c := range calls {
		if w.ran(t, c.tool, c.args) {
			t.Errorf("%s runs without its tick", c.tool)
		}
	}
	first := w.session(t).Open.ID
	for _, action := range []string{"end", "acknowledge"} {
		if got := w.onSession(t, action, first); got.status != http.StatusOK {
			t.Fatalf("%s: %d %s", action, got.status, got.body)
		}
	}
	id := w.open(t)
	for _, c := range calls {
		w.must(t, c.tool, c.args)
		records, _ := w.callRecords(t, c.tool)
		if len(records) != 2 || records[0].Session != id || records[1].Session != id || records[1].Approver != "admin-user-id" {
			t.Errorf("%s: records %+v", c.tool, records)
		}
	}
	w.must(t, "label_update", named("label_id", "spare", "name", "Reserve"))
	for name, c := range map[string]struct {
		tool string
		args map[string]any
	}{
		"a guarded entity": {"cover_open_cover", named("entity_id", "cover.garage")},
		"an App not named": {"app_restart", named("app", "core_mosquitto")},
		"a second backup":  {"backup_create", named()},
	} {
		if w.ran(t, c.tool, c.args) {
			t.Errorf("%s: %s runs", name, c.tool)
		}
	}
	if used := w.session(t).Open.Used; used != (worksession.Used{Writes: 4, AppActions: 1, Backups: 1}) {
		t.Errorf("used %+v", used)
	}
	var out struct {
		Acts []struct {
			Tool      string          `json:"tool"`
			Arguments json.RawMessage `json:"arguments"`
			Result    string          `json:"result"`
		} `json:"acts"`
	}
	w.listed(t, "/api/v1/session/acts?session="+id, &out)
	var got []string //nolint:prealloc // a handful
	for _, a := range out.Acts {
		got = append(got, a.Tool+string(a.Arguments))
		if !strings.HasPrefix(a.Result, "ok") {
			t.Errorf("%s: %s", a.Tool, a.Result)
		}
	}
	if want := []string{"backup_create{}", `app_restart{"app":"core_samba"}`, `light_turn_on{"entity_id":"light.asked"}`}; !slices.Equal(got, want) {
		t.Errorf("acts %v, want %v", got, want)
	}
	w.listed(t, "/api/v1/session/acts?session="+first, &out)
	if len(out.Acts) != 0 {
		t.Errorf("the first session did nothing, and shows %+v", out.Acts)
	}
}

// A call still under way when the session ends is in the review, though it has
// no outcome yet.
func TestServedReviewListsACallThatIsNotDone(t *testing.T) {
	t.Parallel()
	started, finish := make(chan struct{}), make(chan struct{})
	w := startWorking(t, func(env *environment) {
		env.tools = slices.Clone(env.tools)
		i := slices.IndexFunc(env.tools, func(tool catalog.Tool) bool { return tool.Name == "app_stop" })
		handler := env.tools[i].Handler
		env.tools[i].Handler = func(ctx context.Context, core catalog.Core, args json.RawMessage) (json.RawMessage, error) {
			out, err := handler(ctx, core, args)
			close(started)
			<-finish
			return out, err
		}
	})
	id := w.open(t)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = w.callToolWith(t, w.token, "app_stop", named("app", "core_samba"))
	}()
	<-started
	if got := w.onSession(t, "end", id); got.status != http.StatusOK {
		t.Errorf("end: %d %s", got.status, got.body)
	}
	var out struct {
		Acts []struct{ Tool, Result string } `json:"acts"`
	}
	list := func() string {
		w.listed(t, "/api/v1/session/acts?session="+id, &out)
		return fmt.Sprintf("%+v", out.Acts)
	}
	if got := list(); got != "[{Tool:app_stop Result:}]" {
		t.Errorf("under way: %s", got)
	}
	close(finish)
	<-done
	if got := list(); !strings.HasPrefix(got, "[{Tool:app_stop Result:ok") || len(out.Acts) != 1 {
		t.Errorf("done: %s", got)
	}
}

// The page offers every App but ha-airlock's own, and nothing that is none.
func TestServedSessionOffersTheAppsButItsOwn(t *testing.T) {
	t.Parallel()
	w := startWorking(t, nil)
	var out struct {
		Apps json.RawMessage `json:"apps"`
	}
	w.listed(t, "/api/v1/session/apps", &out)
	if want := `[{"slug":"core_mosquitto","name":"Broker"},{"slug":"core_samba","name":"Samba share"}]`; string(out.Apps) != want {
		t.Errorf("offered %s, want %s", out.Apps, want)
	}
}

// A control, an App action and a backup ask the session once more before they
// are sent. Ended by then, nothing is sent and the record says so. The
// control is the test above, where the same calls run.
func TestServedSessionThatEndsBeforeAnActSendsNothing(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		tool, command string
		args          map[string]any
	}{
		{"light_turn_on", "call_service", named("entity_id", "light.asked")},
		{"app_stop", "call_service", named("app", "core_samba")},
		{"backup_create", "backup/generate_with_automatic_settings", named()},
	} {
		t.Run(c.tool, func(t *testing.T) {
			t.Parallel()
			var w *working
			var id string
			reached := false
			w = startWorking(t, func(env *environment) {
				env.tools = slices.Clone(env.tools)
				i := slices.IndexFunc(env.tools, func(tool catalog.Tool) bool { return tool.Name == c.tool })
				handler := env.tools[i].Handler
				env.tools[i].Handler = func(ctx context.Context, core catalog.Core, args json.RawMessage) (json.RawMessage, error) {
					return handler(ctx, ending{core, c.command, false, func() {
						reached = true
						if got := w.onSession(t, "end", id); got.status != http.StatusOK {
							t.Errorf("end: %d %s", got.status, got.body)
						}
					}}, args)
				}
			})
			id = w.open(t)
			sent := func() int {
				w.home.Mu.Lock()
				defer w.home.Mu.Unlock()
				n := 0
				for _, s := range w.home.Services {
					if !strings.HasPrefix(s, "persistent_notification.") {
						n++
					}
				}
				for _, m := range w.home.CoreMessages {
					if strings.HasPrefix(m, "backup/generate") {
						n++
					}
				}
				return n
			}
			before := sent()
			text, isError := w.callToolWith(t, w.token, c.tool, c.args)
			if !reached || !isError || !strings.Contains(text, "has ended") || sent() != before {
				t.Errorf("reached %t, isError %t, %d sent: %s", reached, isError, sent()-before, text)
			}
			records, _ := w.callRecords(t, c.tool)
			if len(records) != 2 || !strings.HasPrefix(records[1].Result, "refused: the work session ended") {
				t.Errorf("records: %s", fmt.Sprintf("%+v", records))
			}
		})
	}
}
