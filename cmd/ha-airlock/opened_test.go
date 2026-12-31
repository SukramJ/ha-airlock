// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/panel"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

// kitchenOn lets profile local control what lies in the kitchen.
const kitchenOn = `{"id":"kitchen-on","name":"Kitchen on","enabled":true,"clients":{"profile":"local"},` +
	`"subject":{"areas":["kitchen"]},"except":{},"classes":["control"],"effect":"allow"}`

// groundOn lets profile local control what lies on the ground floor.
const groundOn = `{"id":"ground-on","name":"Ground on","enabled":true,"clients":{"profile":"local"},` +
	`"subject":{"floors":["ground"]},"except":{},"classes":["control"],"effect":"allow"}`

// lamp is a registry entry of a light, as get_entries and list answer it.
type lamp struct {
	id, entry, area, name string
}

func (l lamp) json() string {
	area, name := "null", "null"
	if l.area != "" {
		area = `"` + l.area + `"`
	}
	if l.name != "" {
		name = `"` + l.name + `"`
	}
	return `{"id":"` + l.entry + `","entity_id":"` + l.id + `","labels":[],"device_id":null,"area_id":` + area +
		`,"platform":"demo","name":` + name + `,"original_name":"Lamp","device_class":null,"original_device_class":null,` +
		`"entity_category":null,"unique_id":"` + l.entry + `"}`
}

// registryOf is what the stand-in answers for the lamps and the areas.
func registryOf(areas string, lamps ...lamp) map[string]string {
	list, entries, states := make([]string, 0, len(lamps)), make([]string, 0, len(lamps)), make([]string, 0, len(lamps))
	for _, l := range lamps {
		list = append(list, l.json())
		entries = append(entries, `"`+l.id+`":`+l.json())
		states = append(states, `{"entity_id":"`+l.id+`","state":"off","attributes":{}}`)
	}
	return map[string]string{
		"config/area_registry/list":          areas,
		"config/entity_registry/list":        "[" + strings.Join(list, ",") + "]",
		"config/entity_registry/get_entries": "{" + strings.Join(entries, ",") + "}",
		"config/entity_registry/get":         lamps[0].json(),
		"get_states":                         "[" + strings.Join(states, ",") + "]",
	}
}

const (
	kitchen          = `[{"area_id":"kitchen","name":"Kitchen","floor_id":null,"labels":[]}]`
	kitchenOnGround  = `[{"area_id":"kitchen","name":"Kitchen","floor_id":"ground","labels":[]}]`
	entityRegistryEv = "entity_registry_updated"
)

// put sets what the stand-in answers from now on.
func (r *running) put(results map[string]string) {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	for command, result := range results {
		r.home.CoreResults[command] = result
	}
}

// passes counts the watcher's passes that ended, successful or not.
func (r *running) passes() int {
	log := r.log.String()
	return strings.Count(log, "the registries were compared with the baseline") +
		strings.Count(log, "the registries could not be compared with the baseline")
}

// fire fires an event in the stand-in and waits for the pass it causes.
func (r *running) fire(t *testing.T, eventType, data string) {
	t.Helper()
	before := r.passes()
	r.home.Events.Fire(eventType, data)
	deadline := time.Now().Add(10 * time.Second)
	for r.passes() == before {
		if time.Now().After(deadline) {
			t.Fatalf("no pass followed %s; log:\n%s", eventType, r.log.String())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

type shownOpening struct {
	Client  string   `json:"client"`
	Profile string   `json:"profile"`
	Class   string   `json:"class"`
	Before  string   `json:"before"`
	Now     string   `json:"now"`
	Rules   []string `json:"rules"`
}

type shownOpened struct {
	Watch watchState `json:"watch"`
	Items []struct {
		EntityID string         `json:"entity_id"`
		New      bool           `json:"new"`
		Hash     string         `json:"hash"`
		Openings []shownOpening `json:"openings"`
	} `json:"items"`
}

// opened reads the page's list of what a change in Home Assistant opened.
func (r *running) opened(t *testing.T) shownOpened {
	t.Helper()
	got := r.apiRequest(t, http.MethodGet, "/api/v1/opened", "admin-user-id", "system-admin", r.pageToken(t))
	var out shownOpened
	if got.status != http.StatusOK || json.Unmarshal([]byte(got.body), &out) != nil {
		t.Fatalf("opened: status %d: %s", got.status, got.body)
	}
	return out
}

// acknowledge acknowledges entities as the page shows them.
func (r *running) acknowledge(t *testing.T, items ...[2]string) page {
	t.Helper()
	acks := make([]string, 0, len(items))
	for _, it := range items {
		acks = append(acks, `{"entity_id":"`+it[0]+`","hash":"`+it[1]+`"}`)
	}
	return r.apiSend(t, http.MethodPost, "/api/v1/opened/acknowledge", `{"items":[`+strings.Join(acks, ",")+`]}`,
		"admin-user-id", "system-admin", r.pageToken(t))
}

// auditEvents returns the records of the event type in the running
// server's audit log.
func (r *running) auditEvents(t *testing.T, event string) []map[string]json.RawMessage {
	t.Helper()
	var out []map[string]json.RawMessage
	for line := range strings.Lines(r.auditText(t)) {
		var rec struct {
			Entry map[string]json.RawMessage `json:"entry"`
		}
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatal(err)
		}
		var e string
		_ = json.Unmarshal(rec.Entry["event"], &e)
		if e == event {
			out = append(out, rec.Entry)
		}
	}
	return out
}

// startWatched starts a server whose Home Assistant holds the lamps from
// its first pass on, with the rules given beside read-everything, and one
// approved client of profile local.
func startWatched(t *testing.T, areas string, rules []string, lamps ...lamp) *running {
	t.Helper()
	r := launch(t, launchSpec{options: `{"public_url":"` + publicURL + `"}`, prepare: func(r *running) {
		r.home.CoreResults = registryOf(areas, lamps...)
	}})
	r.setRules(t, append([]string{readEverything}, rules...)...)
	r.authorize(t, "local")
	return r
}

// Row 7 of ADR 0007's order of building, on the server as main builds it:
// an entity moved into an area a rule opens is listed with the client, the
// class, the effect before and now and the rule, and recorded in the audit
// log; the opening says what the in-force view says for the same cell. The
// control is a rename of the same entity in the same way: listed nothing.
func TestServedMoveIntoAnOpenedAreaIsListedAndRecorded(t *testing.T) {
	t.Parallel()
	r := startWatched(t, kitchen, []string{kitchenOn}, lamp{id: "light.a", entry: "e-a"})

	// The control: a rename fires the same event and opens nothing.
	r.put(registryOf(kitchen, lamp{id: "light.a", entry: "e-a", name: "Desk"}))
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.a","changes":{"name":null}}`)
	if got := r.opened(t); len(got.Items) != 0 || got.Watch.State != "watching" || got.Watch.Pending != 0 {
		t.Fatalf("after a rename: %+v", got)
	}

	r.put(registryOf(kitchen, lamp{id: "light.a", entry: "e-a", name: "Desk", area: "kitchen"}))
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.a","changes":{"area_id":null}}`)
	got := r.opened(t)
	want := shownOpening{Client: testClientID, Profile: "local", Class: "control", Before: "deny", Now: "allow", Rules: []string{"kitchen-on"}}
	if len(got.Items) != 1 || got.Items[0].EntityID != "light.a" || got.Items[0].New || len(got.Items[0].Openings) != 1 ||
		!openingIs(got.Items[0].Openings[0], want) || got.Watch.Pending != 1 {
		t.Fatalf("after the move: %+v", got)
	}
	recorded := r.auditEvents(t, "registry_opened")
	if len(recorded) != 1 || !strings.Contains(string(recorded[0]["arguments"]), `"entity":"light.a"`) ||
		string(recorded[0]["rules"]) != `["kitchen-on"]` {
		t.Fatalf("audit: %v", recorded)
	}
	// One verdict: the in-force view's cell for the entity and the class.
	_, inForce, body := r.inForce(t, "&class=control")
	for _, row := range inForce.Rows {
		if row.EntityID == "light.a" && row.Classes["control"].Effect != want.Now {
			t.Fatalf("in force says %+v, the opening %s", row.Classes["control"], want.Now)
		}
	}
	if !strings.Contains(body, `"light.a"`) {
		t.Fatalf("in force does not list light.a: %s", body)
	}
	// The owner is told outside the page, by a notice that names nothing.
	r.home.Mu.Lock()
	told := slices.Contains(r.home.Services, "persistent_notification.create "+provisiontest.OpenedNotice)
	r.home.Mu.Unlock()
	if !told {
		t.Fatalf("no notice: %v", r.home.Services)
	}
	// A further pass records it no second time.
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.a","changes":{}}`)
	if n := len(r.auditEvents(t, "registry_opened")); n != 1 {
		t.Fatalf("recorded %d times", n)
	}
}

func openingIs(got, want shownOpening) bool {
	return got.Client == want.Client && got.Profile == want.Profile && got.Class == want.Class &&
		got.Before == want.Before && got.Now == want.Now && slices.Equal(got.Rules, want.Rules)
}

// The event is a trigger only. An area moved to a floor fires an event
// that names no entity and no change; the full read finds the entity it
// opened. An event whose payload claims a move that did not happen opens
// nothing: the listing follows the registry.
func TestServedEventIsOnlyATrigger(t *testing.T) {
	t.Parallel()
	r := startWatched(t, kitchen, []string{groundOn}, lamp{id: "light.a", entry: "e-a", area: "kitchen"}, lamp{id: "light.b", entry: "e-b"})

	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.b","changes":{"area_id":"cellar"}}`)
	if got := r.opened(t); len(got.Items) != 0 {
		t.Fatalf("a payload that lies was believed: %+v", got)
	}

	r.put(registryOf(kitchenOnGround, lamp{id: "light.a", entry: "e-a", area: "kitchen"}, lamp{id: "light.b", entry: "e-b"}))
	r.fire(t, "area_registry_updated", `{"action":"update","area_id":"kitchen"}`)
	got := r.opened(t)
	if len(got.Items) != 1 || got.Items[0].EntityID != "light.a" {
		t.Fatalf("after the floor moved: %+v", got)
	}
}

// Missed events: while the subscription is refused the state is behind;
// a change made then, with no event, is listed once the subscription is
// back, by the pass that follows it.
func TestServedChangeWhileTheConnectionWasLostIsListedAfter(t *testing.T) {
	t.Parallel()
	r := startWatched(t, kitchen, []string{kitchenOn}, lamp{id: "light.a", entry: "e-a"})

	r.home.Mu.Lock()
	r.home.CoreFail = map[string]string{"subscribe_events": "unauthorized"}
	r.home.Mu.Unlock()
	r.home.Events.Drop()
	behind := r.waitWatch(t, "behind", func(w watchState) bool { return w.State == "behind" })
	if behind.BehindSince.IsZero() {
		t.Fatalf("behind since when? %+v", behind)
	}
	r.put(registryOf(kitchen, lamp{id: "light.a", entry: "e-a", area: "kitchen"}))
	r.home.Mu.Lock()
	r.home.CoreFail = nil
	r.home.Mu.Unlock()
	r.waitWatch(t, "watching again with light.a pending", func(w watchState) bool { return w.State == "watching" && w.Pending == 1 })
	if got := r.opened(t); len(got.Items) != 1 || got.Items[0].EntityID != "light.a" {
		t.Fatalf("after reconnect: %+v", got)
	}
}

// Restart: the baseline outlives the server. A change made while it is
// stopped is listed by the next server on the same data directory. The
// first server, with no baseline, took the present and recorded why, and
// listed nothing.
func TestServedChangeWhileStoppedIsListedByTheNextServer(t *testing.T) {
	t.Parallel()
	first := startWatched(t, kitchen, []string{kitchenOn}, lamp{id: "light.a", entry: "e-a"})
	if got := first.opened(t); len(got.Items) != 0 || got.Watch.Since.IsZero() {
		t.Fatalf("first start: %+v", got)
	}
	taken := first.auditEvents(t, "registry_baseline")
	if len(taken) != 1 || !strings.Contains(string(taken[0]["result"]), "no baseline was kept") {
		t.Fatalf("first start recorded %v", taken)
	}
	first.stop()

	first.put(registryOf(kitchen, lamp{id: "light.a", entry: "e-a", area: "kitchen"}))
	second := launch(t, launchSpec{home: first.home, dataDir: first.dataDir})
	if got := second.opened(t); len(got.Items) != 1 || got.Items[0].EntityID != "light.a" {
		t.Fatalf("after the restart: %+v", got)
	}
	if n := len(second.auditEvents(t, "registry_baseline")); n != 1 {
		t.Fatalf("the restart took a new baseline: %d records", n)
	}
}

// The gate does not read the watcher: with the baseline holding light.a
// in the kitchen, a move out of it that fired no event is what the gate
// decides a call by.
func TestServedCallIsDecidedByTheRegistryOfNowNotTheBaseline(t *testing.T) {
	t.Parallel()
	r := startWatched(t, kitchen, []string{kitchenOn}, lamp{id: "light.a", entry: "e-a", area: "kitchen"})
	token := r.authorize(t, "local")
	if text, isError := r.callToolWith(t, token, "light_turn_on", map[string]string{"entity_id": "light.a"}); isError {
		t.Fatalf("the control: the call in the kitchen was refused: %s", text)
	}
	r.put(registryOf(kitchen, lamp{id: "light.a", entry: "e-a"}))
	if _, isError := r.callToolWith(t, token, "light_turn_on", map[string]string{"entity_id": "light.a"}); !isError {
		t.Fatal("a call outside the kitchen was allowed by what the baseline holds")
	}
	if decision, _ := r.lastCall(t, "light_turn_on"); decision != "deny" {
		t.Fatalf("decision %s", decision)
	}
}

// Fail closed: a registry that cannot be read is unreadable, not
// "nothing opened", and advances nothing; a baseline file that cannot be
// read is set aside, recorded, and replaced by the present, never taken
// for an empty one.
func TestServedWatcherFailsClosed(t *testing.T) {
	t.Parallel()
	t.Run("unreadable registry", func(t *testing.T) {
		t.Parallel()
		r := startWatched(t, kitchen, []string{kitchenOn}, lamp{id: "light.a", entry: "e-a"})
		baseline := filepath.Join(r.dataDir, "registry-baseline.json")
		before, err := os.ReadFile(baseline) //nolint:gosec // below t.TempDir
		if err != nil {
			t.Fatal(err)
		}
		r.put(registryOf(kitchen, lamp{id: "light.a", entry: "e-a", area: "kitchen"}))
		r.home.Mu.Lock()
		r.home.CoreFail = map[string]string{"config/entity_registry/list": "unknown_error"}
		r.home.Mu.Unlock()
		r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.a","changes":{"area_id":null}}`)
		if w := r.watched(t); w.State != "unreadable" || w.Error == "" {
			t.Fatalf("state %+v", w)
		}
		after, err := os.ReadFile(baseline) //nolint:gosec // below t.TempDir
		if err != nil || !bytes.Equal(after, before) {
			t.Fatalf("the baseline moved: %v", err)
		}
	})
	t.Run("unreadable baseline", func(t *testing.T) {
		t.Parallel()
		r := launch(t, launchSpec{options: `{"public_url":"` + publicURL + `"}`, prepare: func(r *running) {
			r.home.CoreResults = registryOf(kitchen, lamp{id: "light.a", entry: "e-a"})
			if err := os.WriteFile(filepath.Join(r.dataDir, "registry-baseline.json"), []byte("{not json"), 0o600); err != nil {
				t.Fatal(err)
			}
		}})
		taken := r.auditEvents(t, "registry_baseline")
		if len(taken) != 1 || !strings.Contains(string(taken[0]["result"]), "could not be read") {
			t.Fatalf("recorded %v", taken)
		}
		if kept, err := os.ReadFile(filepath.Join(r.dataDir, "registry-baseline.json.unreadable")); err != nil || string(kept) != "{not json" {
			t.Fatalf("the unreadable file was not kept: %v", err)
		}
		if w := r.watched(t); w.State != "watching" || w.Since.IsZero() {
			t.Fatalf("state %+v", w)
		}
	})
}

// An acknowledgment is bound to the state shown: as shown, the entity
// leaves the list and the administrator is recorded; moved again in
// between, the answer is 409 and it stays listed.
func TestServedAcknowledgmentIsBoundToTheStateShown(t *testing.T) {
	t.Parallel()
	r := startWatched(t, kitchen, []string{kitchenOn}, lamp{id: "light.a", entry: "e-a"})
	r.put(registryOf(kitchen, lamp{id: "light.a", entry: "e-a", area: "kitchen"}))
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.a","changes":{"area_id":null}}`)
	shown := r.opened(t)
	if len(shown.Items) != 1 {
		t.Fatalf("listed %+v", shown)
	}

	// Moved again, to the kitchen with a new name: another state.
	r.put(registryOf(kitchen, lamp{id: "light.a", entry: "e-a", area: "kitchen", name: "Other"}))
	r.put(map[string]string{"config/entity_registry/get_entries": `{"light.a":` +
		strings.Replace(lamp{id: "light.a", entry: "e-a", area: "kitchen"}.json(), `"labels":[]`, `"labels":["new"]`, 1) + `}`})
	if got := r.acknowledge(t, [2]string{"light.a", shown.Items[0].Hash}); got.status != http.StatusConflict ||
		!strings.Contains(got.body, "error.opened.not_as_shown") {
		t.Fatalf("acknowledged a state not shown: %d %s", got.status, got.body)
	}
	if got := r.opened(t); len(got.Items) != 1 {
		t.Fatalf("after the refused acknowledgment: %+v", got)
	}

	now := r.opened(t)
	if got := r.acknowledge(t, [2]string{"light.a", now.Items[0].Hash}); got.status != http.StatusOK {
		t.Fatalf("acknowledge: %d %s", got.status, got.body)
	}
	if got := r.opened(t); len(got.Items) != 0 || got.Watch.Pending != 0 {
		t.Fatalf("after the acknowledgment: %+v", got)
	}
	acked := r.auditEvents(t, "registry_acknowledged")
	if len(acked) != 1 || string(acked[0]["approver"]) != `"admin-user-id"` {
		t.Fatalf("audit: %v", acked)
	}
	r.home.Mu.Lock()
	dismissed := slices.Contains(r.home.Services, "persistent_notification.dismiss "+provisiontest.OpenedNotice)
	r.home.Mu.Unlock()
	if !dismissed {
		t.Fatalf("the notice stayed: %v", r.home.Services)
	}
}

// Rules do not fake a notice: a rule loosened on the page, with no change
// in Home Assistant, lists nothing; a deny added clears what is pending.
func TestServedRuleChangeNeitherRaisesNorKeepsANotice(t *testing.T) {
	t.Parallel()
	r := startWatched(t, kitchen, nil, lamp{id: "light.a", entry: "e-a", area: "kitchen"})
	r.setRules(t, readEverything, kitchenOn)
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.a","changes":{}}`)
	if got := r.opened(t); len(got.Items) != 0 {
		t.Fatalf("a loosened rule raised %+v", got)
	}

	r.put(registryOf(kitchen, lamp{id: "light.b", entry: "e-b", area: "kitchen"}, lamp{id: "light.a", entry: "e-a", area: "kitchen"}))
	r.fire(t, entityRegistryEv, `{"action":"create","entity_id":"light.b"}`)
	if got := r.opened(t); len(got.Items) != 1 || got.Items[0].EntityID != "light.b" || !got.Items[0].New {
		t.Fatalf("a new entity in the kitchen: %+v", got)
	}
	denyB := `{"id":"no-b","name":"No b","enabled":true,"clients":{},"subject":{"entities":["light.b"]},"except":{},` +
		`"classes":["read","control"],"effect":"deny"}`
	r.setRules(t, readEverything, kitchenOn, denyB)
	r.waitWatch(t, "cleared", func(w watchState) bool { return w.Pending == 0 })
	if got := r.opened(t); len(got.Items) != 0 {
		t.Fatalf("after the deny: %+v", got)
	}
}

// The watcher only reads: of what it sent Home Assistant in the tests
// above' kind of run, nothing but reads and subscriptions.
func TestServedWatcherSendsOnlyReads(t *testing.T) {
	t.Parallel()
	r := launch(t, launchSpec{prepare: func(r *running) {
		r.home.CoreResults = registryOf(kitchen, lamp{id: "light.a", entry: "e-a"})
	}})
	r.put(registryOf(kitchen, lamp{id: "light.a", entry: "e-a", area: "kitchen"}))
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.a","changes":{}}`)
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	reads := []string{
		"get_states", "config/entity_registry/list", "config/entity_registry/get_entries", "config/device_registry/list",
		"config/device_registry/list_composite_splits", "config/area_registry/list",
	}
	if len(r.home.CoreCommands) == 0 {
		t.Fatal("the pass read nothing")
	}
	for _, c := range r.home.CoreCommands {
		if !slices.Contains(reads, c) {
			t.Errorf("the watcher sent %s", c)
		}
	}
}

// The page the server hands out mounts the card that lists what a change
// in Home Assistant opened, reads its route and acknowledges on it, and
// draws its state in both languages. Without it every Go test above stays
// green while the owner sees nothing.
func TestServedPageMountsTheOpenedCard(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")
	got := r.apiRequest(t, http.MethodGet, panel.AppPath+"/app.js", "admin-user-id", "system-admin", "")
	if got.status != http.StatusOK {
		t.Fatalf("app.js: status %d", got.status)
	}
	for _, want := range []string{
		`<airlock-opened`, `customElements.define("airlock-opened"`, `"api/v1/opened"`, `"api/v1/opened/acknowledge"`,
		`"opened.state.behind":"The connection to Home Assistant is lost; a change may have gone unseen"`,
		`"opened.state.behind":"Die Verbindung zu Home Assistant ist unterbrochen; eine Änderung kann unbemerkt geblieben sein"`,
	} {
		if !strings.Contains(got.body, want) {
			t.Errorf("the served page lacks %s", want)
		}
	}
}

// An entity whose opening a rule change hid comes back with the rule: a
// change in Home Assistant is accepted only by an acknowledgment, never by
// a rule that happened to be off when it was read. It is recorded once.
func TestServedOpeningHiddenByARuleComesBackWithIt(t *testing.T) {
	t.Parallel()
	r := startWatched(t, kitchen, []string{kitchenOn}, lamp{id: "light.a", entry: "e-a"})
	r.put(registryOf(kitchen, lamp{id: "light.a", entry: "e-a", area: "kitchen"}))
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.a","changes":{"area_id":null}}`)
	if got := r.opened(t); len(got.Items) != 1 {
		t.Fatalf("after the move: %+v", got)
	}

	r.setRules(t, readEverything)
	r.waitWatch(t, "cleared", func(w watchState) bool { return w.Pending == 0 })
	// A pass while the rule is off must not accept the move either.
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.a","changes":{}}`)
	if got := r.opened(t); len(got.Items) != 0 {
		t.Fatalf("with the rule off: %+v", got)
	}

	r.setRules(t, readEverything, kitchenOn)
	r.waitWatch(t, "listing light.a again", func(w watchState) bool { return w.Pending == 1 })
	if got := r.opened(t); len(got.Items) != 1 || got.Items[0].EntityID != "light.a" {
		t.Fatalf("with the rule on again: %+v", got)
	}
	if n := len(r.auditEvents(t, "registry_opened")); n != 1 {
		t.Fatalf("recorded %d times", n)
	}
}

// Without the App's slug every call but a read is stopped on both sides of
// a comparison, so nothing could be seen as opened: the watcher says it
// cannot decide and accepts nothing, rather than take Home Assistant as
// read for the baseline.
func TestServedWatcherWithoutTheAppsSlugAcceptsNothing(t *testing.T) {
	t.Parallel()
	r := launch(t, launchSpec{prepare: func(r *running) {
		r.home.NoAppSlug = true
		r.home.CoreResults = registryOf(kitchen, lamp{id: "light.a", entry: "e-a"})
	}})
	if w := r.watched(t); w.State != "unreadable" || !strings.Contains(w.Error, "own entities") {
		t.Fatalf("state %+v", w)
	}
	if _, err := os.Stat(filepath.Join(r.dataDir, "registry-baseline.json")); !os.IsNotExist(err) {
		t.Fatalf("a baseline was taken: %v", err)
	}
	if n := len(r.auditEvents(t, "registry_baseline")); n != 0 {
		t.Fatalf("recorded %d baselines", n)
	}
}

// A new entity is noticed for what a rule opens beyond reading it: under
// read-everything every new entity is readable, and that is the owner's
// rule, not a change to look at (the owner's decision of 2026-12-02). One
// in the kitchen is listed for control only; one outside it is not listed.
func TestServedNewEntityIsNoticedBeyondReadOnly(t *testing.T) {
	t.Parallel()
	r := startWatched(t, kitchen, []string{kitchenOn}, lamp{id: "light.a", entry: "e-a"})
	r.put(registryOf(kitchen, lamp{id: "light.a", entry: "e-a"}, lamp{id: "light.out", entry: "e-out"},
		lamp{id: "light.in", entry: "e-in", area: "kitchen"}))
	r.fire(t, entityRegistryEv, `{"action":"create","entity_id":"light.in"}`)
	got := r.opened(t)
	if len(got.Items) != 1 || got.Items[0].EntityID != "light.in" || !got.Items[0].New {
		t.Fatalf("listed %+v", got)
	}
	for _, o := range got.Items[0].Openings {
		if o.Class == "read" {
			t.Fatalf("a new entity was noticed for read: %+v", got.Items[0].Openings)
		}
	}
}

// An entity that goes and comes back under its registry id, as Core gives
// a deleted entry back to a creation under the same key, is noticed as new:
// a pass that finds it absent takes it out of the baseline. Without that,
// the same id and place hash the same and the return is never seen. The
// control: an unrelated rename beside it raises nothing.
func TestServedReturningEntityIsNoticedAsNew(t *testing.T) {
	t.Parallel()
	other := lamp{id: "light.b", entry: "e-b"}
	back := lamp{id: "light.in", entry: "e-in", area: "kitchen"}
	r := startWatched(t, kitchen, []string{kitchenOn}, other, back)
	if got := r.opened(t); len(got.Items) != 0 {
		t.Fatalf("at the start: %+v", got)
	}

	r.put(registryOf(kitchen, other))
	r.fire(t, entityRegistryEv, `{"action":"remove","entity_id":"light.in"}`)
	r.put(registryOf(kitchen, lamp{id: "light.b", entry: "e-b", name: "Desk"}))
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.b","changes":{"name":null}}`)
	if got := r.opened(t); len(got.Items) != 0 {
		t.Fatalf("after the removal and a rename: %+v", got)
	}

	r.put(registryOf(kitchen, lamp{id: "light.b", entry: "e-b", name: "Desk"}, back))
	r.fire(t, entityRegistryEv, `{"action":"create","entity_id":"light.in"}`)
	got := r.opened(t)
	if len(got.Items) != 1 || got.Items[0].EntityID != "light.in" || !got.Items[0].New {
		t.Fatalf("after the return: %+v", got)
	}
}

// An entity with a state and no registry entry that is absent for a pass,
// as while Core starts and its integrations have not set their states,
// stays in the baseline: when it is back it is the same entity, and what
// was accepted is not noticed again. Only an entity with a registry entry
// leaves the baseline when it is gone; Core gives back registry entries.
func TestServedStateOnlyEntityAbsentForAPassIsNotNoticedAgain(t *testing.T) {
	t.Parallel()
	sensorOn := `{"id":"sensor-on","name":"Sensor on","enabled":true,"clients":{"profile":"local"},` +
		`"subject":{"domains":["sensor"]},"except":{},"classes":["control"],"effect":"allow"}`
	withSensor := func(results map[string]string) map[string]string {
		results["get_states"] = strings.TrimSuffix(results["get_states"], "]") + `,{"entity_id":"sensor.s","state":"1","attributes":{}}]`
		// Core answers null for an entity it holds no entry of
		// (config/entity_registry/get_entries).
		results["config/entity_registry/get_entries"] = strings.TrimSuffix(results["config/entity_registry/get_entries"], "}") + `,"sensor.s":null}`
		return results
	}
	a := lamp{id: "light.a", entry: "e-a"}
	r := launch(t, launchSpec{options: `{"public_url":"` + publicURL + `"}`, prepare: func(r *running) {
		r.home.CoreResults = withSensor(registryOf(kitchen, a))
	}})
	r.setRules(t, readEverything, sensorOn)
	r.authorize(t, "local")
	if got := r.opened(t); len(got.Items) != 0 {
		t.Fatalf("at the start: %+v", got)
	}

	r.put(registryOf(kitchen, a))
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.a","changes":{}}`)
	r.put(withSensor(registryOf(kitchen, a)))
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.a","changes":{}}`)
	if got := r.opened(t); len(got.Items) != 0 {
		t.Fatalf("after the state came back: %+v", got)
	}
}

// While no client is approved nothing is opened to anyone, and the baseline
// stays: what moved meanwhile is listed once a client is approved. An
// entity removed meanwhile leaves the baseline, so that one which comes
// back under its id is new; one that did not change is not listed.
func TestServedChangeWithoutAnApprovedClientIsListedOnceThereIsOne(t *testing.T) {
	t.Parallel()
	still, moved, back := lamp{id: "light.still", entry: "e-s", area: "kitchen"}, lamp{id: "light.a", entry: "e-a"}, lamp{id: "light.back", entry: "e-b", area: "kitchen"}
	r := launch(t, launchSpec{options: `{"public_url":"` + publicURL + `"}`, prepare: func(r *running) {
		r.home.CoreResults = registryOf(kitchen, still, moved, back)
	}})
	r.setRules(t, readEverything, kitchenOn)
	moved.area = "kitchen"
	r.put(registryOf(kitchen, still, moved))
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.a","changes":{"area_id":null}}`)
	r.put(registryOf(kitchen, still, moved, back))
	r.fire(t, entityRegistryEv, `{"action":"create","entity_id":"light.back"}`)
	if got := r.opened(t); len(got.Items) != 0 || got.Watch.State != "watching" {
		t.Fatalf("with no client: %+v", got)
	}

	r.authorize(t, "local")
	// No event: the watcher asks for a client itself.
	r.waitWatch(t, "two pending", func(w watchState) bool { return w.Pending == 2 })
	got := r.opened(t)
	if len(got.Items) != 2 || got.Items[0].EntityID != "light.a" || got.Items[0].New || got.Items[1].EntityID != "light.back" || !got.Items[1].New {
		t.Fatalf("after the approval: %+v", got)
	}
}

// An entity whose area the area registry does not hold is skipped and
// counted; the others are compared. It keeps its baseline: placed again
// where a rule opens it, it is listed as moved, not as new. A lock whose
// device is not held does not stop the rest either, though no switch can be
// told apart from one that guards it.
func TestServedEntityThatCannotBePlacedDoesNotStopTheWatch(t *testing.T) {
	t.Parallel()
	a, lost := lamp{id: "light.a", entry: "e-a"}, lamp{id: "light.lost", entry: "e-l"}
	r := startWatched(t, kitchen, []string{kitchenOn}, a, lost)

	a.area, lost.area = "kitchen", "gone"
	r.put(registryOf(kitchen, a, lost))
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.a","changes":{"area_id":null}}`)
	got := r.opened(t)
	if len(got.Items) != 1 || got.Items[0].EntityID != "light.a" || got.Watch.State != "watching" || got.Watch.Skipped != 1 {
		t.Fatalf("with an entity in an unknown area: %+v", got)
	}

	lost.area = "kitchen"
	lock, plug := lamp{id: "lock.shed", entry: "e-k"}, lamp{id: "switch.plug", entry: "e-p", area: "kitchen"}
	results := registryOf(kitchen, a, lost, lock, plug)
	for _, command := range []string{"config/entity_registry/list", "config/entity_registry/get_entries"} {
		results[command] = strings.Replace(results[command], `"entity_id":"lock.shed","labels":[],"device_id":null`,
			`"entity_id":"lock.shed","labels":[],"device_id":"gone"`, 1)
	}
	r.put(results)
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.lost","changes":{"area_id":null}}`)
	got = r.opened(t)
	if len(got.Items) != 2 || got.Items[1].EntityID != "light.lost" || got.Items[1].New || got.Watch.Skipped != 2 {
		t.Fatalf("placed again, beside a lock on an unknown device: %+v", got)
	}
}
