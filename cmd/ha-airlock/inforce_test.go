// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

// shownCell is one cell of the page's in-force view.
type shownCell struct {
	Effect  string   `json:"effect"`
	Rules   []string `json:"rules"`
	NoMatch bool     `json:"no_match"`
	Raised  bool     `json:"raised"`
	Stop    string   `json:"stop"`
	// ByContent marks a run the gate decides by its content too.
	ByContent bool `json:"by_content"`
}

type shownInForce struct {
	RulesHash string `json:"rules_hash"`
	Client    struct {
		ID      string `json:"id"`
		Profile string `json:"profile"`
	} `json:"client"`
	ListRuns shownCell `json:"list_runs"`
	Rows     []struct {
		EntityID string               `json:"entity_id"`
		Classes  map[string]shownCell `json:"classes"`
	} `json:"items"`
}

// inForce asks the running server's page what is in force for the test
// client.
func (r *running) inForce(t *testing.T, query string) (status int, shown shownInForce, body string) {
	t.Helper()
	got := r.apiRequest(t, http.MethodGet, "/api/v1/in-force?client="+url.QueryEscape(testClientID)+query,
		"admin-user-id", "system-admin", r.pageToken(t))
	var out shownInForce
	if got.status == http.StatusOK {
		if err := json.Unmarshal([]byte(got.body), &out); err != nil {
			t.Fatalf("in-force: %v: %s", err, got.body)
		}
	}
	return got.status, out, got.body
}

// lastCall returns the decision and the rules of the last record of a
// call of the tool in the running server's audit log.
func (r *running) lastCall(t *testing.T, tool string) (decision string, rules []string) {
	t.Helper()
	decision, rules, _ = r.lastRecord(t, tool)
	return decision, rules
}

// lastRecord is lastCall with the record's result.
func (r *running) lastRecord(t *testing.T, tool string) (decision string, rules []string, result string) {
	t.Helper()
	found := false
	for line := range strings.Lines(r.auditText(t)) {
		var rec struct {
			Entry struct {
				Event, Tool, Decision, Result string
				Rules                         []string
			}
		}
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatal(err)
		}
		// A tool call's record is tool_call, or outcome_unknown where its
		// write got no answer (ADR 0016).
		if rec := rec.Entry; (rec.Event == "tool_call" || rec.Event == "outcome_unknown") && rec.Tool == tool {
			decision, rules, result, found = rec.Decision, rec.Rules, rec.Result, true
		}
	}
	if !found {
		t.Fatalf("no call of %s is recorded", tool)
	}
	return decision, rules, result
}

// sameAsRecord reports whether the page's cell says what the gate's record
// says: the reason the call stopped before the rules, or the effect, and
// the rules that decided.
func sameAsRecord(c shownCell, decision string, rules []string) bool {
	said := c.Effect
	if c.Stop != "" {
		said = c.Stop
	}
	if len(c.Rules) == 0 && len(rules) == 0 {
		return said == decision
	}
	// A list records its rules sorted; the order carries nothing.
	return said == decision && slices.Equal(slices.Sorted(slices.Values(c.Rules)), slices.Sorted(slices.Values(rules)))
}

// rule is one rule of the owner's set, as JSON.
func rule(id, clients, subject, class, effect string) string {
	return `{"id":"` + id + `","name":"` + id + `","enabled":true,"clients":` + clients + `,"subject":` + subject +
		`,"except":{},"classes":["` + class + `"],"effect":"` + effect + `"}`
}

// The page shows, for each entity, what the gate decides for a call that
// names it: on the server as main builds it, the cell the in-force view
// shows for an entity is, case by case, what the gate records for a real
// call of a tool on that entity, the stops before the rules included —
// for a client of the remote profile the floors of ADR 0023 among them:
// a rule for every client does not reach it (D1), a change of
// configuration is closed to it (D2), and so is the control of a garage
// (D8).
func TestServedInForceDecidesAsTheGateDoes(t *testing.T) {
	t.Parallel()
	entry := func(id, platform, device, class string) string {
		return `{"entity_id":"` + id + `","labels":["airlock"],"device_id":` + device + `,"area_id":null,"platform":"` + platform +
			`","name":null,"original_name":"X","device_class":null,"original_device_class":` + class + `,"entity_category":null}`
	}
	const (
		all      = `{}`
		local    = `{"profile":"local"}`
		remote   = `{"profile":"remote"}`
		switches = `{"domains":["switch"]}`
		labelled = `{"labels":["airlock"]}`
		appOwns  = `[{"id":"app","area_id":null,"labels":[],"parent_device_id":null,"identifiers":[["hassio","` +
			provisiontest.AppSlug + `"]]}]`
	)
	readAll := rule("read-all", all, everything, "read", "allow")
	readRemote := rule("read-remote", remote, everything, "read", "allow")
	turnOn := map[string]string{"entity_id": "switch.x"}
	read := map[string][]string{"entity_ids": {"switch.x"}}
	rename := map[string]string{"entity_id": "switch.x", "name": "Y"}
	for name, c := range map[string]struct {
		rules            []string
		entity           string // switch.x where empty
		platform, device string
		devices          string
		deviceClass      string // the original device class as JSON; null where empty
		profile          string // local where empty
		class, tool      string
		args             any // the tool's JSON arguments
		want             shownCell
	}{
		"control allowed": {
			rules: []string{readAll, rule("on", local, switches, "control", "allow")}, class: "control", tool: "switch_turn_on",
			args: turnOn, want: shownCell{Effect: "allow", Rules: []string{"on"}},
		},
		"control asked": {
			rules: []string{readAll, rule("ask", local, switches, "control", "ask")}, class: "control", tool: "switch_turn_on",
			args: turnOn, want: shownCell{Effect: "ask", Rules: []string{"ask"}},
		},
		"control denied": {
			rules: []string{
				readAll, rule("on", local, switches, "control", "allow"), rule("not-airlock", all, labelled, "control", "deny"),
			},
			class: "control", tool: "switch_turn_on", args: turnOn, want: shownCell{Effect: "deny", Rules: []string{"not-airlock"}},
		},
		"control no rule": {
			rules: []string{readAll}, class: "control", tool: "switch_turn_on", args: turnOn,
			want: shownCell{Effect: "deny", NoMatch: true},
		},
		"control of a group": {
			rules: []string{readAll, rule("on", local, switches, "control", "allow")}, platform: "group",
			class: "control", tool: "switch_turn_on", args: turnOn, want: shownCell{Effect: "deny", Stop: "forwards"},
		},
		"control of the App's own": {
			rules: []string{readAll, rule("on", local, switches, "control", "allow")}, device: `"app"`, devices: appOwns,
			class: "control", tool: "switch_turn_on", args: turnOn, want: shownCell{Effect: "deny", Stop: "own_app"},
		},
		"read allowed": {
			rules: []string{readAll}, class: "read", tool: "states_get", args: read,
			want: shownCell{Effect: "allow", Rules: []string{"read-everything", "read-all"}},
		},
		"read denied": {
			rules: []string{readAll, rule("hide", all, labelled, "read", "deny")}, class: "read", tool: "states_get", args: read,
			want: shownCell{Effect: "deny", Rules: []string{"hide"}},
		},
		"configuration asked": {
			rules: []string{readAll, opens("entity", switches)}, class: "configure:entity", tool: "entity_update", args: rename,
			want: shownCell{Effect: "ask", Rules: []string{"open-entity"}},
		},
		"helper configuration asked": {
			rules: []string{readAll, opens("helper", `{"domains":["input_boolean"]}`)}, entity: "input_boolean.x",
			class: "configure:helper", tool: "input_boolean_update", args: map[string]string{"entity_id": "input_boolean.x", "name": "Y"},
			want: shownCell{Effect: "ask", Rules: []string{"open-helper"}},
		},
		"remote control under a rule for every client": {
			rules: []string{readAll, readRemote, rule("on", all, switches, "control", "allow")}, profile: "remote",
			class: "control", tool: "switch_turn_on", args: turnOn, want: shownCell{Effect: "deny", NoMatch: true},
		},
		"remote control under a rule naming the profile": {
			rules: []string{readAll, readRemote, rule("on", remote, switches, "control", "allow")}, profile: "remote",
			class: "control", tool: "switch_turn_on", args: turnOn, want: shownCell{Effect: "allow", Rules: []string{"on"}},
		},
		"remote control of a garage": {
			rules:   []string{readAll, readRemote, rule("covers", remote, `{"domains":["cover"]}`, "control", "allow")},
			profile: "remote", entity: "cover.garage", deviceClass: `"garage"`,
			class: "control", tool: "cover_open_cover", args: map[string]string{"entity_id": "cover.garage"},
			want: shownCell{Effect: "deny", Stop: "remote_profile"},
		},
		"remote read under a denial for every client": {
			rules:   []string{readAll, readRemote, rule("hide", all, labelled, "read", "deny")},
			profile: "remote", class: "read", tool: "states_get", args: read,
			want: shownCell{Effect: "deny", Rules: []string{"hide"}},
		},
		"remote control of a garage no rule opens": {
			rules: []string{readAll, readRemote}, profile: "remote", entity: "cover.garage", deviceClass: `"garage"`,
			class: "control", tool: "cover_open_cover", args: map[string]string{"entity_id": "cover.garage"},
			want: shownCell{Effect: "deny", NoMatch: true},
		},
		"remote configuration under a rule naming the profile": {
			rules:   []string{readAll, readRemote, rule("open-entity", remote, switches, "configure:entity", "ask")},
			profile: "remote", class: "configure:entity", tool: "entity_update", args: rename,
			want: shownCell{Effect: "deny", Stop: "remote_profile"},
		},
		"configuration no rule": {
			rules: []string{readAll}, class: "configure:entity", tool: "entity_update", args: rename,
			want: shownCell{Effect: "deny", NoMatch: true},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			platform, device, devices := cmpOr(c.platform, "demo"), cmpOr(c.device, "null"), cmpOr(c.devices, "[]")
			id := cmpOr(c.entity, "switch.x")
			e := entry(id, platform, device, cmpOr(c.deviceClass, "null"))
			r := startRegistryServer(t, c.rules, map[string]string{
				"config/device_registry/list":        devices,
				"config/entity_registry/get":         e,
				"config/entity_registry/get_entries": `{"` + id + `":` + e + `}`,
				"config/entity_registry/list":        `[` + e + `]`,
				"get_states":                         `[{"entity_id":"` + id + `","state":"off","attributes":{}}]`,
			}, nil)
			profile := cmpOr(c.profile, "local")
			accessToken := r.authorize(t, profile)

			text, _ := r.callToolWith(t, accessToken, c.tool, c.args)
			decision, ruleIDs := r.lastCall(t, c.tool)
			// A list records "filtered" where it left the item out.
			if decision == "filtered" {
				decision = "deny"
			}

			status, shown, body := r.inForce(t, "")
			if status != http.StatusOK || len(shown.Rows) != 1 || shown.Rows[0].EntityID != id {
				t.Fatalf("in-force: status %d: %s", status, body)
			}
			cell := shown.Rows[0].Classes[c.class]
			if !sameAsRecord(cell, decision, ruleIDs) {
				t.Fatalf("the page shows %+v, the gate recorded %s by %v (%s)", cell, decision, ruleIDs, text)
			}
			if cell.Effect != c.want.Effect || cell.Stop != c.want.Stop || cell.NoMatch != c.want.NoMatch ||
				!slices.Equal(cell.Rules, append([]string{}, c.want.Rules...)) {
				t.Fatalf("the page shows %+v, want %+v", cell, c.want)
			}
			// Every set here allows reading, so lists run; the gate names no
			// rule for that, the filter names those that decided the items.
			if lr := shown.ListRuns; lr.Effect != "allow" || lr.NoMatch {
				t.Fatalf("list_runs is %+v", lr)
			}
			if _, ok := shown.Rows[0].Classes["configure:helper"]; ok != strings.HasPrefix(id, "input_boolean.") {
				t.Fatalf("configure:helper shown for %s: %t", id, ok)
			}
			if shown.Client.ID != testClientID || shown.Client.Profile != profile || shown.RulesHash == "" {
				t.Fatalf("the view is not the client's: %+v", shown.Client)
			}
		})
	}
}

func cmpOr(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// A lock is never controlled without an approval, whatever a rule says.
// No tool of the catalogue controls a lock, so no call of the gate can be
// compared; the page shows the engine's raise, through the same decision
// the gate takes for a tool that names an entity.
func TestServedInForceShowsALockRaisedToAsk(t *testing.T) {
	t.Parallel()
	lock := `{"entity_id":"lock.door","labels":[],"device_id":null,"area_id":null,"platform":"demo","name":null,` +
		`"original_name":"Door","device_class":null,"original_device_class":null,"entity_category":null}`
	r := startRegistryServer(t, []string{rule("locks", `{}`, `{"domains":["lock"]}`, "control", "allow")}, map[string]string{
		"config/entity_registry/get_entries": `{"lock.door":` + lock + `}`,
		"config/entity_registry/list":        `[` + lock + `]`,
	}, nil)
	r.authorize(t, "local")

	status, shown, body := r.inForce(t, "")
	if status != http.StatusOK || len(shown.Rows) != 1 {
		t.Fatalf("in-force: status %d: %s", status, body)
	}
	if c := shown.Rows[0].Classes["control"]; c.Effect != "ask" || !c.Raised || !slices.Equal(c.Rules, []string{"locks"}) {
		t.Fatalf("the lock's control cell is %+v", c)
	}
}

// The view decides an entity by the rules alone; for a scene, a script or
// an automation the gate also decides at the call every entity its
// content acts on or reads (ADR 0026), and the cell says so where the
// rules let the run through. The controls: a run the rules deny is not
// marked, nor is a light the rules allow.
func TestServedInForceSaysARunIsDecidedByItsContentToo(t *testing.T) {
	t.Parallel()
	entry := func(id, platform string) string {
		return `{"entity_id":"` + id + `","labels":[],"device_id":null,"area_id":null,"platform":"` + platform + `","name":null,` +
			`"original_name":"X","device_class":null,"original_device_class":null,"entity_category":null}`
	}
	ids := map[string]string{"script.evening": "script", "automation.evening": "automation", "scene.evening": "homeassistant", "light.desk": "demo"}
	keyed, listed := make([]string, 0, len(ids)), make([]string, 0, len(ids))
	for id, platform := range ids {
		keyed, listed = append(keyed, `"`+id+`":`+entry(id, platform)), append(listed, entry(id, platform))
	}
	r := startRegistryServer(t, []string{
		rule("runs", `{}`, `{"entities":["script.evening","scene.evening","light.desk"]}`, "control", "allow"),
		rule("no-automation", `{}`, `{"entities":["automation.evening"]}`, "control", "deny"),
	}, map[string]string{
		"config/entity_registry/get_entries": "{" + strings.Join(keyed, ",") + "}",
		"config/entity_registry/list":        "[" + strings.Join(listed, ",") + "]",
	}, nil)
	r.authorize(t, "local")

	status, shown, body := r.inForce(t, "")
	if status != http.StatusOK || len(shown.Rows) != len(ids) {
		t.Fatalf("in-force: status %d: %s", status, body)
	}
	for _, row := range shown.Rows {
		want := row.EntityID == "script.evening" || row.EntityID == "scene.evening"
		if c := row.Classes["control"]; c.ByContent != want {
			t.Errorf("%s: control cell %+v, by content want %t", row.EntityID, c, want)
		}
		if c := row.Classes["read"]; c.ByContent {
			t.Errorf("%s: a read is marked as decided by content: %+v", row.EntityID, c)
		}
	}
}

// The page names an area as the owner does, from the area registry the
// gate reads for its decisions, while every rule decides on the id: after
// the area is renamed in Home Assistant the row shows the new name and the
// cell decided by a rule over the area's id is unchanged.
func TestServedInForceNamesTheAreaAndDecidesByItsId(t *testing.T) {
	t.Parallel()
	light := `{"entity_id":"light.cellar","labels":[],"device_id":null,"area_id":"cellar","platform":"demo","name":null,` +
		`"original_name":"Cellar","device_class":null,"original_device_class":null,"entity_category":null}`
	areas := func(name string) string {
		return `[{"area_id":"cellar","name":"` + name + `","floor_id":null,"labels":[]},{"area_id":"attic","name":"Attic","floor_id":null,"labels":[]}]`
	}
	r := startRegistryServer(t, []string{rule("cellar", `{}`, `{"areas":["cellar"]}`, "control", "allow")}, map[string]string{
		"config/entity_registry/get_entries": `{"light.cellar":` + light + `}`,
		"config/entity_registry/list":        `[` + light + `]`,
		"config/area_registry/list":          areas("Keller"),
	}, nil)
	r.authorize(t, "local")

	type named struct {
		Rows []struct {
			Area     string `json:"area"`
			AreaName string `json:"area_name"`
		} `json:"items"`
		Areas []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"areas"`
	}
	for _, name := range []string{"Keller", "Basement"} {
		r.home.Mu.Lock()
		r.home.CoreResults["config/area_registry/list"] = areas(name)
		r.home.Mu.Unlock()
		status, shown, body := r.inForce(t, "&area=cellar")
		if status != http.StatusOK || len(shown.Rows) != 1 {
			t.Fatalf("%s: in-force: status %d: %s", name, status, body)
		}
		if c := shown.Rows[0].Classes["control"]; c.Effect != "allow" || !slices.Equal(c.Rules, []string{"cellar"}) {
			t.Errorf("%s: the control cell is %+v, want allowed by the rule over the area's id", name, c)
		}
		var got named
		if err := json.Unmarshal([]byte(body), &got); err != nil {
			t.Fatal(err)
		}
		if row := got.Rows[0]; row.Area != "cellar" || row.AreaName != name {
			t.Errorf("row area %q named %q, want cellar named %q", row.Area, row.AreaName, name)
		}
		if fmt.Sprint(got.Areas) != "[{attic Attic} {cellar "+name+"}]" {
			t.Errorf("areas %v, want every area by name", got.Areas)
		}
	}
}

// When Home Assistant cannot be read, the page shows no rows: it fails
// closed, with an error, rather than a view with less in it. The control
// is the same server with the entity registry answering.
func TestServedInForceFailsClosedWhenCoreDoesNotAnswer(t *testing.T) {
	t.Parallel()
	for name, answers := range map[string]bool{"registry answers": true, "registry does not answer": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			results := map[string]string{"config/entity_registry/get_entries": `{}`, "config/entity_registry/list": `[]`}
			if !answers {
				results["config/entity_registry/list"] = `"not a registry"`
			}
			r := startRegistryServer(t, nil, results, nil)
			r.authorize(t, "local")

			status, shown, body := r.inForce(t, "")
			switch {
			case answers && (status != http.StatusOK || shown.Rows == nil):
				t.Fatalf("status %d: %s", status, body)
			case !answers && (status != http.StatusBadGateway || strings.Contains(body, `"rows"`)):
				t.Fatalf("a failed read answered %d: %s", status, body)
			}
		})
	}
}

// The page decides for the client the browser names, with the profile of
// that client's grant: a client without a grant, or no client, is refused.
func TestServedInForceNeedsAnApprovedClient(t *testing.T) {
	t.Parallel()
	r := startRegistryServer(t, nil, map[string]string{"config/entity_registry/list": `[]`}, nil)
	for query, want := range map[string]int{
		"/api/v1/in-force":                        http.StatusBadRequest,
		"/api/v1/in-force?client=unknown":         http.StatusNotFound,
		"/api/v1/explain?entity=light.x":          http.StatusBadRequest,
		"/api/v1/explain?client=a&entity=Light.X": http.StatusBadRequest,
	} {
		if got := r.apiRequest(t, http.MethodGet, query, "admin-user-id", "system-admin", r.pageToken(t)); got.status != want {
			t.Errorf("%s: status %d, want %d: %s", query, got.status, want, got.body)
		}
	}
}

// A client that holds a local and a remote grant is decided for the
// profile the page names, one the client holds: the in-force list, the
// explain and the what-if each answer for that grant; naming none is
// refused, since the views could show only one; a profile the client does
// not hold is refused as an unknown client.
func TestServedViewsOfAClientOfTwoProfilesAreDecidedForTheNamedOne(t *testing.T) {
	t.Parallel()
	r := startRegistryServer(t, nil, map[string]string{"config/entity_registry/list": `[]`}, nil)
	r.authorize(t, "local")
	r.authorize(t, "remote")
	client := "client=" + url.QueryEscape(testClientID)
	for query, want := range map[string]int{
		"/api/v1/in-force?" + client:                                    http.StatusConflict,
		"/api/v1/in-force?" + client + "&profile=elsewhere":             http.StatusNotFound,
		"/api/v1/explain?" + client + "&entity=light.x":                 http.StatusConflict,
		"/api/v1/explain?" + client + "&entity=light.x&profile=nowhere": http.StatusNotFound,
	} {
		if got := r.apiRequest(t, http.MethodGet, query, "admin-user-id", "system-admin", r.pageToken(t)); got.status != want {
			t.Errorf("%s: status %d, want %d: %s", query, got.status, want, got.body)
		}
	}
	for _, profile := range []string{"local", "remote"} {
		status, shown, body := r.inForce(t, "&profile="+profile)
		if status != http.StatusOK || shown.Client.ID != testClientID || shown.Client.Profile != profile {
			t.Errorf("in-force for %s: status %d, client %+v: %s", profile, status, shown.Client, body)
		}
		asked := fmt.Sprintf(`{"client":%q,"profile":%q,"tool":"states_get","arguments":{"entity_ids":["light.x"]}}`, testClientID, profile)
		got := r.apiSend(t, http.MethodPost, "/api/v1/what-if", asked, "admin-user-id", "system-admin", r.pageToken(t))
		var answer shownWhatIf
		if got.status != http.StatusOK || json.Unmarshal([]byte(got.body), &answer) != nil || answer.Client.Profile != profile {
			t.Errorf("what-if for %s: status %d: %s", profile, got.status, got.body)
		}
	}
	unnamed := fmt.Sprintf(`{"client":%q,"tool":"states_get","arguments":{"entity_ids":["light.x"]}}`, testClientID)
	if got := r.apiSend(t, http.MethodPost, "/api/v1/what-if", unnamed, "admin-user-id", "system-admin", r.pageToken(t)); got.status != http.StatusConflict {
		t.Errorf("what-if naming no profile: status %d, want 409: %s", got.status, got.body)
	}
}

// ADR 0036 (ADR 0023, Open): the in-force view shows an item a floor no
// rule opens leaves out with its cause, as the audit record counts it,
// not as a bare deny. Under rules that read everything, a text in password
// mode is not read for any profile (secret_state), a device tracker is not
// read for the remote profile (presence); the controls, a text in text
// mode and the tracker for the local profile, are read.
func TestServedInForceShowsWhyAFloorLeavesAnItemOut(t *testing.T) {
	t.Parallel()
	for profile, want := range map[string]map[string]string{
		"local":  {"text.vault": "secret_state", "text.name": "", "device_tracker.phone": ""},
		"remote": {"text.vault": "secret_state", "text.name": "", "device_tracker.phone": "presence"},
	} {
		t.Run(profile, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			secretHome(t, r)
			tracker := `{"entity_id":"device_tracker.phone","labels":[],"device_id":null,"area_id":null,"platform":"demo",` +
				`"unique_id":"phone","name":null,"original_name":"Phone","icon":null,"device_class":null,` +
				`"original_device_class":null,"entity_category":null}`
			r.home.Mu.Lock()
			r.home.CoreResults["config/entity_registry/list"] = strings.TrimSuffix(r.home.CoreResults["config/entity_registry/list"], "]") + "," + tracker + "]"
			r.home.CoreResults["config/entity_registry/get_entries"] = strings.TrimSuffix(r.home.CoreResults["config/entity_registry/get_entries"], "}") +
				`,"device_tracker.phone":` + tracker + "}"
			r.home.CoreResults["get_states"] = strings.TrimSuffix(r.home.CoreResults["get_states"], "]") +
				`,{"entity_id":"device_tracker.phone","state":"home","attributes":{}}]`
			r.home.Mu.Unlock()
			r.setRules(t, readEverything, readEverythingRemote)
			r.authorize(t, profile)

			status, shown, body := r.inForce(t, "&class=read")
			if status != http.StatusOK {
				t.Fatalf("in-force: status %d: %s", status, body)
			}
			seen := map[string]bool{}
			for _, row := range shown.Rows {
				stop, ok := want[row.EntityID]
				if !ok {
					continue
				}
				seen[row.EntityID] = true
				cell := row.Classes["read"]
				if cell.Stop != stop || (stop == "") != (cell.Effect == "allow") {
					t.Errorf("%s: %+v, want stop %q", row.EntityID, cell, stop)
				}
			}
			if len(seen) != len(want) {
				t.Errorf("the view lists %v of %v: %s", seen, want, body)
			}
		})
	}
}
