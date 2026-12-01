// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"sync/atomic"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Every tool of the catalogue that writes configuration that acts has a
// content check wired in the gate: without one, the gate refuses it, so a
// tool added without its check would be a tool that never runs.
func TestEveryCatalogueToolOfAKindThatActsHasAContentCheck(t *testing.T) {
	t.Parallel()
	acting := 0
	for _, tool := range catalog.All() {
		if !tool.Kind.Acts() {
			continue
		}
		acting++
		if !gate.ContentChecked(tool.Kind) {
			t.Errorf("%s writes configuration of the kind %s, which acts, and has no content check", tool.Name, tool.Kind)
		}
	}
	if acting == 0 {
		t.Fatal("no tool of the catalogue writes configuration that acts")
	}
}

// A tool that writes configuration of a kind that acts, but for which the
// gate has no content check, is refused even where the rules would ask:
// nothing waits for the owner and nothing is written (fail closed).
func TestConfigurationThatActsWithoutAContentCheckIsRefused(t *testing.T) {
	t.Parallel()
	var runs atomic.Int32
	script := probeTool(catalog.R2, &runs)
	script.Name, script.Kind = "automation_probe", catalog.KindAutomation
	script.Class = rules.Configure(string(catalog.KindAutomation))
	script.Subjects = catalog.Subjects{Source: catalog.SourceCreated, Creates: "automation"}
	if gate.ContentChecked(catalog.KindAutomation) {
		t.Fatal("the gate has a check for automations; this test needs a kind that acts without one")
	}
	f := newFixture(t, with(changeRules(), rules.Ask, script.Class), script)

	out := f.call(t, localClient, "automation_probe", `{}`)

	if out.Allowed || out.Waiting || runs.Load() != 0 || len(f.approvals.Pending()) != 0 || len(f.journal.List()) != 0 {
		t.Fatalf("the call was not refused: %+v, %d runs, %d waiting", out, runs.Load(), len(f.approvals.Pending()))
	}
	if r := lastRecord(t, &f); r["decision"] != "content_unchecked" {
		t.Fatalf("the record says %v", r)
	}
}
