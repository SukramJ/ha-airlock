// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/content"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

const (
	// energyDashboard is a dashboard in storage mode as Core lists it: its
	// id is its url_path slugified, not the url_path.
	energyDashboard = `{"id":"airlock_energy","url_path":"airlock-energy","mode":"storage","title":"Energy",` +
		`"show_in_sidebar":true,"require_admin":false}`
	// yamlDashboard is one defined in Home Assistant's files, listed with
	// an id, so that only its mode keeps it closed.
	yamlDashboard = `{"id":"yaml_dash","url_path":"yaml-dash","mode":"yaml","title":"YAML","show_in_sidebar":true,"require_admin":false}`
	// yamlConfig is what Core would answer for it: its file read with
	// !secret resolved.
	yamlConfig = `{"views":[{"title":"canary-yaml-5c1e"}]}`
	// customCanary is a stored configuration ha-airlock cannot read: a
	// custom card holding a value no redaction knows.
	customCanary = `{"views":[{"type":"masonry","cards":[{"type":"custom:x","secret":"canary-7f3a9"}]}]}`
	// dashboardDenyRead denies reading light.denied to everyone.
	dashboardDenyRead = `{"id":"deny-read-denied","name":"Deny read denied","enabled":true,"clients":{},` +
		`"subject":{"entities":["light.denied"]},"except":{},"classes":["read"],"effect":"deny"}`
)

// dashboardHeading is a configuration as a client writes it that names no
// entity.
var dashboardHeading = map[string]any{"views": []any{map[string]any{
	"type": "masonry", "cards": []any{map[string]any{"type": "heading", "heading": "Home"}},
}}}

// tileConfig is a configuration as a client writes it: one tile of the
// entity, toggling it where control is set.
func tileConfig(entity string, control bool) map[string]any {
	tile := map[string]any{"type": "tile", "entity": entity}
	if control {
		tile["control"] = "toggle"
	}
	return map[string]any{"views": []any{map[string]any{"type": "masonry", "cards": []any{tile}}}}
}

// storedTile is tileConfig as ha-airlock stores it.
func storedTile(t *testing.T, entity string, control bool) string {
	t.Helper()
	client, err := json.Marshal(tileConfig(entity, control))
	if err != nil {
		t.Fatal(err)
	}
	stored, _, refusal := content.DashboardConfig(client)
	if refusal != nil {
		t.Fatalf("compose %s: %v", client, refusal)
	}
	return string(stored)
}

// storedDeskTile is the stored configuration of unknownWorld's dashboard.
func storedDeskTile(t *testing.T) string {
	t.Helper()
	return storedTile(t, "light.desk", false)
}

// dashboardRules are the scene tests' rules with every dashboard opened
// with approval.
var dashboardRules = append(slices.Clone(sceneRules), opens("dashboard", everything))

// startDashboardServer starts the server with the scene tests' registries
// and rules, the dashboard airlock-energy holding stored, and the YAML
// dashboard yaml-dash.
func startDashboardServer(t *testing.T, stored string) (r *running, accessToken string) {
	t.Helper()
	r, accessToken = startSceneServer(t, nil, nil)
	entities := sceneEntities("null")
	entities["light.nowhere"] = "null"
	listed := make([]string, 0, len(entities))
	for id, e := range entities {
		listed = append(listed, `"`+id+`":`+e)
	}
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/get_entries"] = "{" + strings.Join(listed, ",") + "}"
	r.home.Dashboards = map[string]string{"airlock-energy": energyDashboard, "yaml-dash": yamlDashboard}
	r.home.DashboardConfigs = map[string]string{"yaml-dash": yamlConfig}
	if stored != "" {
		r.home.DashboardConfigs["airlock-energy"] = stored
	}
	r.home.Mu.Unlock()
	r.setRules(t, dashboardRules...)
	return r, accessToken
}

// lovelaceSent returns the messages of the command type Core received.
func (r *running) lovelaceSent(command string) []string {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	var out []string
	for _, m := range r.home.CoreMessages {
		if c, msg, _ := strings.Cut(m, " "); c == command {
			out = append(out, msg)
		}
	}
	return out
}

// lovelaceWrites returns every lovelace command that writes Core received.
func (r *running) lovelaceWrites() []string {
	var out []string
	for _, c := range []string{
		"lovelace/config/save", "lovelace/config/delete", "lovelace/dashboards/create",
		"lovelace/dashboards/update", "lovelace/dashboards/delete",
	} {
		for _, m := range r.lovelaceSent(c) {
			out = append(out, c+" "+m)
		}
	}
	return out
}

// storedConfig is the configuration the stand-in holds for the url_path.
func (r *running) storedConfig(path string) (string, bool) {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	config, ok := r.home.DashboardConfigs[path]
	return config, ok
}

func (r *running) putConfig(path, config string) {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	r.home.DashboardConfigs[path] = config
}

// Every entity a dashboard names is decided by the owner's rules before
// the owner is asked: shown for read, toggled for control. One the rules
// or a stop refuses refuses the whole write, whether the client names it
// or the stored configuration already holds it. Nothing waits for the
// owner, Home Assistant is sent no write, and the audit record names the
// place and the reason. The control: an entity the rules allow parks.
func TestServedDashboardWriteDecidesEveryEntityItNames(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		entity   string
		control  bool
		decision string
	}{
		{"light.denied", true, "deny"},
		{"light.unmatched", true, "deny"},
		{"lock.x", false, "lock_minimum"},
		{"cover.garage", false, "lock_minimum"},
		{"light.nowhere", false, "unknown_entity"},
		{"light.g", true, "forwards"},
		{"light.yaml", true, "unregistered"},
		{"switch.ha_airlock_running", true, "own_app"},
	} {
		t.Run(c.entity, func(t *testing.T) {
			t.Parallel()
			plain := storedTile(t, "light.allowed", false)
			r, accessToken := startDashboardServer(t, plain)
			place := "config.views[0].cards[0].entity"
			if c.control {
				place = "config.views[0].cards[0].control"
			}
			for _, way := range []struct {
				name, tool, stored string
				args               map[string]any
			}{
				{"create", "dashboard_create", plain, map[string]any{
					"url_path": "airlock-new", "title": "New", "config": tileConfig(c.entity, c.control),
				}},
				{"save naming it", "dashboard_save", plain, map[string]any{
					"url_path": "airlock-energy", "config": tileConfig(c.entity, c.control),
				}},
				{"update of the title", "dashboard_update", storedTile(t, c.entity, c.control), map[string]any{
					"url_path": "airlock-energy", "title": "Late",
				}},
			} {
				r.putConfig("airlock-energy", way.stored)
				text, isError := r.callToolWith(t, accessToken, way.tool, way.args)
				got, _, result := r.lastRecord(t, way.tool)
				if !isError || strings.HasPrefix(text, "NOT RUN YET") {
					t.Errorf("%s: the call was not refused: isError = %t, %s", way.name, isError, text)
				}
				// The client learns the place of an entity it named itself,
				// never one only the stored configuration holds.
				if named := way.name != "update of the title"; named != strings.Contains(text, "config.views") {
					t.Errorf("%s: the client is told %q; naming the place: %t", way.name, text, named)
				}
				if got != c.decision || !strings.Contains(result, place+": ") {
					t.Errorf("%s: the record says %q, %q; want %q naming %s", way.name, got, result, c.decision, place)
				}
				if waiting := r.approvals(t); len(waiting) != 0 {
					t.Errorf("%s: a refused dashboard waits for the owner: %+v", way.name, waiting)
				}
				if writes := r.lovelaceWrites(); len(writes) != 0 {
					t.Errorf("%s: Home Assistant was sent %v", way.name, writes)
				}
			}
		})
	}
	t.Run("allowed", func(t *testing.T) {
		t.Parallel()
		r, accessToken := startDashboardServer(t, storedTile(t, "light.allowed", false))
		text, _ := r.callToolWith(t, accessToken, "dashboard_save", map[string]any{
			"url_path": "airlock-energy", "config": tileConfig("light.allowed", true),
		})
		waiting := r.approvals(t)
		if !strings.HasPrefix(text, "NOT RUN YET") || len(waiting) != 1 {
			t.Fatalf("an allowed dashboard: %s; %d waiting", text, len(waiting))
		}
		if !strings.Contains(string(waiting[0].Entities), `"light.allowed"`) {
			t.Errorf("the approval lists %s", waiting[0].Entities)
		}
	})
}

// A dashboard that waited for the owner is decided again, entity by
// entity, when the call is repeated after the approval: a rule tightened
// while it waited stops it.
func TestServedDashboardApprovedIsDecidedAgainWhenRepeated(t *testing.T) {
	t.Parallel()
	r, accessToken := startDashboardServer(t, storedTile(t, "light.allowed", false))
	args := map[string]any{"url_path": "airlock-energy", "config": tileConfig("light.allowed", true)}
	if text, _ := r.callToolWith(t, accessToken, "dashboard_save", args); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("before the approval: %s", text)
	}
	waiting := r.approvals(t)
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: %d %s", got.status, got.body)
	}
	r.setRules(t, append(slices.Clone(dashboardRules), strings.ReplaceAll(sceneDenied, "denied", "allowed"))...)
	text, isError := r.callToolWith(t, accessToken, "dashboard_save", args)
	decision, _, result := r.lastRecord(t, "dashboard_save")
	if !isError || decision != "deny" || !strings.Contains(result, "config.views[0].cards[0].control") {
		t.Fatalf("repeated under a tightened rule: isError = %t, %q, %q: %s", isError, decision, result, text)
	}
	if writes := r.lovelaceWrites(); len(writes) != 0 {
		t.Errorf("Home Assistant was sent %v", writes)
	}
}

// A dashboard defined in Home Assistant's files is listed and never read:
// Core reads its file with !secret resolved. Every tool that names one is
// refused after the list and before any lovelace/config. The control: the
// same calls on a dashboard in storage mode read its configuration.
func TestServedDashboardToolsNeverReadAYAMLDashboard(t *testing.T) {
	t.Parallel()
	r, accessToken := startDashboardServer(t, storedTile(t, "light.allowed", false))
	calls := map[string]map[string]any{
		"dashboard_get":    {},
		"dashboard_update": {"title": "X"},
		"dashboard_save":   {"config": dashboardHeading},
		"dashboard_delete": {},
	}
	for tool, extra := range calls {
		args := map[string]any{"url_path": "yaml-dash"}
		for k, v := range extra {
			args[k] = v
		}
		text, isError := r.callToolWith(t, accessToken, tool, args)
		if !isError || strings.Contains(text, "canary-yaml") {
			t.Errorf("%s on a YAML dashboard: isError = %t, %s", tool, isError, text)
		}
	}
	for _, m := range append(r.lovelaceSent("lovelace/config"), r.lovelaceSent("lovelace/config/save")...) {
		if strings.Contains(m, "yaml-dash") {
			t.Errorf("a YAML dashboard's configuration was requested: %s", m)
		}
	}
	if strings.Contains(r.auditText(t), "canary-yaml") {
		t.Error("the audit log holds the YAML dashboard's content")
	}
	if waiting := r.approvals(t); len(waiting) != 0 {
		t.Errorf("a call on a YAML dashboard waits: %+v", waiting)
	}

	// The control: on a dashboard in storage mode each reads it.
	for tool, extra := range calls {
		before := len(r.lovelaceSent("lovelace/config"))
		args := map[string]any{"url_path": "airlock-energy"}
		for k, v := range extra {
			args[k] = v
		}
		_, _ = r.callToolWith(t, accessToken, tool, args)
		if got := r.lovelaceSent("lovelace/config"); len(got) == before || !strings.Contains(got[len(got)-1], `"url_path":"airlock-energy"`) {
			t.Errorf("control: %s did not read the stored dashboard: %v", tool, got)
		}
	}
}

// The default dashboard is never addressed and force is never sent: a
// url_path null, absent or empty is refused before anything is sent, and
// every lovelace/config command the tools send names its dashboard. The
// control of the stand-in's count is
// TestLovelaceConfigWithoutItsDashboardIsCounted (provisiontest).
func TestServedDashboardToolsAlwaysNameTheDashboard(t *testing.T) {
	t.Parallel()
	r, accessToken := startDashboardServer(t, storedTile(t, "light.allowed", false))
	for _, tool := range []string{"dashboard_get", "dashboard_update", "dashboard_save", "dashboard_delete", "dashboard_create"} {
		for _, path := range []any{nil, "", "absent"} {
			args := map[string]any{"title": "X", "config": dashboardHeading}
			if path != "absent" {
				args["url_path"] = path
			}
			text, isError := r.callToolWith(t, accessToken, tool, args)
			if !isError || strings.HasPrefix(text, "NOT RUN YET") {
				t.Errorf("%s with url_path %v: isError = %t, %s", tool, path, isError, text)
			}
		}
	}
	r.home.Mu.Lock()
	for _, c := range r.home.CoreCommands {
		if strings.HasPrefix(c, "lovelace/") {
			t.Errorf("a call without a dashboard sent %s", c)
		}
	}
	r.home.Mu.Unlock()

	// Every tool driven the way it works: what it sends names the dashboard.
	for _, args := range []struct {
		tool string
		args map[string]any
	}{
		{"dashboard_list", map[string]any{}},
		{"dashboard_get", map[string]any{"url_path": "airlock-energy"}},
		{"dashboard_save", map[string]any{"url_path": "airlock-energy", "config": dashboardHeading}},
		{"dashboard_update", map[string]any{"url_path": "airlock-energy", "title": "Power"}},
		{"dashboard_create", map[string]any{"url_path": "airlock-new", "title": "New", "config": dashboardHeading}},
		{"dashboard_delete", map[string]any{"url_path": "airlock-new"}},
	} {
		if args.tool == "dashboard_list" || args.tool == "dashboard_get" {
			if _, isError := r.callToolWith(t, accessToken, args.tool, args.args); isError {
				t.Fatalf("%s failed", args.tool)
			}
			continue
		}
		if text, isError := r.writeServed(t, accessToken, args.tool, args.args); isError {
			t.Fatalf("%s failed: %s", args.tool, text)
		}
	}
	for _, c := range []string{"lovelace/config", "lovelace/config/save"} {
		for _, m := range r.lovelaceSent(c) {
			var msg map[string]any
			_ = json.Unmarshal([]byte(m), &msg)
			if path, ok := msg["url_path"].(string); !ok || path == "" || msg["force"] != nil {
				t.Errorf("%s sent without its dashboard: %s", c, m)
			}
		}
	}
	r.home.Mu.Lock()
	unnamed := r.home.Unnamed
	r.home.Mu.Unlock()
	if unnamed != 0 || len(r.lovelaceSent("lovelace/config/save")) == 0 {
		t.Errorf("%d unnamed lovelace/config commands; saves %v", unnamed, r.lovelaceSent("lovelace/config/save"))
	}
}

// A configuration the check cannot read is not returned: a custom card's
// value is in neither the result nor the audit log, and one that shows an
// entity the client may not read is withheld whole. The control: a plain
// configuration is returned in the form a client writes.
func TestServedDashboardGetWithholdsWhatItCannotRead(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		stored   string
		withheld bool
	}{
		"custom card":   {customCanary, true},
		"denied entity": {"", true},
		"plain":         {"", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			stored := c.stored
			switch name {
			case "denied entity":
				stored = storedTile(t, "light.denied", false)
			case "plain":
				stored = storedTile(t, "light.allowed", true)
			}
			r, accessToken := startDashboardServer(t, stored)
			r.setRules(t, append(slices.Clone(dashboardRules), dashboardDenyRead)...)
			text, isError := r.callToolWith(t, accessToken, "dashboard_get", map[string]any{"url_path": "airlock-energy"})
			if isError {
				t.Fatalf("get: %s", text)
			}
			if got := strings.Contains(text, `content_withheld`); got != c.withheld {
				t.Errorf("withheld = %t, want %t: %s", got, c.withheld, text)
			}
			if c.withheld && (strings.Contains(text, "canary") || strings.Contains(text, "light.denied") || strings.Contains(text, `"config"`)) {
				t.Errorf("something of the configuration went out: %s", text)
			}
			if !c.withheld && !strings.Contains(text, `\"control\":\"toggle\"`) && !strings.Contains(text, `"control":"toggle"`) {
				t.Errorf("control: the plain configuration is not returned in the client's form: %s", text)
			}
			if strings.Contains(r.auditText(t), "canary") {
				t.Error("the audit log holds the withheld value")
			}
			decision, _, result := r.lastRecord(t, "dashboard_get")
			if decision != "allow" {
				t.Errorf("the read was decided %q", decision)
			}
			// The record names why, at the place the check refused.
			if name == "custom card" && !strings.Contains(result, "config.views[0].cards[0].type") {
				t.Errorf("the record does not name the refused place: %s", result)
			}
		})
	}
}

// What ha-airlock cannot read it does not write over: a save, a change of
// the panel and a deletion of a dashboard whose stored configuration the
// check refuses are refused without telling the client why, and nothing is
// sent beyond reads. The control: over a plain configuration each parks.
func TestServedDashboardIsNotWrittenOverWhatCannotBeRead(t *testing.T) {
	t.Parallel()
	calls := map[string]map[string]any{
		"dashboard_save":   {"url_path": "airlock-energy", "config": dashboardHeading},
		"dashboard_update": {"url_path": "airlock-energy", "title": "Power"},
		"dashboard_delete": {"url_path": "airlock-energy"},
	}
	r, accessToken := startDashboardServer(t, customCanary)
	for tool, args := range calls {
		text, isError := r.callToolWith(t, accessToken, tool, args)
		decision, _, result := r.lastRecord(t, tool)
		if !isError || decision != "content_refused" || strings.Contains(text, "canary") || strings.Contains(text, "custom") {
			t.Errorf("%s over an unreadable configuration: isError = %t, %q, %q: %s", tool, isError, decision, result, text)
		}
	}
	if waiting := r.approvals(t); len(waiting) != 0 {
		t.Errorf("a call over an unreadable configuration waits: %+v", waiting)
	}
	if writes := r.lovelaceWrites(); len(writes) != 0 {
		t.Errorf("Home Assistant was sent %v", writes)
	}
	if strings.Contains(r.auditText(t), "canary") {
		t.Error("the audit log holds the stored value")
	}

	r.putConfig("airlock-energy", storedTile(t, "light.allowed", false))
	for tool, args := range calls {
		if text, _ := r.callToolWith(t, accessToken, tool, args); !strings.HasPrefix(text, "NOT RUN YET") {
			t.Errorf("control: %s over a plain configuration: %s", tool, text)
		}
	}
}

// The approval is bound to the state before: a configuration changed
// after the approval is a new request; one changed between the plan's
// read and the write's is not written, and its change is recorded as not
// made. The control: unchanged, it is saved.
func TestServedDashboardSaveIsBoundToTheStateBefore(t *testing.T) {
	t.Parallel()
	plain := storedTile(t, "light.allowed", false)
	args := map[string]any{"url_path": "airlock-energy", "config": dashboardHeading}
	approve := func(t *testing.T, r *running, accessToken string) {
		t.Helper()
		if text, _ := r.callToolWith(t, accessToken, "dashboard_save", args); !strings.HasPrefix(text, "NOT RUN YET") {
			t.Fatalf("before the approval: %s", text)
		}
		waiting := r.approvals(t)
		if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
			t.Fatalf("approve: %d %s", got.status, got.body)
		}
	}

	t.Run("changed after the approval", func(t *testing.T) {
		t.Parallel()
		r, accessToken := startDashboardServer(t, plain)
		approve(t, r, accessToken)
		r.putConfig("airlock-energy", storedTile(t, "light.hidden", false))
		if text, _ := r.callToolWith(t, accessToken, "dashboard_save", args); !strings.HasPrefix(text, "NOT RUN YET") {
			t.Fatalf("repeated over a changed configuration: %s", text)
		}
		if saved := r.lovelaceSent("lovelace/config/save"); len(saved) != 0 {
			t.Errorf("saved %v", saved)
		}
	})
	t.Run("changed between plan and write", func(t *testing.T) {
		t.Parallel()
		r, accessToken := startDashboardServer(t, plain)
		approve(t, r, accessToken)
		other := storedTile(t, "light.hidden", false)
		r.home.Mu.Lock()
		first := r.home.ConfigReads + 1
		r.home.OnConfigRead = func(h *provisiontest.Home, n int) {
			if n == first {
				h.DashboardConfigs["airlock-energy"] = other
			}
		}
		r.home.Mu.Unlock()
		text, isError := r.callToolWith(t, accessToken, "dashboard_save", args)
		if !isError || !strings.Contains(text, "changed since it was read") {
			t.Fatalf("written over a configuration changed since the plan: isError = %t, %s", isError, text)
		}
		if saved := r.lovelaceSent("lovelace/config/save"); len(saved) != 0 {
			t.Errorf("saved %v", saved)
		}
		if stored, _ := r.storedConfig("airlock-energy"); stored != other {
			t.Errorf("the stored configuration is %s", stored)
		}
		if journal := r.journal(t); len(journal) != 1 || journal[0].Failed == "" {
			t.Errorf("the change is not recorded as not made: %+v", journal)
		}
	})
	t.Run("unchanged", func(t *testing.T) {
		t.Parallel()
		r, accessToken := startDashboardServer(t, plain)
		approve(t, r, accessToken)
		if text, isError := r.callToolWith(t, accessToken, "dashboard_save", args); isError || strings.HasPrefix(text, "NOT RUN YET") {
			t.Fatalf("control: %s", text)
		}
		if saved := r.lovelaceSent("lovelace/config/save"); len(saved) != 1 {
			t.Errorf("control: saved %v", saved)
		}
	})
}

// Every write of a dashboard is undone from the page, by its own tool:
// a save by the configuration before, an absent one by an empty one, a
// change of the panel by the fields before, a creation by deleting it, a
// deletion by creating it again with its configuration.
func TestServedDashboardChangeIsUndone(t *testing.T) {
	t.Parallel()
	plain := storedTile(t, "light.allowed", false)
	for _, c := range []struct {
		name, tool, stored string
		args               map[string]any
		check              func(t *testing.T, r *running)
	}{
		{
			"save", "dashboard_save", plain,
			map[string]any{"url_path": "airlock-energy", "config": dashboardHeading},
			func(t *testing.T, r *running) {
				t.Helper()
				if got, _ := r.storedConfig("airlock-energy"); got != plain {
					t.Errorf("after the undo %s, want %s", got, plain)
				}
			},
		},
		{
			"save over none", "dashboard_save", "",
			map[string]any{"url_path": "airlock-energy", "config": dashboardHeading},
			func(t *testing.T, r *running) {
				t.Helper()
				if got, _ := r.storedConfig("airlock-energy"); got != `{"views":[]}` {
					t.Errorf("after the undo %s, want an empty configuration", got)
				}
				if deleted := r.lovelaceSent("lovelace/config/delete"); len(deleted) != 0 {
					t.Errorf("the undo deleted the configuration: %v", deleted)
				}
			},
		},
		{
			"update", "dashboard_update", plain,
			map[string]any{"url_path": "airlock-energy", "title": "Power", "icon": "mdi:flash"},
			func(t *testing.T, r *running) {
				t.Helper()
				r.home.Mu.Lock()
				defer r.home.Mu.Unlock()
				var item map[string]any
				_ = json.Unmarshal([]byte(r.home.Dashboards["airlock-energy"]), &item)
				if _, icon := item["icon"]; item["title"] != "Energy" || icon {
					t.Errorf("after the undo %v", item)
				}
			},
		},
		{
			"create", "dashboard_create", plain,
			map[string]any{"url_path": "airlock-new", "title": "New", "config": dashboardHeading},
			func(t *testing.T, r *running) {
				t.Helper()
				r.home.Mu.Lock()
				defer r.home.Mu.Unlock()
				if _, ok := r.home.Dashboards["airlock-new"]; ok {
					t.Error("the created dashboard is still there")
				}
				if _, ok := r.home.DashboardConfigs["airlock-new"]; ok {
					t.Error("the created dashboard's configuration is still there")
				}
			},
		},
		{
			"delete", "dashboard_delete", plain,
			map[string]any{"url_path": "airlock-energy"},
			func(t *testing.T, r *running) {
				t.Helper()
				if got, _ := r.storedConfig("airlock-energy"); got != plain {
					t.Errorf("after the undo %s, want %s", got, plain)
				}
				r.home.Mu.Lock()
				defer r.home.Mu.Unlock()
				var item map[string]any
				_ = json.Unmarshal([]byte(r.home.Dashboards["airlock-energy"]), &item)
				if item["title"] != "Energy" || item["mode"] != "storage" {
					t.Errorf("after the undo %v", item)
				}
			},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startDashboardServer(t, c.stored)
			if text, isError := r.writeServed(t, accessToken, c.tool, c.args); isError {
				t.Fatalf("write: %s", text)
			}
			made := r.changes(t)
			if len(made) != 1 || !made[0].Undoable {
				t.Fatalf("the change is not offered for undo: %+v", made)
			}
			if got := r.undo(t, made[0].ID); got.status != http.StatusOK {
				t.Fatalf("undo: %d %s", got.status, got.body)
			}
			c.check(t, r)
		})
	}
}

// An undo over a dashboard changed since is refused, and nothing is
// written.
func TestServedDashboardUndoIsRefusedWhenChangedSince(t *testing.T) {
	t.Parallel()
	r, accessToken := startDashboardServer(t, storedTile(t, "light.allowed", false))
	if text, isError := r.writeServed(t, accessToken, "dashboard_save", map[string]any{"url_path": "airlock-energy", "config": dashboardHeading}); isError {
		t.Fatalf("write: %s", text)
	}
	edited := storedTile(t, "light.hidden", false)
	r.putConfig("airlock-energy", edited)
	saves := len(r.lovelaceSent("lovelace/config/save"))
	made := r.changes(t)
	if got := r.undo(t, made[0].ID); got.status != http.StatusConflict {
		t.Fatalf("undo over an edit: %d %s", got.status, got.body)
	}
	if got, _ := r.storedConfig("airlock-energy"); got != edited || len(r.lovelaceSent("lovelace/config/save")) != saves {
		t.Errorf("the undo wrote over the edit: %s", got)
	}
}

// A deletion is not undone over a dashboard that holds its url_path again:
// that would be another's.
func TestServedDashboardDeletionIsNotUndoneOverANewPanel(t *testing.T) {
	t.Parallel()
	r, accessToken := startDashboardServer(t, storedTile(t, "light.allowed", false))
	if text, isError := r.writeServed(t, accessToken, "dashboard_delete", map[string]any{"url_path": "airlock-energy"}); isError {
		t.Fatalf("delete: %s", text)
	}
	r.home.Mu.Lock()
	r.home.Dashboards["airlock-energy"] = strings.Replace(energyDashboard, `"Energy"`, `"Other"`, 1)
	r.home.Mu.Unlock()
	// The dashboard under the standing deletion is on the "what acts" card,
	// changed since, as a deleted scene held again is.
	if item := r.oneWritten(t); item.Kind != "dashboard" || item.Object != "airlock-energy" || !item.ChangedSince {
		t.Errorf("the page: %+v, want the dashboard changed since", item)
	}
	made := r.changes(t)
	if got := r.undo(t, made[0].ID); got.status != http.StatusConflict {
		t.Fatalf("undo over a new dashboard: %d %s", got.status, got.body)
	}
	if created := r.lovelaceSent("lovelace/dashboards/create"); len(created) != 0 {
		t.Errorf("the undo created %v", created)
	}
}

// Each decision of the owner's rules, per dashboard tool, through the
// served path: a dashboard is selected only by a rule over all, so a rule
// over a domain neither lets a dashboard be read nor written; a change
// asks under ask and runs once approved, is refused under deny and where
// no rule matches, and a rule that would allow it is not accepted.
func TestServedDashboardToolsFollowTheRules(t *testing.T) {
	t.Parallel()
	plain := storedTile(t, "light.allowed", false)
	readLights := `{"id":"read-lights","name":"Read lights","enabled":true,"clients":{},"subject":{"domains":["light"]},` +
		`"except":{},"classes":["read"],"effect":"allow"}`
	denyDashboards := `{"id":"deny-dashboards","name":"Deny dashboards","enabled":true,"clients":{},"subject":{"all":true},` +
		`"except":{},"classes":["configure:dashboard"],"effect":"deny"}`
	controlAllowed := `{"id":"control-allowed","name":"Control allowed","enabled":true,"clients":{},"subject":{"entities":["light.allowed"]},` +
		`"except":{},"classes":["control"],"effect":"ask"}`

	t.Run("reads", func(t *testing.T) {
		t.Parallel()
		r, accessToken := startDashboardServer(t, plain)
		get := map[string]any{"url_path": "airlock-energy"}
		r.setRules(t, readEverything)
		if text, isError := r.callToolWith(t, accessToken, "dashboard_list", map[string]any{}); isError || !strings.Contains(text, "airlock-energy") {
			t.Errorf("list under a rule over all: %s", text)
		}
		if text, isError := r.callToolWith(t, accessToken, "dashboard_get", get); isError || !strings.Contains(text, "light.allowed") {
			t.Errorf("get under a rule over all: %s", text)
		}
		r.setRules(t, readLights)
		if text, isError := r.callToolWith(t, accessToken, "dashboard_list", map[string]any{}); isError || strings.Contains(text, "airlock-energy") {
			t.Errorf("list under a rule over a domain: isError = %t, %s", isError, text)
		}
		if text, isError := r.callToolWith(t, accessToken, "dashboard_get", get); !isError {
			t.Errorf("get under a rule over a domain: %s", text)
		}
		if decision, _, _ := r.lastRecord(t, "dashboard_get"); decision != "deny" {
			t.Errorf("get under a rule over a domain was decided %q", decision)
		}
		r.setRules(t)
		for _, tool := range []string{"dashboard_list", "dashboard_get"} {
			if text, isError := r.callToolWith(t, accessToken, tool, get); !isError {
				t.Errorf("%s under no rule: %s", tool, text)
			}
			if decision, _, _ := r.lastRecord(t, tool); decision != "deny" {
				t.Errorf("%s under no rule was decided %q", tool, decision)
			}
		}
	})

	writes := map[string]map[string]any{
		"dashboard_create": {"url_path": "airlock-new", "title": "New", "config": dashboardHeading},
		"dashboard_update": {"url_path": "airlock-energy", "title": "Power"},
		"dashboard_save":   {"url_path": "airlock-energy", "config": dashboardHeading},
		"dashboard_delete": {"url_path": "airlock-energy"},
	}
	for tool, args := range writes {
		t.Run(tool, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startDashboardServer(t, plain)
			for name, set := range map[string][]string{
				"deny":     {readEverything, controlAllowed, opens("dashboard", everything), denyDashboards},
				"no match": {readEverything, controlAllowed, opens("scene", everything)},
			} {
				r.setRules(t, set...)
				text, isError := r.callToolWith(t, accessToken, tool, args)
				decision, _, _ := r.lastRecord(t, tool)
				if !isError || decision != "deny" {
					t.Errorf("%s: isError = %t, decision %q: %s", name, isError, decision, text)
				}
			}
			allow := strings.Replace(opens("dashboard", everything), `"effect":"ask"`, `"effect":"allow"`, 1)
			if checked := r.checkRules(t, r.ruleSet(t).Hash, ruleText(readEverything, allow)); checked.Valid {
				t.Errorf("a rule that allows configure:dashboard was accepted: %+v", checked)
			}
			if writes := r.lovelaceWrites(); len(writes) != 0 {
				t.Errorf("a refused call sent %v", writes)
			}
			r.setRules(t, readEverything, controlAllowed, opens("dashboard", everything))
			if text, isError := r.writeServed(t, accessToken, tool, args); isError {
				t.Fatalf("ask, approved: %s", text)
			}
			if decision, _, result := r.lastRecord(t, tool); decision != "ask" || !strings.HasPrefix(result, "ok") {
				t.Errorf("ask, approved: %q, %q", decision, result)
			}
			if writes := r.lovelaceWrites(); len(writes) == 0 {
				t.Error("ask, approved: nothing was written")
			}
		})
	}
}

// A creation whose second write, the save of its configuration, got no
// answer may have been made: it is recorded as of unknown outcome, the
// dashboard is not deleted again, and the change stays for undo.
func TestADashboardCreationWhoseSaveAnswerIsLostIsUnknown(t *testing.T) {
	t.Parallel()
	home := provisiontest.NewHome(t)
	home.CoreResults = map[string]string{}
	w, change := withholding(t, home)
	r := launch(t, launchSpec{home: home, options: `{"public_url":"` + publicURL + `"}`, change: change})
	unknownWorld(t, home)
	r.setRules(t, unknownRules...)
	accessToken := r.authorize(t, "local")
	w.holdOnly("lovelace/config/save")

	tool, _ := catalog.Lookup("dashboard_create")
	text, outcome, held := r.reached(t, w, accessToken, &tool, true)
	if !slices.Contains(held, "lovelace/dashboards/create") || !slices.Contains(held, "lovelace/config/save") {
		t.Fatalf("the writes sent: %v: %s", held, text)
	}
	if outcome.Event != audit.EventOutcomeUnknown || !strings.HasPrefix(outcome.Result, "unknown: ") {
		t.Fatalf("outcome %+v: %s", outcome, text)
	}
	if deleted := r.lovelaceSent("lovelace/dashboards/delete"); len(deleted) != 0 {
		t.Errorf("a dashboard whose save may have landed was deleted again: %v", deleted)
	}
	if made := r.changes(t); len(made) != 1 || !made[0].Undoable {
		t.Errorf("the change is not kept for undo: %+v", made)
	}
}

// The page says where an undo cannot give back what was before: a save
// over a dashboard Home Assistant held no configuration for is undone by
// an empty one, and both the change and the written item say so, beside
// the dashboard's title as its name. The controls: a save over a
// configuration and a change of the panel over none are restored as they
// were, and say nothing.
func TestServedDashboardPageSaysWhereAnUndoLeavesNoViews(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, tool, stored string
		args               map[string]any
		empties            bool
	}{
		{"save over none", "dashboard_save", "", map[string]any{"url_path": "airlock-energy", "config": dashboardHeading}, true},
		{"save over a configuration", "dashboard_save", storedTile(t, "light.allowed", false), map[string]any{"url_path": "airlock-energy", "config": dashboardHeading}, false},
		{"update over none", "dashboard_update", "", map[string]any{"url_path": "airlock-energy", "title": "Power"}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startDashboardServer(t, c.stored)
			if text, isError := r.writeServed(t, accessToken, c.tool, c.args); isError {
				t.Fatalf("write: %s", text)
			}
			got := r.apiRequest(t, http.MethodGet, "/api/v1/changes", "admin-user-id", "system-admin", r.pageToken(t))
			var listed struct {
				Items []struct {
					Change struct {
						NameBefore  string `json:"name_before"`
						UndoEmpties bool   `json:"undo_empties"`
					} `json:"change"`
				} `json:"items"`
			}
			if err := json.Unmarshal([]byte(got.body), &listed); err != nil || len(listed.Items) != 1 {
				t.Fatalf("api/v1/changes: %d %s", got.status, got.body)
			}
			if listed.Items[0].Change.UndoEmpties != c.empties {
				t.Errorf("the change says undo_empties %t, want %t", listed.Items[0].Change.UndoEmpties, c.empties)
			}
			if listed.Items[0].Change.NameBefore != "Energy" {
				t.Errorf("the change names the dashboard %q, want its title", listed.Items[0].Change.NameBefore)
			}
			got = r.apiRequest(t, http.MethodGet, "/api/v1/written", "admin-user-id", "system-admin", r.pageToken(t))
			var written struct {
				Items []struct {
					UndoEmpties bool `json:"undo_empties"`
				} `json:"items"`
			}
			if err := json.Unmarshal([]byte(got.body), &written); err != nil || len(written.Items) != 1 {
				t.Fatalf("api/v1/written: %d %s", got.status, got.body)
			}
			if written.Items[0].UndoEmpties != c.empties {
				t.Errorf("the written item says undo_empties %t, want %t", written.Items[0].UndoEmpties, c.empties)
			}
		})
	}
}

// The card of what ha-airlock wrote lays the state as left beside the
// present one. That difference is no change and has no undo, so it says
// nothing of one, not even where a configuration came since: the undo of
// the panel change named there would empty nothing.
func TestServedWrittenDashboardsDriftOffersNoEmptyingUndo(t *testing.T) {
	t.Parallel()
	r, accessToken := startDashboardServer(t, "")
	if text, isError := r.writeServed(t, accessToken, "dashboard_update", map[string]any{"url_path": "airlock-energy", "title": "Power"}); isError {
		t.Fatalf("update: %s", text)
	}
	r.putConfig("airlock-energy", storedTile(t, "light.allowed", false))
	got := r.apiRequest(t, http.MethodGet, "/api/v1/written", "admin-user-id", "system-admin", r.pageToken(t))
	var written struct {
		Items []struct {
			ChangedSince bool `json:"changed_since"`
			View         *struct {
				UndoEmpties bool `json:"undo_empties"`
			} `json:"view"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(got.body), &written); err != nil || len(written.Items) != 1 {
		t.Fatalf("api/v1/written: %d %s", got.status, got.body)
	}
	if it := written.Items[0]; !it.ChangedSince || it.View == nil {
		t.Fatalf("the edit after the write is not shown: %s", got.body)
	}
	if written.Items[0].View.UndoEmpties {
		t.Errorf("the drift says its undo leaves an empty configuration: %s", got.body)
	}
}

// emptiedBehindAnUpdate makes, on a dashboard without a configuration, a
// panel change and then a save, and takes the save back: Home Assistant
// then holds an empty configuration where the panel change left none. It
// returns the panel change's id.
func emptiedBehindAnUpdate(t *testing.T, r *running, accessToken string) string {
	t.Helper()
	if text, isError := r.writeServed(t, accessToken, "dashboard_update", map[string]any{"url_path": "airlock-energy", "title": "Power"}); isError {
		t.Fatalf("update: %s", text)
	}
	if text, isError := r.writeServed(t, accessToken, "dashboard_save", map[string]any{"url_path": "airlock-energy", "config": dashboardHeading}); isError {
		t.Fatalf("save: %s", text)
	}
	made := r.changes(t)
	if len(made) != 2 || made[0].Tool != "dashboard_save" || made[1].Tool != "dashboard_update" {
		t.Fatalf("changes: %+v", made)
	}
	if got := r.undo(t, made[0].ID); got.status != http.StatusOK {
		t.Fatalf("undo of the save: %d %s", got.status, got.body)
	}
	if got, _ := r.storedConfig("airlock-energy"); got != `{"views":[]}` {
		t.Fatalf("after the undo of the save %s, want an empty configuration", got)
	}
	return made[1].ID
}

// An undo of a save over a dashboard without a configuration leaves an
// empty one, not none: the panel change before the save is still undone,
// because the state is the one ha-airlock's own undo left, read back and
// kept in the journal. The panel goes back, the empty configuration stays,
// and each undo is one audit record.
func TestServedDashboardUpdateIsUndoneBehindAnEmptyingUndo(t *testing.T) {
	t.Parallel()
	r, accessToken := startDashboardServer(t, "")
	update := emptiedBehindAnUpdate(t, r, accessToken)
	if got := r.undo(t, update); got.status != http.StatusOK {
		t.Fatalf("undo of the panel change behind the emptying undo: %d %s", got.status, got.body)
	}
	r.home.Mu.Lock()
	var item map[string]any
	_ = json.Unmarshal([]byte(r.home.Dashboards["airlock-energy"]), &item)
	r.home.Mu.Unlock()
	if item["title"] != "Energy" {
		t.Errorf("after the undo the panel is %v, want the title Energy", item)
	}
	if got, _ := r.storedConfig("airlock-energy"); got != `{"views":[]}` {
		t.Errorf("after the undo the configuration is %s, want the empty one the save's undo left", got)
	}
	done := 0
	for _, e := range r.auditEvents(t, "change_undone") {
		if strings.HasPrefix(string(e["result"]), `"ok: change`) {
			done++
		}
	}
	if done != 2 {
		t.Errorf("undo outcomes recorded: %d, want 2", done)
	}
}

// retitle changes the dashboard's title in the stand-in, as the owner
// does in Home Assistant's own settings.
func (r *running) retitle(t *testing.T, path, title string) {
	t.Helper()
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	var item map[string]any
	if err := json.Unmarshal([]byte(r.home.Dashboards[path]), &item); err != nil {
		t.Fatal(err)
	}
	item["title"] = title
	raw, err := json.Marshal(item)
	if err != nil {
		t.Fatal(err)
	}
	r.home.Dashboards[path] = string(raw)
}

// The panel change behind an emptying undo is undone only over the state
// that undo left: not over an empty configuration the owner saved, not
// while the later save stands, not over an edit after the undo, and not
// where the later save started from another state than the panel change
// left. Each refusal writes nothing. The control: the same sequence
// without any of these passes.
func TestServedDashboardUndoBehindAnEmptyingUndoStaysBound(t *testing.T) {
	t.Parallel()
	update := map[string]any{"url_path": "airlock-energy", "title": "Power"}
	save := map[string]any{"url_path": "airlock-energy", "config": dashboardHeading}
	for _, c := range []struct {
		name string
		// arrange makes the changes and returns the panel change's id.
		arrange func(t *testing.T, r *running, accessToken string) string
		undone  bool
	}{
		{"the control: an emptying undo of the later save", emptiedBehindAnUpdate, true},
		{"the owner saved an empty configuration", func(t *testing.T, r *running, accessToken string) string {
			t.Helper()
			if text, isError := r.writeServed(t, accessToken, "dashboard_update", update); isError {
				t.Fatalf("update: %s", text)
			}
			r.putConfig("airlock-energy", `{"views":[]}`)
			return r.changes(t)[0].ID
		}, false},
		{"the later save stands", func(t *testing.T, r *running, accessToken string) string {
			t.Helper()
			if text, isError := r.writeServed(t, accessToken, "dashboard_update", update); isError {
				t.Fatalf("update: %s", text)
			}
			if text, isError := r.writeServed(t, accessToken, "dashboard_save", save); isError {
				t.Fatalf("save: %s", text)
			}
			return r.changes(t)[1].ID
		}, false},
		{"a later save of the state the emptying undo left stands", func(t *testing.T, r *running, accessToken string) string {
			t.Helper()
			id := emptiedBehindAnUpdate(t, r, accessToken)
			if text, isError := r.writeServed(t, accessToken, "dashboard_save", map[string]any{"url_path": "airlock-energy", "config": map[string]any{"views": []any{}}}); isError {
				t.Fatalf("save of empty views: %s", text)
			}
			return id
		}, false},
		{"an edit after the emptying undo", func(t *testing.T, r *running, accessToken string) string {
			t.Helper()
			id := emptiedBehindAnUpdate(t, r, accessToken)
			r.putConfig("airlock-energy", storedTile(t, "light.allowed", false))
			return id
		}, false},
		{"the later save started from another state", func(t *testing.T, r *running, accessToken string) string {
			t.Helper()
			if text, isError := r.writeServed(t, accessToken, "dashboard_update", update); isError {
				t.Fatalf("update: %s", text)
			}
			r.retitle(t, "airlock-energy", "Other")
			if text, isError := r.writeServed(t, accessToken, "dashboard_save", save); isError {
				t.Fatalf("save: %s", text)
			}
			made := r.changes(t)
			if got := r.undo(t, made[0].ID); got.status != http.StatusOK {
				t.Fatalf("undo of the save: %d %s", got.status, got.body)
			}
			return made[1].ID
		}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startDashboardServer(t, "")
			id := c.arrange(t, r, accessToken)
			writes := len(r.lovelaceWrites())
			got := r.undo(t, id)
			if c.undone {
				if got.status != http.StatusOK {
					t.Fatalf("undo: %d %s", got.status, got.body)
				}
				return
			}
			if got.status != http.StatusConflict || !strings.Contains(got.body, "changed_since") {
				t.Fatalf("undo: %d %s, want refused as changed since", got.status, got.body)
			}
			if now := r.lovelaceWrites(); len(now) != writes {
				t.Errorf("the refused undo wrote: %v", now[writes:])
			}
		})
	}
}

// An undo whose state left cannot be read back is undone all the same,
// and its audit record says so; but it vouches for no state, so the
// panel change behind it stays refused.
func TestAnUndoWhoseStateLeftCannotBeReadIsStillUndone(t *testing.T) {
	t.Parallel()
	r, accessToken := startDashboardServer(t, "")
	if text, isError := r.writeServed(t, accessToken, "dashboard_update", map[string]any{"url_path": "airlock-energy", "title": "Power"}); isError {
		t.Fatalf("update: %s", text)
	}
	if text, isError := r.writeServed(t, accessToken, "dashboard_save", map[string]any{"url_path": "airlock-energy", "config": dashboardHeading}); isError {
		t.Fatalf("save: %s", text)
	}
	made := r.changes(t)
	r.home.Mu.Lock()
	r.home.CoreFailThen = map[string]map[string]string{"lovelace/config/save": {"lovelace/config": "unknown_error"}}
	r.home.Mu.Unlock()
	if got := r.undo(t, made[0].ID); got.status != http.StatusOK {
		t.Fatalf("undo of the save: %d %s", got.status, got.body)
	}
	r.home.Mu.Lock()
	delete(r.home.CoreFail, "lovelace/config")
	r.home.Mu.Unlock()
	if now := r.changes(t); now[0].Undoable {
		t.Errorf("the save is still offered for undo: %+v", now[0])
	}
	noted := false
	for _, e := range r.auditEvents(t, "change_undone") {
		if strings.Contains(string(e["result"]), "the state the undo left could not be read back") {
			noted = true
		}
	}
	if !noted {
		t.Errorf("no undo record says the state left was not read:\n%s", r.auditText(t))
	}
	if got := r.undo(t, made[1].ID); got.status != http.StatusConflict {
		t.Fatalf("undo of the panel change behind an unread undo: %d %s", got.status, got.body)
	}
}

// The "what acts" card asks what the undo asks: the panel change behind
// an emptying undo is not shown as changed since.
func TestServedWrittenShowsADashboardAsLeftBehindAnEmptyingUndo(t *testing.T) {
	t.Parallel()
	r, accessToken := startDashboardServer(t, "")
	update := emptiedBehindAnUpdate(t, r, accessToken)
	items := r.written(t)
	if len(items) != 1 || items[0].Change != update {
		t.Fatalf("written: %+v", items)
	}
	if items[0].ChangedSince {
		t.Errorf("the panel change is shown as changed since: %+v", items[0])
	}
	if changed := r.changes(t); changed[1].Check != "as_left" {
		t.Errorf("the changes list checks the panel change as %q: %s", changed[1].Check, changed[1].CheckDetail)
	}
}
