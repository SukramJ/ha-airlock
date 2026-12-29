// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// coveredKinds are the kinds of configuration a work session covers the tools
// of, eachTime the classes above reading of which it covers none, with the
// reason (ADR 0057, decisions 4 and 5).
var (
	coveredKinds = []catalog.Kind{
		catalog.KindHelper, catalog.KindArea, catalog.KindLabel, catalog.KindEntity, catalog.KindDashboard,
		catalog.KindScene, catalog.KindScript, catalog.KindAutomation,
	}
	coveredClasses = []rules.Class{rules.Control, rules.SystemBackup, rules.SystemApp}
	eachTime       = map[rules.Class]string{
		rules.SystemUpdate:  "it cannot be taken back and runs code nobody here has read",
		rules.SystemRestart: "it stops every automation and takes the page away",
	}
	// uncovered are the domains whose control waits each time: what is
	// guarded, and what acts on other entities than the one it names.
	uncovered = []string{"alarm_control_panel", "automation", "lock", "scene", "script"}
)

// covered are the tools a work session covers, each by name: a new tool of a
// covered kind has to be decided on. The control tools are covered by their
// domain, all but the uncovered.
var covered = []string{
	"area_create", "area_update", "label_create", "label_update", "entity_update",
	"dashboard_create", "dashboard_update", "dashboard_save", "dashboard_delete",
	"scene_create", "scene_update", "scene_delete", "script_create", "script_update", "script_delete",
	"automation_create", "automation_update", "automation_delete",
	"backup_create", "app_start", "app_stop", "app_restart",
}

func TestEveryToolStatesWhetherAWorkSessionCoversIt(t *testing.T) {
	t.Parallel()
	want := slices.Clone(covered)
	for _, domain := range []string{
		"input_boolean", "input_number", "input_text", "input_select", "input_datetime", "input_button", "counter", "timer",
	} {
		want = append(want, domain+"_create", domain+"_update", domain+"_delete")
	}
	var got []string
	for _, tool := range catalog.All() {
		if tool.Tier == catalog.R1 {
			named := slices.ContainsFunc(uncovered, func(domain string) bool { return strings.HasPrefix(tool.Name, domain+"_") })
			if tool.InSession == named {
				t.Errorf("%s: covered = %t", tool.Name, tool.InSession)
			}
			continue
		}
		if tool.InSession {
			got = append(got, tool.Name)
		}
		if tool.Tier == catalog.R0 || tool.Tier == catalog.R4 {
			if tool.InSession {
				t.Errorf("%s only reads and waits for nobody", tool.Name)
			}
			continue
		}
		reason := eachTime[tool.Class]
		if is := slices.Contains(coveredKinds, tool.Kind) || slices.Contains(coveredClasses, tool.Class); is == (reason != "") {
			t.Errorf("%s: nothing says whether a session covers %s", tool.Name, tool.Class)
		}
		if tool.InSession && reason != "" {
			t.Errorf("%s is covered, but %s", tool.Name, reason)
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("covered are\n%v, want\n%v", got, want)
	}
}
