// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"slices"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// coveredKinds are the kinds of configuration a work session covers the tools
// of, eachTime the classes above reading of which it covers none, with the
// reason (ADR 0057, decisions 4 and 5).
var (
	coveredKinds = []catalog.Kind{catalog.KindHelper, catalog.KindArea, catalog.KindLabel, catalog.KindEntity, catalog.KindDashboard}
	eachTime     = map[rules.Class]string{
		rules.Configure(string(catalog.KindScene)):      "the gate does not ask for it yet",
		rules.Configure(string(catalog.KindScript)):     "the gate does not ask for it yet",
		rules.Configure(string(catalog.KindAutomation)): "the gate does not ask for it yet",
		rules.Control:       "the gate does not ask for it yet",
		rules.SystemBackup:  "the gate does not ask for it yet",
		rules.SystemApp:     "the gate does not ask for it yet",
		rules.SystemUpdate:  "it cannot be taken back and runs code nobody here has read",
		rules.SystemRestart: "it stops every automation and takes the page away",
	}
)

// covered are the tools a work session covers, each by name: a new tool of a
// covered kind has to be decided on.
var covered = []string{
	"area_create", "area_update", "label_create", "label_update", "entity_update",
	"dashboard_create", "dashboard_update", "dashboard_save", "dashboard_delete",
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
		if configures := slices.Contains(coveredKinds, tool.Kind); configures == (reason != "") {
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
