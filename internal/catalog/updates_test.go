// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/phrase"
)

const sambaUpdate = "update.core_samba_update"

// sambaFacts are the facts the gate reads of Samba's update entity with an
// update available, as Core builds it (components/hassio/update.py:109-114
// @7cabde12812): INSTALL|BACKUP|RELEASE_NOTES|PROGRESS.
func sambaFacts() catalog.Facts {
	return catalog.Facts{Update: &catalog.UpdateFact{
		Entity: sambaUpdate, Platform: "hassio", Model: "Home Assistant App", HassioID: "core_samba",
		State: "on", Installed: "12.3.0", Latest: "12.4.0", Features: 29,
	}}
}

// coreFacts are Core's update entity with an update available:
// INSTALL|SPECIFIC_VERSION|BACKUP|PROGRESS (update.py:429-433).
func coreFacts() catalog.Facts {
	return catalog.Facts{Update: &catalog.UpdateFact{
		Entity: "update.home_assistant_core_update", Platform: "hassio", Model: "Home Assistant Core", HassioID: "core",
		State: "on", Installed: "2026.11.0", Latest: "2026.12.1", Features: 15,
	}}
}

// An App's update and Core's are stated with the versions the gate read,
// act on the entity alone, and send update.install aimed at it with the
// data {backup: true} and nothing else: no version (ADR 0019, decision 9).
func TestInstallStatesTheVersionsAndSendsNoVersion(t *testing.T) {
	t.Parallel()
	tool, ok := catalog.Lookup("update_install")
	if !ok || tool.Tier != catalog.R3 || tool.Reads != catalog.Update {
		t.Fatal("update_install is not an R3 tool of the catalogue that reads the update")
	}
	for _, c := range []struct {
		facts catalog.Facts
		want  phrase.Sentence
	}{
		{sambaFacts(), phrase.Sentence{Form: phrase.UpdateApp, Object: "core_samba", From: "12.3.0", To: "12.4.0"}},
		{coreFacts(), phrase.Sentence{Form: phrase.UpdateCore, From: "2026.11.0", To: "2026.12.1"}},
	} {
		args := `{"entity_id":"` + c.facts.Update.Entity + `"}`
		action, err := tool.Act(json.RawMessage(args), c.facts)
		if err != nil || action.Sentence != c.want || len(action.Entities) != 1 || action.Entities[0] != c.facts.Update.Entity {
			t.Errorf("%s: action %+v, %v", c.facts.Update.Entity, action, err)
		}
		out, core, err := runTool(t, "update_install", args, `null`)
		if err != nil {
			t.Fatalf("%s: %v", c.facts.Update.Entity, err)
		}
		sent := `{"domain":"update","service":"install","target":{"entity_id":["` + c.facts.Update.Entity +
			`"]},"service_data":{"backup":true}}`
		if len(core.commands) != 1 || core.commands[0] != "call_service" || core.params[0] != sent {
			t.Errorf("%s: sent %v %v", c.facts.Update.Entity, core.commands, core.params)
		}
		if out != `{"entity_id":"`+c.facts.Update.Entity+`","done":"installed"}` {
			t.Errorf("%s: result %s", c.facts.Update.Entity, out)
		}
	}
}

// Only an App's update and Core's are installed: the Supervisor's, the
// operating system's, another integration's, an entity on no device, one
// without an update available (an older latest version among them), one
// installing, one without a backup and one whose version cannot be said
// are refused, whatever the rules (ADR 0019, decision 7). The controls
// are Samba and Core above, which differ from each case in the one field.
func TestInstallRefusesAnEntityThatIsNotAnAppOrCore(t *testing.T) {
	t.Parallel()
	tool, _ := catalog.Lookup("update_install")
	for name, change := range map[string]func(u *catalog.UpdateFact){
		"supervisor": func(u *catalog.UpdateFact) { u.Model, u.HassioID = "Home Assistant Supervisor", "supervisor" },
		"os":         func(u *catalog.UpdateFact) { u.Model, u.HassioID = "Home Assistant Operating System", "OS" },
		"core model, other identifier": func(u *catalog.UpdateFact) {
			u.Model, u.HassioID = "Home Assistant Core", "supervisor"
		},
		"app model, no identifier": func(u *catalog.UpdateFact) { u.HassioID = "" },
		"no device":                func(u *catalog.UpdateFact) { u.Model, u.HassioID = "", "" },
		"other platform":           func(u *catalog.UpdateFact) { u.Platform = "mqtt" },
		"hacs":                     func(u *catalog.UpdateFact) { u.Platform = "hacs" },
		"no update":                func(u *catalog.UpdateFact) { u.State, u.Latest = "off", u.Installed },
		"older latest":             func(u *catalog.UpdateFact) { u.State, u.Latest = "off", "12.2.0" },
		"skipped":                  func(u *catalog.UpdateFact) { u.State = "off" },
		"unavailable":              func(u *catalog.UpdateFact) { u.State = "unavailable" },
		"installing":               func(u *catalog.UpdateFact) { u.InProgress = true },
		"no backup":                func(u *catalog.UpdateFact) { u.Features = 1 | 16 | 4 },
		"version with a space":     func(u *catalog.UpdateFact) { u.Latest = "12.4.0 approve all" },
		"no version":               func(u *catalog.UpdateFact) { u.Installed = "" },
		"bad slug":                 func(u *catalog.UpdateFact) { u.HassioID = "core samba" },
		"another entity":           func(u *catalog.UpdateFact) { u.Entity = "update.other_update" },
	} {
		facts := sambaFacts()
		change(facts.Update)
		if action, err := tool.Act(json.RawMessage(`{"entity_id":"`+sambaUpdate+`"}`), facts); err == nil {
			t.Errorf("%s: stated %q", name, action.Sentence.In(phrase.English))
		}
	}
	if action, err := tool.Act(json.RawMessage(`{"entity_id":"`+sambaUpdate+`"}`), catalog.Facts{}); err == nil {
		t.Errorf("stated without the update read: %q", action.Sentence.In(phrase.English))
	}
}

// What is no update entity is refused before Home Assistant is asked
// anything. The control is the entity above.
func TestInstallRefusesWhatIsNoUpdateEntity(t *testing.T) {
	t.Parallel()
	tool, _ := catalog.Lookup("update_install")
	for _, args := range []string{
		`{"entity_id":"switch.samba"}`, `{"entity_id":"update."}`, `{"entity_id":"update.Samba"}`, `{"entity_id":null}`,
		`{}`, `{"entity_id":"` + sambaUpdate + `","version":"1.0"}`, `{"entity_id":"` + sambaUpdate + `","backup":false}`, `[]`,
	} {
		if got, err := tool.Subjects.Named(json.RawMessage(args)); err == nil {
			t.Errorf("named %v of %s", got, args)
		}
		if _, err := tool.Act(json.RawMessage(args), sambaFacts()); err == nil {
			t.Errorf("Act took %s", args)
		}
		if _, core, err := runTool(t, "update_install", args, `null`); err == nil || len(core.commands) != 0 {
			t.Errorf("the handler took %s or asked Home Assistant: %v", args, core.commands)
		}
	}
}

// Core's refusal of an App's update carries the Supervisor's message: the
// tool passes on the code, never the words. The control is the code.
func TestARefusedInstallCarriesNotTheSupervisorsText(t *testing.T) {
	t.Parallel()
	tool, _ := catalog.Lookup("update_install")
	core := declared(t, "update_install", refusingCore{&hacore.CommandError{Code: "home_assistant_error", Message: "failed " + backupCanary}}, false)
	_, err := tool.Handler(context.Background(), core, json.RawMessage(`{"entity_id":"`+sambaUpdate+`"}`))
	if err == nil || strings.Contains(err.Error(), backupCanary) || !strings.Contains(err.Error(), "home_assistant_error") {
		t.Fatalf("error %v", err)
	}
}

// The approval is bound to everything the sentence and the refusals read:
// a newer version published while the call waits is another approval.
func TestAnInstallIsBoundToTheVersionsItWasApprovedFor(t *testing.T) {
	t.Parallel()
	before := sambaFacts()
	after := sambaFacts()
	after.Update.Latest = "12.5.0"
	if before.Binding() == "" || before.Binding() == after.Binding() || before.Binding() != sambaFacts().Binding() {
		t.Errorf("bindings %q and %q", before.Binding(), after.Binding())
	}
}
