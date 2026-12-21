// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// poisonedYAML is what Core lists for yamlDashboard after an
// administrator's lovelace/dashboards/update of the stored dashboard it
// hides: the stored item, as storage, under the YAML dashboard whose file
// lovelace/config still reads (components/lovelace/__init__.py:217-222,
// websocket.py:54 @357c709e39a; measured, ADR 0017).
const poisonedYAML = `{"id":"yaml_dash","url_path":"yaml-dash","mode":"storage","title":"Renamed","show_in_sidebar":true,"require_admin":false}`

// A YAML dashboard that Core lists as stored, after an update of the
// stored dashboard it hides, stays refused to every tool that names it:
// the mode learned when Core listed it in YAML holds, also across a
// restart of ha-airlock in the same Core run, and after a delete of the
// hidden dashboard a create on its url_path is refused (ADR 0048). The
// control: the stored dashboard without a YAML twin still reads.
func TestServedDashboardHiddenByYAMLIsRefusedWhenListedStorage(t *testing.T) {
	t.Parallel()
	first, _ := startDashboardServer(t, storedTile(t, "light.allowed", false))
	// The server started before the stand-in listed the YAML dashboard, as
	// a server does whose first reading came before an update: a second
	// server on the same data directory reads the list with the YAML
	// dashboard in it, in the same Core run.
	first.stop()
	r := launch(t, launchSpec{home: first.home, dataDir: first.dataDir})
	accessToken := r.authorize(t, "local")
	modes, err := os.ReadFile(filepath.Join(r.dataDir, "dashboard-modes.json"))
	if err != nil || !strings.Contains(string(modes), `"yaml":["yaml-dash"]`) {
		t.Fatalf("the modes learned: %s, %v", modes, err)
	}

	r.home.Mu.Lock()
	r.home.Dashboards["yaml-dash"] = poisonedYAML
	r.home.Mu.Unlock()
	refusedOn := func(phase string) {
		t.Helper()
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
				t.Errorf("%s: %s on a YAML dashboard listed as stored: isError = %t, %s", phase, tool, isError, text)
			}
		}
		listed, _ := r.callToolWith(t, accessToken, "dashboard_list", map[string]any{})
		if !strings.Contains(listed, `"url_path":"yaml-dash"`) || !strings.Contains(listed, `"mode":"yaml"`) {
			t.Errorf("%s: dashboard_list: %s", phase, listed)
		}
	}
	refusedOn("listed as stored")

	// A restart of ha-airlock in the same Core run does not unlearn it: the
	// list it reads shows the YAML dashboard as stored.
	r.stop()
	r = launch(t, launchSpec{home: r.home, dataDir: r.dataDir})
	accessToken = r.authorize(t, "local")
	refusedOn("after a restart of ha-airlock")

	// A delete of the hidden dashboard removes the YAML one from Core's
	// list until Core restarts (__init__.py:193-195): its url_path is not
	// free for a stored dashboard.
	r.home.Mu.Lock()
	delete(r.home.Dashboards, "yaml-dash")
	r.home.Mu.Unlock()
	if text, isError := r.callToolWith(t, accessToken, "dashboard_create",
		map[string]any{"url_path": "yaml-dash", "title": "New", "config": dashboardHeading}); !isError {
		t.Errorf("a create on a YAML dashboard's url_path: %s", text)
	}

	for _, m := range append(r.lovelaceSent("lovelace/config"), r.lovelaceSent("lovelace/config/save")...) {
		if strings.Contains(m, "yaml-dash") {
			t.Errorf("a YAML dashboard's configuration was requested: %s", m)
		}
	}
	if writes := r.lovelaceWrites(); len(writes) != 0 {
		t.Errorf("Home Assistant was sent %v", writes)
	}
	if strings.Contains(r.auditText(t), "canary-yaml") {
		t.Error("the audit log holds the YAML dashboard's content")
	}
	if waiting := r.approvals(t); len(waiting) != 0 {
		t.Errorf("a call on a YAML dashboard waits: %+v", waiting)
	}

	// The control: the stored dashboard without a YAML twin reads.
	before := len(r.lovelaceSent("lovelace/config"))
	if text, isError := r.callToolWith(t, accessToken, "dashboard_get", map[string]any{"url_path": "airlock-energy"}); isError {
		t.Errorf("control: dashboard_get on a stored dashboard: %s", text)
	}
	if got := r.lovelaceSent("lovelace/config"); len(got) == before {
		t.Error("control: the stored dashboard was not read")
	}
}
