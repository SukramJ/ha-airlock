// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

// withholder stands between the server and the stand-in Home Assistant's
// Core. It passes every request on; while it holds, a request that writes
// still reaches Core, which carries it out, and its answer never comes
// back: the server waits until it gives up. That is a write whose answer
// was lost, the case ADR 0016 records as unknown.
type withholder struct {
	core *url.URL
	on   atomic.Bool

	mu   sync.Mutex
	held []string
	// only, when set, is the one command type that is held; every other
	// write is answered.
	only string
}

// holdOnly holds only the command type, from now on.
func (w *withholder) holdOnly(command string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.only = command
}

// holds says whether a write of the command type is held now.
func (w *withholder) holds(command string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.on.Load() && (w.only == "" || w.only == command)
}

// withholding puts a withholder in front of the home's Core: the server
// learns Core's port from a Supervisor in front of the home's, which
// answers /core/info with the withholder's port and passes everything else
// on.
func withholding(t *testing.T, home *provisiontest.Home) (w *withholder, configure func(*environment)) {
	t.Helper()
	core, err := url.Parse(home.Core.URL)
	if err != nil {
		t.Fatal(err)
	}
	w = &withholder{core: core}
	front := httptest.NewServer(w)
	t.Cleanup(front.Close)
	_, port, err := net.SplitHostPort(front.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	sup, err := url.Parse(home.Supervisor.URL)
	if err != nil {
		t.Fatal(err)
	}
	passOn := httputil.NewSingleHostReverseProxy(sup)
	supervisor := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/core/info" {
			_, _ = io.WriteString(rw, `{"result":"ok","data":{"port":`+port+`,"ssl":false}}`)
			return
		}
		passOn.ServeHTTP(rw, r)
	}))
	t.Cleanup(supervisor.Close)
	return w, func(env *environment) {
		env.supervisorAPI.URL = supervisor.URL
		env.toolTimeout = heldFor
	}
}

// heldFor is the server's tool timeout under a withholder: how long it
// waits for an answer that does not come.
const heldFor = time.Second

// writes says whether a WebSocket command changes Home Assistant: a
// service call, a command that creates, updates or deletes, or one that
// starts a backup. The
// notices and logbook entries the server writes beside a call are its
// own, not a tool's.
func writes(raw []byte) bool {
	var msg struct {
		Type   string `json:"type"`
		Domain string `json:"domain"`
	}
	if json.Unmarshal(raw, &msg) != nil {
		return false
	}
	if msg.Type == "call_service" {
		return msg.Domain != "persistent_notification" && msg.Domain != "logbook"
	}
	if msg.Type == "backup/generate_with_automatic_settings" {
		return true
	}
	verb := msg.Type[strings.LastIndex(msg.Type, "/")+1:]
	return slices.Contains([]string{"create", "update", "delete", "remove", "save"}, verb)
}

func (w *withholder) note(request string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.held = append(w.held, request)
}

// heldRequests returns the writes the withholder saw, held or passed on,
// and forgets them.
func (w *withholder) heldRequests() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := w.held
	w.held = nil
	return out
}

func (w *withholder) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api/websocket" {
		w.websocket(rw, r)
		return
	}
	passOn := httputil.NewSingleHostReverseProxy(w.core)
	if r.Method == http.MethodGet || !strings.HasPrefix(r.URL.Path, "/api/") {
		passOn.ServeHTTP(rw, r)
		return
	}
	w.note(r.Method + " " + r.URL.Path)
	if !w.on.Load() {
		passOn.ServeHTTP(rw, r)
		return
	}
	passOn.ServeHTTP(httptest.NewRecorder(), r.Clone(r.Context()))
	<-r.Context().Done()
}

// websocket relays one WebSocket connection, dropping the answer to every
// command that writes while the withholder holds.
func (w *withholder) websocket(rw http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{}
	client, err := upgrader.Upgrade(rw, r, nil)
	if err != nil {
		return
	}
	defer func() { _ = client.Close() }()
	server, resp, err := websocket.DefaultDialer.DialContext(r.Context(), "ws://"+w.core.Host+"/api/websocket", nil)
	if resp != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		return
	}
	defer func() { _ = server.Close() }()
	var dropped sync.Map
	go func() {
		defer func() { _ = client.Close() }()
		for {
			kind, msg, err := server.ReadMessage()
			if err != nil {
				return
			}
			var answer struct {
				ID uint64 `json:"id"`
			}
			if json.Unmarshal(msg, &answer) == nil && answer.ID != 0 {
				if _, drop := dropped.Load(answer.ID); drop {
					continue
				}
			}
			if client.WriteMessage(kind, msg) != nil {
				return
			}
		}
	}()
	for {
		kind, msg, err := client.ReadMessage()
		if err != nil {
			return
		}
		if writes(msg) {
			var cmd struct {
				ID      uint64 `json:"id"`
				Type    string `json:"type"`
				Domain  string `json:"domain"`
				Service string `json:"service"`
			}
			_ = json.Unmarshal(msg, &cmd)
			if w.holds(cmd.Type) {
				dropped.Store(cmd.ID, true)
			}
			request := cmd.Type
			if cmd.Domain != "" {
				request += " " + cmd.Domain + "." + cmd.Service
			}
			w.note(request)
		}
		if server.WriteMessage(kind, msg) != nil {
			return
		}
	}
}

// helperDomains are the domains of the helpers the R2 tools configure.
var helperDomains = []string{"input_boolean", "input_button", "input_number", "input_text", "input_select", "input_datetime", "counter", "timer"}

// unknownWorld is a Home Assistant in which every tool above R0 reaches
// its write with argsFor: an entity <domain>.guests for every domain a
// tool acts on, the helper guests in every helper domain, the scene,
// script and automation evening, the area kitchen, the label spare and
// the light light.desk; every rule needed opens it.
func unknownWorld(t *testing.T, home *provisiontest.Home) {
	t.Helper()
	home.Backup = &provisiontest.Backup{Agents: []string{"hassio.local"}}
	entries := map[string]string{
		"light.desk":         desk,
		"scene.evening":      storedSceneEntry,
		"script.evening":     storedScriptEntry,
		"automation.evening": storedAutomationEntry,
		// The update update_install names, on Samba's device.
		"update.core_samba_update": `{"entity_id":"update.core_samba_update","labels":[],"device_id":"dev-core_samba",` +
			`"area_id":null,"platform":"hassio","unique_id":"core_samba_version_latest","name":null,"original_name":null,` +
			`"icon":null,"device_class":null,"original_device_class":null,"entity_category":null}`,
	}
	states := []string{`{"entity_id":"light.desk","state":"on","attributes":{}}`, `{"entity_id":"update.core_samba_update","state":"on","attributes":{"installed_version":"12.3.0",` +
		`"latest_version":"12.4.0","in_progress":false,"supported_features":29}}`}
	all := catalog.All()
	for i := range all {
		tool := &all[i]
		if tool.Tier != catalog.R1 {
			continue
		}
		domain, _, _ := strings.Cut(tool.Name, "_")
		for _, d := range append(slices.Clone(helperDomains), "alarm_control_panel", "media_player", "water_heater", "lawn_mower") {
			if strings.HasPrefix(tool.Name, d+"_") {
				domain = d
			}
		}
		id := domain + ".guests"
		if _, ok := entries[id]; ok {
			continue
		}
		entries[id] = sceneEntity(id, "demo", "null", "null", "null", "airlock")
		attributes := `{}`
		if domain == "media_player" {
			// The source list media_player_select_source is checked against.
			attributes = `{"source_list":["TV"],"sound_mode_list":["Movie"]}`
		}
		switch domain {
		case "lock", "alarm_control_panel":
			// Every feature lock_open and the arm tools require (ADR 0028).
			attributes = `{"supported_features":63}`
		case "text", "input_text":
			// The mode the text tools read (ADR 0033).
			attributes = `{"mode":"text"}`
		case "input_datetime":
			// The kind the date tool reads (ADR 0033).
			attributes = `{"has_date":false,"has_time":true}`
		case "light":
			// What the light tools read of the light (ADR 0034).
			attributes = `{"supported_color_modes":["color_temp","hs"],"supported_features":4,"effect_list":["Rainbow"],` +
				`"min_color_temp_kelvin":2000,"max_color_temp_kelvin":6500}`
		}
		states = append(states, `{"entity_id":"`+id+`","state":"on","attributes":`+attributes+`}`)
	}
	helpers := map[string]map[string]string{}
	for _, d := range helperDomains {
		id := d + ".guests"
		entries[id] = `{"entity_id":"` + id + `","labels":["airlock"],"device_id":null,"area_id":null,"platform":"` + d +
			`","unique_id":"guest_mode","name":null,"original_name":"Guests","icon":null,"device_class":null,` +
			`"original_device_class":null,"entity_category":null,"capabilities":` + capabilitiesOf(id) + `}`
		helpers[d] = map[string]string{"guest_mode": `{"name":"Guests","mode":"text"}`}
	}
	listed, keyed := make([]string, 0, len(entries)), make([]string, 0, len(entries))
	for _, id := range slices.Sorted(func(yield func(string) bool) {
		for id := range entries {
			if !yield(id) {
				return
			}
		}
	}) {
		listed = append(listed, entries[id])
		keyed = append(keyed, `"`+id+`":`+entries[id])
	}
	home.Mu.Lock()
	defer home.Mu.Unlock()
	home.Helpers = helpers
	home.Scenes = map[string]string{"s1": `{"id":"s1","name":"Evening","entities":{"input_boolean.guests":{"state":"on"}}}`}
	// script.guests and automation.guests, which the run tools name, are
	// of the platform demo above: what they run is not read, so they wait.
	home.Scripts = map[string]string{"evening": scriptConfig(t, turnOn("light.desk")), "guests": `{}`}
	home.Automations = map[string]string{
		automationKey: automationConfig(t, []any{lightOn("light.desk")}, []any{turnOn("light.desk")}), "guests": `{}`,
	}
	home.States = map[string]string{"automation.evening": "on"}
	home.CoreResults["config/entity_registry/list"] = "[" + strings.Join(listed, ",") + "]"
	home.CoreResults["config/entity_registry/get_entries"] = "{" + strings.Join(keyed, ",") + "}"
	home.CoreResults["config/area_registry/list"] = "[" + kitchenArea + "]"
	home.CoreResults["config/label_registry/list"] = labels
	home.CoreResults["get_config"] = metricConfig
	// The App the App actions name.
	home.CoreResults["config/device_registry/list"] = `[{"id":"dev-core_samba","identifiers":[["hassio","core_samba"]],` +
		`"model":"Home Assistant App","name":"Samba share","labels":[],"area_id":null}]`
	home.CoreResults["get_states"] = "[" + strings.Join(states, ",") + "]"
	home.Dashboards = map[string]string{"airlock-energy": energyDashboard}
	home.DashboardConfigs = map[string]string{"airlock-energy": storedDeskTile(t)}
}

// unknownArgs is argsFor in unknownWorld: a script is created under a
// key not taken, and a scene, script or automation deleted is the stored
// evening.
func unknownArgs(tool *catalog.Tool) map[string]any {
	switch kind, verb, _ := strings.Cut(tool.Name, "_"); {
	case tool.Name == "script_create":
		return map[string]any{"object_id": "night", "name": "Night", "sequence": []any{turnOn("light.desk")}}
	case verb == "delete" && (kind == "scene" || kind == "script" || kind == "automation"):
		return map[string]any{"entity_id": kind + ".evening"}
	}
	return argsFor(tool)
}

// unknownRules are the rules of unknownWorld: read and control
// everything, every kind of configuration opened with approval, and
// backups, restarts, App actions and updates asked for.
var unknownRules = []string{
	askForBackups, askForRestarts, askForApps, askForUpdates,
	readEverything, controlEverything, opens("helper", everything), opens("area", everything), opens("label", everything),
	opens("entity", everything), opens("scene", everything), opens("script", everything), opens("automation", everything),
	opens("dashboard", everything),
}

// reached calls the tool as argsFor says, approved on the page where it
// asks, with the withholder holding while hold is set around the call
// that runs; it returns the answer, the record of the call's outcome and
// what the withholder held.
func (r *running) reached(t *testing.T, w *withholder, accessToken string, tool *catalog.Tool, hold bool) (text string, outcome auditRecord, held []string) {
	t.Helper()
	args := unknownArgs(tool)
	if waitsForTheOwner(tool) {
		if text, _ := r.callToolWith(t, accessToken, tool.Name, args); !strings.HasPrefix(text, "NOT RUN YET") {
			t.Fatalf("before the approval: %s", text)
		}
		waiting := r.approvals(t)
		if len(waiting) != 1 {
			t.Fatalf("%d waiting", len(waiting))
		}
		if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
			t.Fatalf("approve: status %d: %s", got.status, got.body)
		}
	}
	w.heldRequests()
	w.on.Store(hold)
	text, _ = r.callToolWith(t, accessToken, tool.Name, args)
	w.on.Store(false)
	held = w.heldRequests()
	records, _ := auditRecords(t, r.dataDir)
	var intent uint64
	for _, rec := range records {
		if rec.Phase == audit.PhaseIntent && rec.Tool == tool.Name {
			intent = rec.Seq
		}
	}
	for _, rec := range records {
		if intent != 0 && rec.Intent == intent {
			outcome = rec
		}
	}
	return text, outcome, held
}

// Every tool that writes, served as main builds it, records a write whose
// answer Home Assistant never sent as outcome_unknown, closing its intent:
// the stand-in carries the write out and its answer is withheld until the
// server's timeout. The gate marks it, not the tool, so no tool is left
// out. The control: the same calls answered leave no outcome_unknown.
func TestEveryWritingToolRecordsALostAnswerAsUnknown(t *testing.T) {
	t.Parallel()
	tiers := map[catalog.Tier]int{}
	for _, tool := range catalog.All() {
		// R0 and R4 only read: R4 reaches no Core at all.
		if tool.Tier == catalog.R0 || tool.Tier == catalog.R4 {
			continue
		}
		tiers[tool.Tier]++
		for _, hold := range []bool{true, false} {
			name := tool.Name + map[bool]string{true: "/held", false: "/answered"}[hold]
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				home := provisiontest.NewHome(t)
				home.CoreResults = map[string]string{}
				w, change := withholding(t, home)
				r := launch(t, launchSpec{home: home, options: `{"public_url":"` + publicURL + `"}`, change: change})
				unknownWorld(t, home)
				r.setRules(t, unknownRules...)
				accessToken := r.authorize(t, "local")

				text, outcome, held := r.reached(t, w, accessToken, &tool, hold)
				if len(held) == 0 {
					t.Fatalf("the tool sent no write: %s; outcome %+v", text, outcome)
				}
				if hold != (outcome.Event == audit.EventOutcomeUnknown) {
					t.Fatalf("held %v: outcome %+v, want event %s = %t: %s", held, outcome, audit.EventOutcomeUnknown, hold, text)
				}
				if hold && !strings.HasPrefix(outcome.Result, "unknown: ") {
					t.Fatalf("outcome %+v: %s", outcome, text)
				}
			})
		}
	}
	if tiers[catalog.R1] == 0 || tiers[catalog.R2] == 0 {
		t.Fatalf("the catalogue's writing tools by tier: %v", tiers)
	}
}

// A write Home Assistant got and had not answered when the stop came is
// recorded as outcome_unknown, closing its intent, and its result names
// the stop as the cause: the cut reaches the request as the server's own
// cause, not as a bare cancellation. TestAWriteCutAtTheStopHasItsOutcome
// is the control: a handler cut before it sent anything stays an error.
func TestAWriteHeldAtTheStopIsRecordedAsUnknownNamingTheStop(t *testing.T) {
	t.Parallel()
	home := provisiontest.NewHome(t)
	home.CoreResults = map[string]string{}
	w, withhold := withholding(t, home)
	r := launch(t, launchSpec{home: home, options: `{"public_url":"` + publicURL + `"}`, change: func(env *environment) {
		withhold(env)
		env.toolTimeout = 0 // the server's own: the stop comes first
		env.shutdownGrace = 500 * time.Millisecond
	}})
	unknownWorld(t, home)
	r.setRules(t, unknownRules...)
	accessToken := r.authorize(t, "local")

	w.heldRequests()
	w.on.Store(true)
	r.callInBackground(accessToken, "switch_turn_on", map[string]any{"entity_id": "switch.guests"})
	deadline := time.Now().Add(10 * time.Second)
	for !slices.Contains(w.heldRequests(), "call_service switch.turn_on") {
		if time.Now().After(deadline) {
			t.Fatalf("the write was not sent; log:\n%s", r.log.String())
		}
		time.Sleep(5 * time.Millisecond)
	}
	r.stop()

	records, summary := auditRecords(t, r.dataDir)
	var intent uint64
	for _, rec := range records {
		if rec.Phase == audit.PhaseIntent && rec.Tool == "switch_turn_on" {
			intent = rec.Seq
		}
	}
	var outcomes []auditRecord
	for _, rec := range records {
		if intent != 0 && rec.Intent == intent {
			outcomes = append(outcomes, rec)
		}
	}
	if len(summary.Open) != 0 || len(outcomes) != 1 || outcomes[0].Event != audit.EventOutcomeUnknown ||
		!strings.Contains(outcomes[0].Result, "the server is stopping") {
		t.Fatalf("open intents %+v, outcomes of intent %d: %+v, want one %s naming the stop; log:\n%s",
			summary.Open, intent, outcomes, audit.EventOutcomeUnknown, r.log.String())
	}
}

// seedJournal records the changes in the journal of a data directory, as
// a process before the server would have left them: each recorded and,
// where failed is set, settled as failed. It returns their ids.
func seedJournal(t *testing.T, dataDir string, seeded ...changes.Change) []string {
	t.Helper()
	journal, err := changes.Open(filepath.Join(dataDir, "changes.json"), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, len(seeded))
	for i := range seeded {
		c := seeded[i]
		failed, unconfirmed := c.Failed, c.Unconfirmed
		c.Failed, c.Unconfirmed = "", ""
		recorded, err := journal.Record(context.Background(), c)
		if err != nil {
			t.Fatal(err)
		}
		if failed != "" {
			if err := journal.Settle(context.Background(), recorded.ID, "", failed, nil); err != nil {
				t.Fatal(err)
			}
		}
		if unconfirmed != "" {
			if err := journal.Unconfirm(context.Background(), recorded.ID, unconfirmed, ""); err != nil {
				t.Fatal(err)
			}
		}
		ids = append(ids, recorded.ID)
	}
	return ids
}

// seededChange is a helper update a process before the server recorded
// under the intent.
func seededChange(intent uint64) changes.Change {
	return changes.Change{
		Client: "client-a", Tool: "input_boolean_update", Kind: "input_boolean", Object: "guest_mode", Intent: intent,
		Before: json.RawMessage(`{"name":"Old"}`), After: json.RawMessage(`{"name":"New"}`),
	}
}

// A change whose write a process before the server announced and never
// closed may have been made: the start notes it as unconfirmed, so that
// it stays standing and undoable, never read as made. A change settled as
// failed under an intent left open stays as it was, and so does one
// noted before. The note is taken from every intent the log holds closed
// as unknown, so a start after one that closed the intent and failed
// before it noted the journal makes it good.
func TestAChangeLeftOpenByAStopIsUnconfirmedAtTheNextStart(t *testing.T) {
	t.Parallel()
	intentOf := func(tool string) audit.Entry {
		e := seededIntent
		e.Tool = tool
		return e
	}
	for _, tc := range []struct {
		name   string
		seeded []audit.Entry
	}{
		{"left open", []audit.Entry{intentOf("input_boolean_update"), intentOf("input_boolean_update"), intentOf("input_boolean_update")}},
		{"closed as unknown before", []audit.Entry{
			intentOf("input_boolean_update"), intentOf("input_boolean_update"), intentOf("input_boolean_update"),
			{Event: audit.EventOutcomeUnknown, Intent: 1},
			{Event: audit.EventOutcomeUnknown, Intent: 2},
			{Event: audit.EventOutcomeUnknown, Intent: 3},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var ids []string
			left, failed, noted := seededChange(1), seededChange(2), seededChange(3)
			failed.Failed, noted.Unconfirmed = "refused by home assistant", "noted before"
			r := launch(t, launchSpec{prepare: func(r *running) {
				seedAudit(t, filepath.Join(r.dataDir, "audit.jsonl"), tc.seeded...)
				ids = seedJournal(t, r.dataDir, left, failed, noted)
			}})
			r.stop()

			byID := map[string]changes.Change{}
			for _, c := range r.journal(t) {
				byID[c.ID] = c
			}
			if c := byID[ids[0]]; c.Unconfirmed == "" || c.Failed != "" {
				t.Errorf("the change left open: %+v, want unconfirmed", c)
			}
			if c := byID[ids[1]]; c.Unconfirmed != "" || c.Failed != failed.Failed {
				t.Errorf("the change settled as failed: %+v, want it as it was", c)
			}
			if c := byID[ids[2]]; c.Unconfirmed != noted.Unconfirmed {
				t.Errorf("the change noted before: %+v, want its note kept", c)
			}
			if _, summary := auditRecords(t, r.dataDir); len(summary.Open) != 0 || len(summary.Unknown) != 3 {
				t.Errorf("the log after the start: %+v, want three intents closed as unknown", summary)
			}
		})
	}
}
