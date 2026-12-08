// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

const (
	sambaUpdate = "update.core_samba_update"
	coreUpdate  = "update.home_assistant_core_update"
)

// installsSent are the update.install services the stand-in received, as
// sent.
func installsSent(home *provisiontest.Home) []json.RawMessage {
	home.Mu.Lock()
	defer home.Mu.Unlock()
	var out []json.RawMessage
	for i, s := range home.Services {
		if s == "update.install" {
			out = append(out, home.ServiceCalls[i])
		}
	}
	return out
}

// approvedInstall calls update_install on the entity, approves the one
// call that waits and calls again: what the client is told, and what the
// owner was asked.
func approvedInstall(t *testing.T, r *running, accessToken, entity string) (text string, isError bool, waiting waitingCall) {
	t.Helper()
	args := map[string]any{"entity_id": entity}
	if text, _ := r.callToolWith(t, accessToken, "update_install", args); !strings.Contains(text, "NOT RUN YET") {
		t.Fatalf("%s: the first call did not wait: %s", entity, text)
	}
	all := r.approvals(t)
	if len(all) != 1 || !all[0].System {
		t.Fatalf("%s: waiting %+v", entity, all)
	}
	if len(installsSent(r.home)) != 0 {
		t.Fatalf("%s: an install reached Home Assistant before the approval", entity)
	}
	r.decide(t, all[0].ID, true)
	text, isError = r.callToolWith(t, accessToken, "update_install", args)
	return text, isError, all[0]
}

// On the server as main builds it, an App's update waits for the owner,
// who is asked in the server's words with the versions Home Assistant
// gave, and once approved sends update.install aimed at the entity alone
// with {backup: true}: no version (ADR 0019, decision 9).
func TestServedInstallWaitsForTheOwnerAndSendsNoVersion(t *testing.T) {
	t.Parallel()
	r := startAppServer(t)
	r.setRules(t, askForUpdates)
	accessToken := r.authorize(t, rules.ProfileLocal)

	text, isError, waiting := approvedInstall(t, r, accessToken, sambaUpdate)
	if isError || !strings.Contains(text, `"entity_id":"`+sambaUpdate+`"`) {
		t.Fatalf("after the approval: %s", text)
	}
	want := phrase.Sentence{Form: phrase.UpdateApp, Object: "core_samba", From: "12.3.0", To: "12.4.0"}
	if waiting.Summary != want.In(phrase.English) || !strings.Contains(string(waiting.Entities), `"id":"`+sambaUpdate+`"`) {
		t.Fatalf("the owner was asked %q about %s", waiting.Summary, waiting.Entities)
	}
	sent := installsSent(r.home)
	if len(sent) != 1 {
		t.Fatalf("Home Assistant received %d installs", len(sent))
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(sent[0], &got); err != nil {
		t.Fatal(err)
	}
	delete(got, "id")
	delete(got, "type")
	if len(got) != 4 || string(got["target"]) != `{"entity_id":["`+sambaUpdate+`"]}` || string(got["service_data"]) != `{"backup":true}` {
		t.Fatalf("Home Assistant received %s", sent[0])
	}
}

// G9 and decision 7: on the server as main builds it, no install reaches
// ha-airlock's own App, an entity without an update available, or any
// entity without a rule that asks; nothing waits and nothing reaches Home
// Assistant. The control is the test above, where the same server and rule
// let Samba's update through.
func TestServedInstallRefusesTheOwnAppNoUpdateAndNoRule(t *testing.T) {
	t.Parallel()
	r := startAppServer(t)
	r.home.Mu.Lock()
	r.home.Hassio.Apps[0].Latest = "0.63.0"
	r.home.Mu.Unlock()
	r.setRules(t, askForUpdates)
	accessToken := r.authorize(t, rules.ProfileLocal)
	own := provisiontest.App{Slug: provisiontest.AppSlug}.UpdateEntity()
	for entity, want := range map[string]string{own: "own_app", coreUpdate: "", "update.nowhere": "unresolved"} {
		text, isError := r.callToolWith(t, accessToken, "update_install", map[string]any{"entity_id": entity})
		decision, _, _ := r.lastRecord(t, "update_install")
		if !isError || len(r.approvals(t)) != 0 || (want != "" && decision != want) {
			t.Errorf("%s: isError %t, decision %q, waiting %d: %s", entity, isError, decision, len(r.approvals(t)), text)
		}
	}
	r.setRules(t, readEverything, askForApps)
	text, isError := r.callToolWith(t, accessToken, "update_install", map[string]any{"entity_id": sambaUpdate})
	if decision, _, _ := r.lastRecord(t, "update_install"); !isError || decision != "deny" || len(r.approvals(t)) != 0 {
		t.Errorf("without a rule for updates: isError %t, decision %q: %s", isError, decision, text)
	}
	if sent := installsSent(r.home); len(sent) != 0 {
		t.Errorf("Home Assistant received %d installs", len(sent))
	}
}

// An approval is bound to the versions it named: a newer version published
// while the call waited is asked for again, and the approved call does not
// run it. The control is the first test, where the versions held.
func TestServedInstallOfANewerVersionIsAskedAgain(t *testing.T) {
	t.Parallel()
	r := startAppServer(t)
	r.setRules(t, askForUpdates)
	accessToken := r.authorize(t, rules.ProfileLocal)
	args := map[string]any{"entity_id": sambaUpdate}
	r.callToolWith(t, accessToken, "update_install", args)
	waiting := r.approvals(t)
	if len(waiting) != 1 {
		t.Fatalf("waiting %+v", waiting)
	}
	r.decide(t, waiting[0].ID, true)
	r.home.Mu.Lock()
	r.home.Hassio.Apps[1].Latest = "12.5.0"
	r.home.Mu.Unlock()
	text, _ := r.callToolWith(t, accessToken, "update_install", args)
	again := r.approvals(t)
	if !strings.Contains(text, "NOT RUN YET") || len(again) != 1 ||
		again[0].Summary != (phrase.Sentence{Form: phrase.UpdateApp, Object: "core_samba", From: "12.3.0", To: "12.5.0"}).In(phrase.English) {
		t.Fatalf("after a newer version: %s; waiting %+v", text, again)
	}
	if sent := installsSent(r.home); len(sent) != 0 {
		t.Fatalf("Home Assistant received %d installs", len(sent))
	}
}

// G11 for Core: an approved update of Core, which closes the connection
// without an answer when it stops (ADR 0019, M3), is recorded as an
// outcome unknown and the client told it may have run.
func TestServedCoreInstallWhoseAnswerIsLostIsUnknown(t *testing.T) {
	t.Parallel()
	r := startAppServer(t)
	r.home.Mu.Lock()
	r.home.Hassio.CoreVersion = "2026.11.0"
	r.home.CoreFail = map[string]string{"update.install": provisiontest.NoAnswer}
	r.home.Mu.Unlock()
	r.setRules(t, askForUpdates)
	accessToken := r.authorize(t, rules.ProfileLocal)

	text, isError, waiting := approvedInstall(t, r, accessToken, coreUpdate)
	if !isError || !strings.Contains(text, "did not answer") {
		t.Fatalf("isError %t: %s", isError, text)
	}
	if want := (phrase.Sentence{Form: phrase.UpdateCore, From: "2026.11.0", To: "2026.12.0"}).In(phrase.English); waiting.Summary != want {
		t.Fatalf("the owner was asked %q, want %q", waiting.Summary, want)
	}
	if len(installsSent(r.home)) != 1 {
		t.Fatal("Home Assistant did not receive the one install")
	}
	found := false
	for line := range strings.Lines(r.auditText(t)) {
		if strings.Contains(line, `"tool":"update_install"`) && strings.Contains(line, `"event":"outcome_unknown"`) {
			found = true
		}
	}
	if !found {
		t.Fatal("no outcome_unknown recorded")
	}
}
