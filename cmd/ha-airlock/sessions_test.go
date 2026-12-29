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
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/worksession"
)

// askAsked asks for the control of everything named asked, and of a garage
// door.
const askAsked = `{"id":"ask-asked","name":"Ask asked","enabled":true,"clients":{},` +
	`"subject":{"entities":["light.asked","input_boolean.asked","cover.garage","scene.asked","script.asked","automation.asked"]},"except":{},"classes":["control"],"effect":"ask"}`

// allowDesk allows the control of light.desk, of two helpers and of a
// recipient of messages.
const allowDesk = `{"id":"allow-desk","name":"Allow desk","enabled":true,"clients":{},` +
	`"subject":{"entities":["light.desk","input_boolean.old","input_boolean.theirs","notify.phone"]},"except":{},"classes":["control"],"effect":"allow"}`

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

// working is a server with an approved client to work in a session.
type working struct {
	*running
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
	garage := sceneEntity("cover.garage", "demo", "null", "null", `"garage"`)
	phone := sceneEntity("notify.phone", "mobile_app", "null", "null", "null")
	listed, byID = append(listed, garage, phone), append(byID, `"cover.garage":`+garage, `"notify.phone":`+phone)
	for domain, platform := range map[string]string{"scene": "homeassistant", "script": "script", "automation": "automation"} {
		for _, key := range []string{"old", "asked"} {
			id := domain + "." + key
			entry := strings.Replace(sceneEntity(id, platform, "null", "null", "null"), `{`, `{"unique_id":"`+key+`",`, 1)
			listed, byID = append(listed, entry), append(byID, `"`+id+`":`+entry)
		}
	}
	w.home.Mu.Lock()
	w.home.Helpers = map[string]map[string]string{"input_boolean": {"old": `{"name":"Old"}`, "asked": `{"name":"Asked"}`, "theirs": `{"name":"Theirs"}`, "held": `{"name":"Held"}`, "unruled": `{"name":"Unruled"}`}}
	w.home.Dashboards = map[string]string{"airlock-energy": energyDashboard}
	w.home.DashboardConfigs = map[string]string{"airlock-energy": storedTile(t, "light.desk", false)}
	w.home.Scenes, w.home.Scripts, w.home.Automations = map[string]string{}, map[string]string{}, map[string]string{}
	for _, key := range []string{"old", "asked"} {
		w.home.Scenes[key] = `{"id":"` + key + `","name":"Evening","entities":{"light.desk":{"state":"on"}}}`
		w.home.Scripts[key] = scriptConfig(t, turnOn("light.desk"))
		w.home.Automations[key] = strings.Replace(automationConfig(t, []any{lightOn("light.desk")}, []any{turnOn("light.desk")}), automationKey, key, 1)
	}
	w.home.States = map[string]string{"automation.old": "on", "automation.asked": "on"}
	w.home.Backup = &provisiontest.Backup{Agents: []string{"hassio.local"}}
	for command, result := range map[string]string{
		"config/entity_registry/list":        "[" + strings.Join(listed, ",") + "]",
		"config/entity_registry/get_entries": "{" + strings.Join(byID, ",") + "}",
		"config/entity_registry/update":      `{}`,
		"get_states":                         `[{"entity_id":"scene.asked","state":"unknown","attributes":{"entity_id":["light.desk"]}}]`,
		"config/device_registry/list": `[{"id":"samba","identifiers":[["hassio","core_samba"]],"model":"Home Assistant App","name":"Samba share","labels":[]},` +
			`{"id":"broker","identifiers":[["hassio","core_mosquitto"]],"model":"Home Assistant App","name":"Mosquitto broker","name_by_user":"Broker","labels":[]},` +
			`{"id":"own","identifiers":[["hassio","` + provisiontest.AppSlug + `"]],"model":"Home Assistant App","name":"ha-airlock","labels":[]},` +
			`{"id":"core","identifiers":[["hassio","core"]],"model":"Home Assistant Core","name":"Home Assistant Core","labels":[]}]`,
		"config/area_registry/list":    "[" + kitchenArea + "," + denArea + "," + strings.Replace(denArea, `"den"`, `"attic"`, 1) + "]",
		"config/area_registry/create":  denArea,
		"config/area_registry/update":  kitchenArea,
		"config/floor_registry/list":   `[{"floor_id":"up","name":"Up","level":1,"icon":null,"aliases":[]}]`,
		"config/label_registry/list":   labels,
		"config/label_registry/create": `{"label_id":"new","name":"New"}`,
		"config/label_registry/update": `{"label_id":"spare","name":"Reserve"}`,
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
		readEverything, askAsked, allowDesk, askTheirs, denyHeld, readKitchen, readAttic, askForApps, askForBackups,
	}
	for _, kind := range []string{"helper", "area", "label", "entity", "dashboard", "scene", "script", "automation"} {
		set = append(set, opens(kind, everything))
	}
	return set
}

// sessionPage is what the page is told of the work session, with what the
// tests read of it.
type sessionPage struct {
	Open *struct {
		ID     string            `json:"id"`
		Name   string            `json:"client_name"`
		Scope  worksession.Scope `json:"scope"`
		Used   worksession.Used  `json:"used"`
		Left   int               `json:"left_seconds"`
		Idle   int               `json:"idle_left_seconds"`
		Client string            `json:"client"`
	} `json:"open"`
	Review *struct {
		ID     string            `json:"id"`
		Reason string            `json:"reason"`
		Used   *worksession.Used `json:"used"`
	} `json:"review"`
	Clients []struct {
		ID string `json:"id"`
	} `json:"clients"`
}

// session reads the work session as the page shows it.
func (r *running) session(t *testing.T) sessionPage {
	t.Helper()
	var out sessionPage
	r.listed(t, "/api/v1/session", &out)
	return out
}

// used is how many calls the open session covered, -1 without one.
func (r *running) used(t *testing.T) int {
	t.Helper()
	if s := r.session(t).Open; s != nil {
		return s.Used.Writes
	}
	return -1
}

// allTicks is everything the page offers, with one App named.
func allTicks() worksession.Scope {
	return worksession.Scope{
		Registries: true, Dashboards: true, Acting: true, Existing: true, Backup: true, Apps: []string{"core_samba"}, Control: true,
	}
}

// tryOpen asks the page to open a session for the client with the ticks and
// the largest numbers.
func (r *running) tryOpen(t *testing.T, client string, scope worksession.Scope) page {
	t.Helper()
	return r.tryOpenWith(t, client, scope, worksession.Maxima())
}

func (r *running) tryOpenWith(t *testing.T, client string, scope worksession.Scope, numbers worksession.Numbers) page {
	t.Helper()
	body, err := json.Marshal(map[string]any{"client": client, "scope": scope, "numbers": numbers})
	if err != nil {
		t.Fatal(err)
	}
	return r.apiSend(t, http.MethodPost, "/api/v1/session/open", string(body), "admin-user-id", "system-admin", r.pageToken(t))
}

// open opens a session with everything ticked that the page offers.
func (r *running) open(t *testing.T) string {
	t.Helper()
	got := r.tryOpen(t, testClientID, allTicks())
	var out struct {
		Session string `json:"session"`
	}
	if got.status != http.StatusOK || json.Unmarshal([]byte(got.body), &out) != nil || out.Session == "" {
		t.Fatalf("open: status %d: %s", got.status, got.body)
	}
	return out.Session
}

// onSession presses end, undo or acknowledge for the session.
func (r *running) onSession(t *testing.T, action, id string) page {
	t.Helper()
	return r.apiSend(t, http.MethodPost, "/api/v1/session/"+action, `{"session":"`+id+`"}`, "admin-user-id", "system-admin", r.pageToken(t))
}

// revokeAll ends the access of the one client.
func (w *working) revokeAll(t *testing.T) {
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
	if got := w.revoke(t, clients.Clients[0].Grant); got.status != http.StatusOK {
		t.Fatalf("revoke: %d %s", got.status, got.body)
	}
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
				if r.Session != id || r.Approver != "admin-user-id" || r.Decision != string(rules.Ask) {
					t.Errorf("record names session %q, approver %q, decision %q", r.Session, r.Approver, r.Decision)
				}
			}
			if records[0].Phase != audit.PhaseIntent || !strings.HasPrefix(records[1].Result, "ok:") {
				t.Errorf("not an intent and its outcome: %+v", records)
			}
			if made := w.changes(t); len(made) != 1 || made[0].Session != id {
				t.Errorf("the journal does not hold the session's change: %+v", made)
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
	if used := w.used(t); used != 0 {
		t.Errorf("a call that waits is counted: %d", used)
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
			if used := w.used(t); used != 0 {
				t.Errorf("the session is used: %d", used)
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
			w.revokeAll(t)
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
				if w.session(t).Open == nil {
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
			var id string
			w = startWorking(t, func(env *environment) {
				env.tools = slices.Clone(env.tools)
				i := slices.IndexFunc(env.tools, func(tool catalog.Tool) bool { return tool.Name == "dashboard_create" })
				plan := env.tools[i].Plan
				env.tools[i].Plan = func(ctx context.Context, core catalog.Core, args json.RawMessage) (catalog.Change, error) {
					change, err := plan(ctx, core, args)
					apply := change.Apply
					change.Apply = func(ctx context.Context, core catalog.Core) (string, json.RawMessage, error) {
						return apply(ctx, ending{core, "lovelace/dashboards/create", after, func() {
							if got := w.onSession(t, "end", id); got.status != http.StatusOK {
								t.Errorf("end: %d %s", got.status, got.body)
							}
						}})
					}
					return change, err
				}
			})
			id = w.open(t)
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
// cover waits while its tool does not declare it: what runs acts on other
// entities than the one the call names.
func TestServedSessionCoversOnlyDeclaredTools(t *testing.T) {
	t.Parallel()
	w := startWorking(t, nil)
	w.open(t)
	w.must(t, "light_turn_on", named("entity_id", "light.asked"))
	for tool, entity := range map[string]string{
		"scene_turn_on": "scene.asked", "script_turn_on": "script.asked",
		"automation_trigger": "automation.asked", "automation_turn_off": "automation.asked",
	} {
		if w.ran(t, tool, named("entity_id", entity)) {
			t.Errorf("%s runs", tool)
		}
	}
}

// Each tick covers its own kind and leaves the other to the owner.
func TestServedSessionCoversOnlyWhatWasTicked(t *testing.T) {
	t.Parallel()
	area, board := named("name", "Den"), named("url_path", "airlock-energy", "title", "Power")
	for name, registries := range map[string]bool{"registries": true, "dashboards": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := startWorking(t, nil)
			if got := w.tryOpen(t, testClientID, worksession.Scope{Registries: registries, Dashboards: !registries}); got.status != http.StatusOK {
				t.Fatalf("open: %d %s", got.status, got.body)
			}
			if scope := w.session(t).Open.Scope; scope.Registries != registries || scope.Dashboards == registries {
				t.Errorf("the page shows the scope %+v", scope)
			}
			if w.ran(t, "area_create", area) != registries {
				t.Errorf("area_create runs = %t", !registries)
			}
			if w.ran(t, "dashboard_update", board) == registries {
				t.Errorf("dashboard_update runs = %t", registries)
			}
		})
	}
}

// What keeps a session from being opened, each beside the opening that
// works once it is gone.
func TestServedSessionIsNotOpenedAgainstWhatWouldEndIt(t *testing.T) {
	t.Parallel()
	w := startWorking(t, nil)
	refused := func(name, client string, status int) {
		t.Helper()
		if got := w.tryOpen(t, client, worksession.Scope{Registries: true}); got.status != status {
			t.Errorf("%s: status %d: %s", name, got.status, got.body)
		}
		if w.session(t).Open != nil || len(w.auditEvents(t, worksession.EventOpened)) != 0 {
			t.Errorf("%s: a session is open or on record", name)
		}
	}
	refused("an unknown client", "https://other.test/metadata.json", http.StatusConflict)
	if got := w.tryOpen(t, testClientID, worksession.Scope{}); got.status != http.StatusBadRequest {
		t.Errorf("nothing ticked: %d %s", got.status, got.body)
	}
	if got := w.setHalt(t, true); got.status != http.StatusOK {
		t.Fatalf("halt: %d", got.status)
	}
	refused("halted", testClientID, http.StatusConflict)
	if got := w.setHalt(t, false); got.status != http.StatusOK {
		t.Fatalf("release: %d", got.status)
	}
	w.revokeAll(t)
	refused("a client without access", testClientID, http.StatusConflict)
	w.authorize(t, "remote")
	if offered := w.session(t).Clients; len(offered) != 0 {
		t.Errorf("a remote client is offered: %+v", offered)
	}
	refused("a remote client", testClientID, http.StatusConflict)
	w.authorize(t, "local")
	if offered := w.session(t).Clients; len(offered) != 1 || offered[0].ID != testClientID {
		t.Errorf("offered: %+v", offered)
	}
	id := w.open(t)
	if got := w.tryOpen(t, testClientID, allTicks()); got.status != http.StatusConflict {
		t.Errorf("a second session: %d %s", got.status, got.body)
	}
	if got := w.onSession(t, "end", "another"); got.status != http.StatusConflict || w.session(t).Open == nil {
		t.Errorf("another session's end: %d %s", got.status, got.body)
	}
	if got := w.onSession(t, "end", id); got.status != http.StatusOK {
		t.Fatalf("end: %d %s", got.status, got.body)
	}
	if got := w.tryOpen(t, testClientID, allTicks()); got.status != http.StatusConflict {
		t.Errorf("over an unreviewed session: %d %s", got.status, got.body)
	}
	if got := w.onSession(t, "acknowledge", id); got.status != http.StatusOK {
		t.Fatalf("acknowledge: %d %s", got.status, got.body)
	}
	w.open(t)
}

// The review undoes what the session changed, newest first and while tool
// calls are halted; what the owner changed since stays and is counted, and
// what was approved on its own is no part of it.
func TestServedReviewUndoesTheSession(t *testing.T) {
	t.Parallel()
	w := startWorking(t, nil)
	if w.ran(t, "input_boolean_create", named("name", "Before")) {
		t.Fatal("it runs without a session")
	}
	if got := w.decide(t, w.approvals(t)[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: %d %s", got.status, got.body)
	}
	w.must(t, "input_boolean_create", named("name", "Before"))
	id := w.open(t)
	w.must(t, "input_boolean_create", named("name", "Guests"))
	w.must(t, "input_boolean_update", named("entity_id", "input_boolean.guests", "name", "Visitors"))
	w.must(t, "input_boolean_update", named("entity_id", "input_boolean.old", "name", "Older"))
	if got := w.onSession(t, "undo", id); got.status != http.StatusConflict {
		t.Errorf("undo of an open session: %d %s", got.status, got.body)
	}
	if got := w.setHalt(t, true); got.status != http.StatusOK {
		t.Fatalf("halt: %d", got.status)
	}
	if s := w.session(t); s.Open != nil || s.Review == nil || s.Review.ID != id || s.Review.Reason != "kill_switch" || s.Review.Used == nil || s.Review.Used.Writes != 3 {
		t.Fatalf("the review: %+v", s)
	}
	var list struct {
		Items []shownChange `json:"items"`
	}
	w.listed(t, "/api/v1/changes?session="+id, &list)
	if len(list.Items) != 3 {
		t.Errorf("the review lists %d changes", len(list.Items))
	}
	helper := func(key string) string {
		w.home.Mu.Lock()
		defer w.home.Mu.Unlock()
		return w.home.Helpers["input_boolean"][key]
	}
	w.home.Mu.Lock()
	w.home.Helpers["input_boolean"]["old"] = `{"name":"Mine"}`
	w.home.Mu.Unlock()
	for _, want := range []string{`{"undone":2,"left":1,"differs":0}`, `{"undone":0,"left":1,"differs":0}`} {
		if got := w.onSession(t, "undo", id); got.status != http.StatusOK || strings.TrimSpace(got.body) != want {
			t.Errorf("undo: %d %s, want %s", got.status, got.body, want)
		}
	}
	if helper("guests") != "" || helper("old") != `{"name":"Mine"}` || helper("before") == "" {
		t.Errorf("guests %q, old %q, before %q", helper("guests"), helper("old"), helper("before"))
	}
	if got := w.onSession(t, "acknowledge", id); got.status != http.StatusOK || w.session(t).Review != nil {
		t.Errorf("acknowledge: %d %s", got.status, got.body)
	}
	reviewed := w.auditEvents(t, worksession.EventReviewed)
	if len(reviewed) != 1 || string(reviewed[0]["session"]) != `"`+id+`"` {
		t.Errorf("reviews on record: %v", reviewed)
	}
}

// An object the session created, renamed and deleted is gone, and undoing
// everything does not bring it back.
func TestServedUndoAllLeavesGoneWhatTheSessionMadeAndDeleted(t *testing.T) {
	t.Parallel()
	w := startWorking(t, nil)
	id := w.open(t)
	w.must(t, "input_boolean_create", named("name", "Guests"))
	w.must(t, "input_boolean_update", named("entity_id", "input_boolean.guests", "name", "Visitors"))
	w.must(t, "input_boolean_delete", named("entity_id", "input_boolean.guests"))
	w.must(t, "input_boolean_create", named("name", "Second"))
	w.home.Mu.Lock()
	before := len(w.home.Helpers["input_boolean"])
	w.home.Mu.Unlock()
	if got := w.onSession(t, "end", id); got.status != http.StatusOK {
		t.Fatalf("end: %d %s", got.status, got.body)
	}
	if got := w.onSession(t, "undo", id); got.status != http.StatusOK || strings.TrimSpace(got.body) != `{"undone":1,"left":0,"differs":0}` {
		t.Errorf("undo: %d %s", got.status, got.body)
	}
	w.home.Mu.Lock()
	defer w.home.Mu.Unlock()
	if after := len(w.home.Helpers["input_boolean"]); after != before-1 {
		t.Errorf("%d helpers, want %d: %v", after, before-1, w.home.Helpers["input_boolean"])
	}
}

// A notice Home Assistant did not take is sent again.
func TestServedSessionNoticeIsSentAgain(t *testing.T) {
	t.Parallel()
	const create = "persistent_notification.create " + provisiontest.SessionNotice
	w := startWorking(t, func(env *environment) { env.noticeAgain = 5 * time.Millisecond })
	w.home.Mu.Lock()
	w.home.CoreFail = map[string]string{create: "home_assistant_error"}
	w.home.Mu.Unlock()
	w.open(t)
	sent := func() int {
		w.home.Mu.Lock()
		defer w.home.Mu.Unlock()
		n := 0
		for _, s := range w.home.Services {
			if s == create {
				n++
			}
		}
		return n
	}
	for deadline := time.Now().Add(5 * time.Second); sent() < 3; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("sent %d times", sent())
		}
	}
	w.home.Mu.Lock()
	delete(w.home.CoreFail, create)
	w.home.Mu.Unlock()
	time.Sleep(50 * time.Millisecond)
	taken := sent()
	time.Sleep(50 * time.Millisecond)
	if again := sent(); again != taken {
		t.Errorf("sent %d times more after it was taken", again-taken)
	}
}

// Home Assistant's notice is there from the opening to the acknowledgement,
// names nothing, and is taken away by it.
func TestServedSessionIsToldInHomeAssistant(t *testing.T) {
	t.Parallel()
	w := startWorking(t, nil)
	last := func() string {
		w.home.Mu.Lock()
		defer w.home.Mu.Unlock()
		for i := len(w.home.ServiceCalls) - 1; i >= 0; i-- {
			if strings.Contains(string(w.home.ServiceCalls[i]), `"`+provisiontest.SessionNotice+`"`) {
				return string(w.home.ServiceCalls[i])
			}
		}
		return ""
	}
	shows := func(want string) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); !strings.Contains(last(), want); time.Sleep(5 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("the last notice is %s, want %q", last(), want)
			}
		}
		if strings.Contains(last(), testClientID) {
			t.Errorf("the notice names the client: %s", last())
		}
	}
	shows(`"dismiss"`)
	id := w.open(t)
	shows("A work session is open")
	if got := w.onSession(t, "end", id); got.status != http.StatusOK {
		t.Fatalf("end: %d", got.status)
	}
	shows("A work session has ended")
	if got := w.onSession(t, "acknowledge", id); got.status != http.StatusOK {
		t.Fatalf("acknowledge: %d", got.status)
	}
	shows(`"dismiss"`)
}

// What-if says of a call that needs an approval whether the open session
// gives it, and uses up nothing of it.
func TestServedWhatIfSaysWhatTheSessionCovers(t *testing.T) {
	t.Parallel()
	w := startWorking(t, nil)
	create := named("name", "Den")
	if got := w.whatIf(t, "area_create", create); !got.NeedsApproval || got.InSession {
		t.Errorf("without a session: %+v", got)
	}
	w.open(t)
	if got := w.whatIf(t, "area_create", create); !got.NeedsApproval || !got.InSession {
		t.Errorf("a covered call: %+v", got)
	}
	if got := w.whatIf(t, "input_boolean_delete", named("entity_id", "input_boolean.old")); !got.NeedsApproval || got.InSession {
		t.Errorf("a call no session covers: %+v", got)
	}
	if used := w.used(t); used != 0 {
		t.Errorf("the forecast used up %d calls", used)
	}
}
