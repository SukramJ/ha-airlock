// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// denyLights refuses every client the control of every light.
const denyLights = `{"id":"deny-lights","name":"No lights","enabled":true,"clients":{},"subject":{"domains":["light"]},` +
	`"except":{},"classes":["control"],"effect":"deny"}`

// ruleText is a rule set in the file's shape.
func ruleText(set ...string) string {
	return `{"version":1,"rules":[` + strings.Join(set, ",") + `]}`
}

// jsonString is s as a JSON string.
func jsonString(t *testing.T, s string) string {
	t.Helper()
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

type shownRuleSet struct {
	Text       string `json:"text"`
	Hash       string `json:"hash"`
	Count      int    `json:"count"`
	Broken     string `json:"broken"`
	Acceptable bool   `json:"acceptable"`
}

type shownRuleRef struct {
	Rule struct {
		ID string `json:"id"`
	} `json:"rule"`
	Loosens bool `json:"loosens"`
}

type shownCheck struct {
	Valid   bool   `json:"valid"`
	Error   string `json:"error"`
	Hash    string `json:"hash"`
	Shown   string `json:"shown"`
	InForce string `json:"in_force"`
	Stale   bool   `json:"stale"`
	Count   int    `json:"count"`
	Rules   struct {
		Added   []shownRuleRef `json:"added"`
		Removed []shownRuleRef `json:"removed"`
		Changed []struct {
			After struct {
				ID string `json:"id"`
			} `json:"after"`
			Loosens bool `json:"loosens"`
		} `json:"changed"`
	} `json:"rules"`
	Loosens bool `json:"loosens"`
	Effects []struct {
		Client struct {
			ID string `json:"id"`
		} `json:"client"`
		Class    string   `json:"class"`
		From     string   `json:"from"`
		To       string   `json:"to"`
		Count    int      `json:"count"`
		Examples []string `json:"examples"`
		Loosens  bool     `json:"loosens"`
	} `json:"effects"`
	Unread        string       `json:"unread"`
	Written       []shownWould `json:"written"`
	WrittenUnread string       `json:"written_unread"`
}

// shownWould is an item of what was written that the draft decides
// otherwise, as the check shows it.
type shownWould struct {
	Object   string   `json:"object"`
	From     string   `json:"from"`
	State    string   `json:"state"`
	Decision string   `json:"decision"`
	Place    string   `json:"place"`
	Rules    []string `json:"rules"`
}

// ruleSet reads the rule set as the page does.
func (r *running) ruleSet(t *testing.T) shownRuleSet {
	t.Helper()
	var out shownRuleSet
	r.listed(t, "/api/v1/rules", &out)
	return out
}

// rulesPost sends a request to one of the rules routes as the page does.
func (r *running) rulesPost(t *testing.T, path, body string) page {
	t.Helper()
	return r.apiSend(t, http.MethodPost, path, body, "admin-user-id", "system-admin", r.pageToken(t))
}

// checkRules checks a draft against base as the page does.
func (r *running) checkRules(t *testing.T, base, text string) shownCheck {
	t.Helper()
	got := r.rulesPost(t, "/api/v1/rules/check", `{"base":"`+base+`","rules":`+jsonString(t, text)+`}`)
	if got.status != http.StatusOK {
		t.Fatalf("check: status %d, %s", got.status, got.body)
	}
	var out shownCheck
	if err := json.Unmarshal([]byte(got.body), &out); err != nil {
		t.Fatalf("check: %v: %s", err, got.body)
	}
	return out
}

// applyRules applies a draft as the page does.
func (r *running) applyRules(t *testing.T, base, text, shown string) page {
	t.Helper()
	return r.rulesPost(t, "/api/v1/rules", `{"base":"`+base+`","rules":`+jsonString(t, text)+`,"shown":"`+shown+`"}`)
}

// setRules puts the rules in force as an administrator does on the page:
// read the set in force, check the draft, apply it with the hash the
// check answered.
func (r *running) setRules(t *testing.T, set ...string) {
	t.Helper()
	base, text := r.ruleSet(t).Hash, ruleText(set...)
	checked := r.checkRules(t, base, text)
	if !checked.Valid {
		t.Fatalf("the draft is not valid: %s", checked.Error)
	}
	if got := r.applyRules(t, base, text, checked.Shown); got.status != http.StatusOK {
		t.Fatalf("the rules were not applied: status %d, %s", got.status, got.body)
	}
}

// storedRules reads the rule file of the running server.
func (r *running) storedRules(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(r.dataDir, "rules.json")) //nolint:gosec // test file below t.TempDir
	if err != nil {
		t.Fatalf("rules file: %v", err)
	}
	return string(data)
}

// The first start of the server as main builds it creates "read
// everything" and records it. A draft applied on the page by JSON is the
// set the next real call is decided by, and its record names the hash the
// check answered; a draft that takes a rule away needs no shown hash, one
// that brings a grant back does.
func TestRulesAppliedOnThePageDecideTheNextCall(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	if !strings.Contains(r.storedRules(t), `"read-everything"`) || !strings.Contains(r.auditText(t), `"event":"rules","decision":"created"`) {
		t.Fatalf("first start: file\n%s\naudit\n%s", r.storedRules(t), r.auditText(t))
	}
	accessToken := r.authorize(t, "local")
	if text, isError := r.callTool(t, accessToken, "system_log_list"); isError {
		t.Fatalf("the preset does not let the client diagnose: %s", text)
	}

	base, empty := r.ruleSet(t).Hash, ruleText()
	checked := r.checkRules(t, base, empty)
	if checked.Loosens || len(checked.Rules.Removed) != 1 || checked.Rules.Removed[0].Rule.ID != "read-everything" {
		t.Fatalf("check of the empty set: %+v", checked)
	}
	if got := r.applyRules(t, base, empty, ""); got.status != http.StatusOK || !strings.Contains(got.body, `"hash":"`+checked.Hash+`"`) {
		t.Fatalf("apply: status %d, %s", got.status, got.body)
	}
	if text, isError := r.callTool(t, accessToken, "system_log_list"); !isError {
		t.Fatalf("a call ran with no rule in force: %s", text)
	}
	if audited := r.auditText(t); !strings.Contains(audited, `"event":"rules","decision":"applied","approver":"admin-user-id","rules_hash":"`+checked.Hash+`"`) {
		t.Fatalf("the apply is not recorded with the hash the check answered:\n%s", audited)
	}
	if r.ruleSet(t).Hash != checked.Hash {
		t.Fatal("the set in force does not hash to the value the check answered")
	}

	r.setRules(t, readEverything)
	if text, isError := r.callTool(t, accessToken, "system_log_list"); isError {
		t.Fatalf("the rule applied again is not in force: %s", text)
	}
}

// An apply made from a set that is no longer in force changes nothing:
// not the hash, not the file, not the audit log.
func TestRulesAppliedFromAStaleSetChangeNothing(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	before, file, audited := r.ruleSet(t).Hash, r.storedRules(t), r.auditText(t)
	empty := ruleText()

	got := r.applyRules(t, strings.Repeat("0", 64), empty, "")

	if got.status != http.StatusConflict {
		t.Fatalf("stale apply: status %d, want 409: %s", got.status, got.body)
	}
	if r.ruleSet(t).Hash != before || r.storedRules(t) != file || r.auditText(t) != audited {
		t.Fatal("a stale apply changed the rules or the audit log")
	}
	// The control: the same draft from the set in force is applied.
	if got := r.applyRules(t, before, empty, ""); got.status != http.StatusOK {
		t.Fatalf("apply from the set in force: status %d, %s", got.status, got.body)
	}
}

// A check writes nothing, whether the draft is valid or not.
func TestRulesCheckWritesNothing(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	base, file, audited := r.ruleSet(t).Hash, r.storedRules(t), r.auditText(t)
	for name, c := range map[string]struct {
		text  string
		valid bool
	}{
		"valid":            {ruleText(), true},
		"unknown field":    {`{"version":1,"rules":[],"extra":1}`, false},
		"used twice":       {ruleText(readEverything, readEverything), false},
		"not a rule set":   {`[]`, false},
		"another version":  {`{"version":2,"rules":[]}`, false},
		"effect not taken": {ruleText(strings.Replace(readEverything, `"allow"`, `"ask"`, 1)), false},
	} {
		checked := r.checkRules(t, base, c.text)
		if checked.Valid != c.valid || (!c.valid && checked.Error == "") {
			t.Errorf("%s: valid = %t, error %q", name, checked.Valid, checked.Error)
		}
	}
	if r.ruleSet(t).Hash != base || r.storedRules(t) != file || r.auditText(t) != audited {
		t.Fatal("a check changed the rules or the audit log")
	}
}

// The difference names a deny taken away, switched off or narrowed by an
// exception as a loosening; a deny added is none.
func TestRulesCheckNamesWhatLoosens(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.setRules(t, readEverything, denyLights)
	base := r.ruleSet(t).Hash
	denySwitches := strings.NewReplacer("deny-lights", "deny-switches", `"light"`, `"switch"`).Replace(denyLights)
	for name, c := range map[string]struct {
		draft   string
		loosens bool
		where   func(c shownCheck) bool
	}{
		"deny removed": {ruleText(readEverything), true, func(c shownCheck) bool {
			return len(c.Rules.Removed) == 1 && c.Rules.Removed[0].Rule.ID == "deny-lights" && c.Rules.Removed[0].Loosens
		}},
		"deny disabled": {ruleText(readEverything, strings.Replace(denyLights, `"enabled":true`, `"enabled":false`, 1)), true, func(c shownCheck) bool {
			return len(c.Rules.Changed) == 1 && c.Rules.Changed[0].Loosens
		}},
		"deny excepted": {ruleText(readEverything, strings.Replace(denyLights, `"except":{}`, `"except":{"entities":["light.desk"]}`, 1)), true, func(c shownCheck) bool {
			return len(c.Rules.Changed) == 1 && c.Rules.Changed[0].Loosens
		}},
		"deny to ask": {ruleText(readEverything, strings.Replace(denyLights, `"deny"`, `"ask"`, 1)), true, func(c shownCheck) bool {
			return len(c.Rules.Changed) == 1 && c.Rules.Changed[0].Loosens
		}},
		"renamed": {ruleText(readEverything, strings.Replace(denyLights, `"No lights"`, `"Lights off limits"`, 1)), false, func(c shownCheck) bool {
			return len(c.Rules.Changed) == 1 && !c.Rules.Changed[0].Loosens
		}},
		"deny added": {ruleText(readEverything, denyLights, denySwitches), false, func(c shownCheck) bool {
			return len(c.Rules.Added) == 1 && !c.Rules.Added[0].Loosens
		}},
	} {
		checked := r.checkRules(t, base, c.draft)
		if !checked.Valid || checked.Loosens != c.loosens || !c.where(checked) {
			t.Errorf("%s: loosens = %t, want %t: %+v", name, checked.Loosens, c.loosens, checked)
		}
	}
}

// A draft that loosens the rules is applied only with the hash of exactly
// the draft the check showed.
func TestRulesThatLoosenAreAppliedOnlyAsChecked(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.setRules(t, readEverything, denyLights)
	base, audited := r.ruleSet(t).Hash, r.auditText(t)
	loosened := ruleText(readEverything)
	checked := r.checkRules(t, base, loosened)
	if !checked.Loosens {
		t.Fatalf("taking the deny away is no loosening: %+v", checked)
	}
	other := r.checkRules(t, base, ruleText()).Shown

	for name, shown := range map[string]string{"nothing": "", "another draft's": other, "the draft's hash alone": checked.Hash} {
		if got := r.applyRules(t, base, loosened, shown); got.status != http.StatusConflict {
			t.Errorf("%s: status %d, want 409: %s", name, got.status, got.body)
		}
	}
	if r.ruleSet(t).Hash != base || r.auditText(t) != audited {
		t.Fatal("a loosening apply without its check changed the rules")
	}
	if got := r.applyRules(t, base, loosened, checked.Shown); got.status != http.StatusOK {
		t.Fatalf("apply as checked: status %d, %s", got.status, got.body)
	}
}

// A loosening draft checked against one set is not applied over another:
// the difference the administrator saw was taken against the first. The
// page that reads the new set and sends the old check is refused.
func TestRulesCheckedAgainstAnotherSetAreNotApplied(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	first := r.ruleSet(t).Hash
	draft := ruleText(readEverything)
	checked := r.checkRules(t, first, draft)
	if checked.Loosens {
		t.Fatalf("an unchanged set loosens: %+v", checked)
	}
	r.setRules(t, readEverything, denyLights)
	second, audited := r.ruleSet(t).Hash, r.auditText(t)

	if got := r.applyRules(t, second, draft, checked.Shown); got.status != http.StatusConflict {
		t.Fatalf("apply over another set: status %d, want 409: %s", got.status, got.body)
	}
	if r.ruleSet(t).Hash != second || r.auditText(t) != audited {
		t.Fatal("a check against another set applied")
	}
	// The control: checked again against the set in force, it applies.
	if got := r.applyRules(t, second, draft, r.checkRules(t, second, draft).Shown); got.status != http.StatusOK {
		t.Fatalf("apply as checked: status %d, %s", got.status, got.body)
	}
}

// A rule file that no change on the page wrote, found at start: the server
// as main builds it refuses every call, reaches nothing in Home Assistant,
// records the refusal, and runs again once an administrator accepts the
// file on the page, by the hash the page showed.
func TestRulesChangedOutsideThePageRefuseEveryCallUntilAnAdministratorAccepts(t *testing.T) {
	t.Parallel()
	r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, func(env *environment) {
		text := `{"version":1,"rules":[{"id":"all","name":"All","enabled":true,"clients":{},"subject":{"all":true},"except":{},"classes":["read","diagnose"],"effect":"allow"}]}`
		if err := os.WriteFile(filepath.Join(env.dataDir, "rules.json"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	})
	accessToken := r.authorize(t, "local")

	text, isError := r.callTool(t, accessToken, "system_log_list")

	if !isError || !strings.Contains(text, "rules") {
		t.Fatalf("tool result with rules not recorded: isError = %t, %s", isError, text)
	}
	r.home.Mu.Lock()
	reached := len(r.home.CoreCommands)
	r.home.Mu.Unlock()
	if reached != 0 {
		t.Fatal("Home Assistant was reached with rules that are not the ones recorded")
	}
	if audited := r.auditText(t); !strings.Contains(audited, `"decision":"rules_broken"`) {
		t.Fatalf("the refusal is not recorded:\n%s", audited)
	}
	shown := r.ruleSet(t)
	if shown.Broken == "" || !shown.Acceptable {
		t.Fatalf("the page does not offer the stored rules for a decision: %+v", shown)
	}
	if got := r.rulesPost(t, "/api/v1/rules/check", `{"base":"`+shown.Hash+`","rules":`+jsonString(t, ruleText())+`}`); got.status != http.StatusServiceUnavailable {
		t.Fatalf("check while broken: status %d, want 503: %s", got.status, got.body)
	}
	if got := r.rulesPost(t, "/api/v1/rules/accept", `{"shown":"`+strings.Repeat("0", 64)+`"}`); got.status != http.StatusConflict {
		t.Fatalf("accept of rules not shown: status %d, want 409: %s", got.status, got.body)
	}
	if _, isError := r.callTool(t, accessToken, "system_log_list"); !isError {
		t.Fatal("an accept of rules not shown let calls run")
	}

	if got := r.rulesPost(t, "/api/v1/rules/accept", `{"shown":"`+shown.Hash+`"}`); got.status != http.StatusOK {
		t.Fatalf("accept: status %d, %s", got.status, got.body)
	}
	if text, isError := r.callTool(t, accessToken, "system_log_list"); isError {
		t.Fatalf("tool result after the accept: %s", text)
	}
	if audited := r.auditText(t); !strings.Contains(audited, `"event":"rules","decision":"accepted","approver":"admin-user-id","rules_hash":"`+shown.Hash+`"`) {
		t.Fatalf("the accept is not recorded with the hash shown:\n%s", audited)
	}
	for _, path := range []string{"/api/v1/rules/accept", "/api/v1/rules/reset"} {
		body := map[string]string{"/api/v1/rules/accept": `{"shown":"` + shown.Hash + `"}`, "/api/v1/rules/reset": `{}`}[path]
		if got := r.rulesPost(t, path, body); got.status != http.StatusConflict {
			t.Errorf("%s of rules in order: status %d, want 409: %s", path, got.status, got.body)
		}
	}
}

// A broken store reset on the page holds the preset again, recorded.
func TestBrokenRulesResetOnThePageHoldThePreset(t *testing.T) {
	t.Parallel()
	r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, func(env *environment) {
		if err := os.WriteFile(filepath.Join(env.dataDir, "rules.json"), []byte("not json"), 0o600); err != nil {
			t.Fatal(err)
		}
	})
	if shown := r.ruleSet(t); shown.Broken == "" || shown.Acceptable {
		t.Fatalf("an unusable file is offered for an accept: %+v", shown)
	}

	if got := r.rulesPost(t, "/api/v1/rules/reset", `{}`); got.status != http.StatusOK {
		t.Fatalf("reset: status %d, %s", got.status, got.body)
	}
	if shown := r.ruleSet(t); shown.Broken != "" || shown.Count != 1 || !strings.Contains(r.storedRules(t), `"read-everything"`) {
		t.Fatalf("after the reset: %+v", shown)
	}
	if audited := r.auditText(t); !strings.Contains(audited, `"event":"rules","decision":"reset","approver":"admin-user-id"`) {
		t.Fatalf("the reset is not recorded:\n%s", audited)
	}
}

// The form routes that changed the rules are gone.
func TestRulesFormsAreRetired(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	file := r.storedRules(t)
	for _, path := range []string{"/rules", "/rules/accept", "/rules/reset"} {
		if got := r.asAdmin(t, http.MethodPost, path, url.Values{"csrf": {r.pageToken(t)}, "base": {r.ruleSet(t).Hash}, "rules": {ruleText()}}); got.status != http.StatusNotFound {
			t.Errorf("POST %s: status %d, want 404", path, got.status)
		}
	}
	if r.storedRules(t) != file {
		t.Fatal("a retired form changed the rules")
	}
}

// A rule set is carried in a body larger than the page's other requests
// may be; the store's own bound still holds, and the other routes keep
// theirs.
func TestRulesBodyLimitIsTheRoutes(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	// A deny on 6000 entities: over 64 KiB as sent, under the store's
	// bound as stored. A deny added loosens nothing.
	ids := make([]string, 6000)
	for i := range ids {
		ids[i] = `"light.x` + strconv.Itoa(i) + `"`
	}
	large := strings.NewReplacer(`"deny-lights"`, `"deny-many"`, `{"domains":["light"]}`, `{"entities":[`+strings.Join(ids, ",")+`]}`).Replace(denyLights)
	text := ruleText(readEverything, large)
	if len(text) <= 64<<10 {
		t.Fatalf("the draft is only %d bytes", len(text))
	}
	if got := r.applyRules(t, r.ruleSet(t).Hash, text, ""); got.status != http.StatusOK {
		t.Fatalf("a rule set over 64 KiB: status %d, %.200s", got.status, got.body)
	}
	for name, size := range map[string]int{"over the store's bound": 300 << 10, "over the route's bound": 1 << 20} {
		padded := `{"version":1,"rules":[],"pad":"` + strings.Repeat("a", size) + `"}`
		if got := r.applyRules(t, r.ruleSet(t).Hash, padded, ""); got.status != http.StatusRequestEntityTooLarge {
			t.Errorf("%s: status %d, want 413: %.200s", name, got.status, got.body)
		}
	}
	halt := `{"engage":false,"pad":"` + strings.Repeat("a", 70<<10) + `"}`
	if got := r.apiSend(t, http.MethodPost, "/api/v1/halt", halt, "admin-user-id", "system-admin", r.pageToken(t)); got.status != http.StatusRequestEntityTooLarge {
		t.Fatalf("the kill switch took a body over 64 KiB: status %d", got.status)
	}
}

// The difference in effect is what the gate decides once the draft is in
// force: the in-force view after the apply holds the cell the check
// foretold.
func TestRulesCheckForetellsTheCellInForce(t *testing.T) {
	t.Parallel()
	desk := `{"entity_id":"light.desk","labels":[],"device_id":null,"area_id":null,"platform":"demo",` +
		`"name":null,"original_name":"Desk","device_class":null,"original_device_class":null,"entity_category":null}`
	r := startRegistryServer(t, nil, map[string]string{
		"config/entity_registry/list":        `[` + desk + `]`,
		"get_states":                         `[{"entity_id":"light.desk","attributes":{}}]`,
		"config/entity_registry/get_entries": `{"light.desk":` + desk + `}`,
	}, nil)
	r.authorize(t, "local")
	controlLights := `{"id":"control-lights","name":"Control lights","enabled":true,"clients":{},"subject":{"domains":["light"]},` +
		`"except":{},"classes":["control"],"effect":"allow"}`
	base, draft := r.ruleSet(t).Hash, ruleText(readEverything, controlLights)

	checked := r.checkRules(t, base, draft)

	if checked.Unread != "" || len(checked.Effects) != 1 {
		t.Fatalf("effects: %+v", checked)
	}
	e := checked.Effects[0]
	if e.Client.ID != testClientID || e.Class != "control" || e.From != "deny" || e.To != "allow" || e.Count != 1 ||
		len(e.Examples) != 1 || e.Examples[0] != "light.desk" || !e.Loosens || !checked.Loosens {
		t.Fatalf("effect: %+v", e)
	}
	if got := r.applyRules(t, base, draft, checked.Shown); got.status != http.StatusOK {
		t.Fatalf("apply: status %d, %s", got.status, got.body)
	}
	_, shown, body := r.inForce(t, "")
	if len(shown.Rows) != 1 || shown.Rows[0].Classes["control"].Effect != e.To {
		t.Fatalf("in force after the apply: %s", body)
	}
}

// The presets of ADR 0007 are offered, each a valid draft of its own.
func TestServedPresetsAreValidDrafts(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	var out struct {
		Presets []struct {
			ID    string            `json:"id"`
			Rules []json.RawMessage `json:"rules"`
		} `json:"presets"`
	}
	r.listed(t, "/api/v1/presets", &out)
	ids := make([]string, 0, len(out.Presets))
	base := r.ruleSet(t).Hash
	for _, p := range out.Presets {
		ids = append(ids, p.ID)
		set := make([]string, len(p.Rules))
		for i, rule := range p.Rules {
			set[i] = string(rule)
		}
		if checked := r.checkRules(t, base, ruleText(set...)); !checked.Valid {
			t.Errorf("preset %s: %s", p.ID, checked.Error)
		}
	}
	if strings.Join(ids, ",") != "read-everything,control-lights-and-switches,configure-helpers" {
		t.Fatalf("presets: %v", ids)
	}
}
