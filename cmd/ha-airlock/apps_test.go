// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

const (
	readTheKitchen = `{"id":"kitchen","name":"Kitchen","enabled":true,"clients":{},"subject":{"entities":["light.kitchen"]},` +
		`"except":{},"classes":["read"],"effect":"allow"}`
	readAllButTheKitchen = `{"id":"all-but","name":"All but","enabled":true,"clients":{},"subject":{"all":true},` +
		`"except":{"entities":["light.kitchen"]},"classes":["read"],"effect":"allow"}`
	hideSambaUpdate = `{"id":"hide-samba","name":"Hide","enabled":true,"clients":{},"subject":{"entities":["update.core_samba_update"]},` +
		`"except":{},"classes":["read"],"effect":"deny"}`
)

// startAppServer starts the server as main builds it, beside Apps: its
// own, and Samba with an update and its running sensor enabled.
func startAppServer(t *testing.T) *running {
	t.Helper()
	r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, nil)
	running := true
	r.home.Mu.Lock()
	r.home.Hassio = &provisiontest.Hassio{CoreVersion: "2026.12.0", CoreLatest: "2026.12.0", Apps: []provisiontest.App{
		{Slug: provisiontest.AppSlug, Name: "ha-airlock", Repository: "ha-airlock", Version: "0.62.0", Latest: "0.62.0", ReleaseNotes: "own"},
		{
			Slug: "core_samba", Name: "Samba share", Repository: "Official apps", Version: "12.3.0", Latest: "12.4.0",
			Running: &running, ReleaseNotes: "## 12.4.0 - fixes",
		},
	}}
	r.home.Mu.Unlock()
	return r
}

// On the server as main builds it, app_list holds the Apps only where a
// rule over all opens reads and nothing is left out, never ha-airlock's
// own; update_list and
// update_release_notes are decided over the update entity, and an entity
// the rules hide reads like one Home Assistant does not hold.
func TestServedAppReadsHoldNotTheOwnAppAndFollowTheRules(t *testing.T) {
	t.Parallel()
	r := startAppServer(t)
	r.setRules(t, readEverything)
	accessToken := r.authorize(t, rules.ProfileLocal)

	text, isError := r.callToolWith(t, accessToken, "app_list", map[string]any{})
	if isError || !strings.Contains(text, `"slug":"core_samba"`) || !strings.Contains(text, `"running":true`) ||
		!strings.Contains(text, `"update_entity":"update.core_samba_update"`) || strings.Contains(text, provisiontest.AppSlug) {
		t.Fatalf("app_list: %s", text)
	}
	text, isError = r.callToolWith(t, accessToken, "update_list", map[string]any{})
	if isError || !strings.Contains(text, `"app":"core_samba","entity_id":"update.core_samba_update"`) ||
		!strings.Contains(text, `"update_available":true`) || !strings.Contains(text, `"of":"core"`) {
		t.Fatalf("update_list: %s", text)
	}
	text, isError = r.callToolWith(t, accessToken, "update_release_notes", map[string]any{"entity_id": "update.core_samba_update"})
	if isError || !strings.Contains(text, `"release_notes":"## 12.4.0 - fixes"`) {
		t.Fatalf("update_release_notes: %s", text)
	}
	text, isError = r.callToolWith(t, accessToken, "update_release_notes", map[string]any{"entity_id": "update.home_assistant_core_update"})
	if isError || !strings.Contains(text, `"error":"not_supported"`) {
		t.Fatalf("update_release_notes of Core: %s", text)
	}

	r.setRules(t, readEverything, hideSambaUpdate)
	text, _ = r.callToolWith(t, accessToken, "update_list", map[string]any{})
	if strings.Contains(text, "update.core_samba_update") || !strings.Contains(text, `"of":"core"`) {
		t.Errorf("update_list with the Samba update hidden: %s", text)
	}
	hidden, _ := r.callToolWith(t, accessToken, "update_release_notes", map[string]any{"entity_id": "update.core_samba_update"})
	absent, _ := r.callToolWith(t, accessToken, "update_release_notes", map[string]any{"entity_id": "update.nowhere"})
	if !strings.Contains(hidden, `"missing":["update.core_samba_update"]`) || strings.Contains(hidden, "12.4.0") ||
		strings.Replace(absent, "update.nowhere", "update.core_samba_update", 1) != hidden {
		t.Errorf("a hidden update reads unlike one Home Assistant does not hold:\n%s\n%s", hidden, absent)
	}
	// Nor does it take another way there: an entity the rules hide, like one
	// that does not exist, is answered without Home Assistant being asked for
	// its notes, which it fetches from outside for an entity it holds.
	sent := func(id string) []string {
		r.home.Mu.Lock()
		before := len(r.home.CoreCommands)
		r.home.Mu.Unlock()
		r.callToolWith(t, accessToken, "update_release_notes", map[string]any{"entity_id": id})
		r.home.Mu.Lock()
		defer r.home.Mu.Unlock()
		return slices.Clone(r.home.CoreCommands[before:])
	}
	if hides, holds := sent("update.core_samba_update"), sent("update.nowhere"); slices.Contains(hides, "update/release_notes") || !slices.Equal(hides, holds) {
		t.Errorf("sent for a hidden update %v, for none %v", hides, holds)
	}
	if shows := sent("update.home_assistant_core_update"); !slices.Contains(shows, "update/release_notes") {
		t.Errorf("sent for an update the rules show %v", shows)
	}
	if decision, _, _ := r.lastRecord(t, "update_release_notes"); decision != "allow" {
		t.Errorf("recorded %s for an update the rules show", decision)
	}

	// An App's item names its update entity and its running sensor: where
	// a rule hides one, or a rule over all leaves something out, no App
	// is listed.
	text, isError = r.callToolWith(t, accessToken, "app_list", map[string]any{})
	if isError || !strings.Contains(text, `"apps":[]`) {
		t.Errorf("app_list with the Samba update hidden: %s", text)
	}
	r.setRules(t, readAllButTheKitchen)
	text, isError = r.callToolWith(t, accessToken, "app_list", map[string]any{})
	if isError || !strings.Contains(text, `"apps":[]`) {
		t.Errorf("app_list under a rule over all with an exception: %s", text)
	}

	r.setRules(t, readTheKitchen)
	text, isError = r.callToolWith(t, accessToken, "app_list", map[string]any{})
	if isError || !strings.Contains(text, `"apps":[]`) {
		t.Errorf("app_list under a rule over one entity: %s", text)
	}
	if decision, deciding, _ := r.lastRecord(t, "app_list"); decision != "filtered" || len(deciding) != 0 {
		t.Errorf("app_list recorded %s by %v, want the Apps left out by no rule", decision, deciding)
	}
}

// appServices are the services of the domain hassio the stand-in
// received, as sent.
func appServices(home *provisiontest.Home) []json.RawMessage {
	home.Mu.Lock()
	defer home.Mu.Unlock()
	var out []json.RawMessage
	for i, s := range home.Services {
		if strings.HasPrefix(s, "hassio.") {
			out = append(out, home.ServiceCalls[i])
		}
	}
	return out
}

// On the server as main builds it, each App action waits for the owner
// under a rule that asks, names the App by its slug and the name Home
// Assistant shows, and once approved sends its one service with the data
// {app: slug} and nothing else.
func TestServedAppActionsWaitForTheOwnerAndSendTheSlugAlone(t *testing.T) {
	t.Parallel()
	r := startAppServer(t)
	r.setRules(t, askForApps)
	accessToken := r.authorize(t, rules.ProfileLocal)

	for i, c := range []struct {
		tool string
		form phrase.Form
	}{{"app_start", phrase.StartApp}, {"app_stop", phrase.StopApp}, {"app_restart", phrase.RestartApp}} {
		args := map[string]any{"app": "core_samba"}
		if text, _ := r.callToolWith(t, accessToken, c.tool, args); !strings.Contains(text, "NOT RUN YET") {
			t.Fatalf("%s: the first call did not wait: %s", c.tool, text)
		}
		waiting := r.approvals(t)
		if len(waiting) != 1 || !waiting[0].System ||
			waiting[0].Summary != (phrase.Sentence{Form: c.form, Object: "core_samba"}).In(phrase.English) ||
			!strings.Contains(string(waiting[0].Entities), `{"id":"core_samba","name":"Samba share","kind":"app","state":"","known":false}`) {
			t.Fatalf("%s: waiting %+v, entities %s", c.tool, waiting, waiting[0].Entities)
		}
		if len(appServices(r.home)) != i {
			t.Fatalf("%s: a service reached Home Assistant before the approval", c.tool)
		}
		r.decide(t, waiting[0].ID, true)
		text, isError := r.callToolWith(t, accessToken, c.tool, args)
		if isError || !strings.Contains(text, `"app":"core_samba"`) {
			t.Fatalf("%s after the approval: %s", c.tool, text)
		}
		sent := appServices(r.home)
		if len(sent) != i+1 {
			t.Fatalf("%s: Home Assistant received %d App services", c.tool, len(sent))
		}
		var got map[string]json.RawMessage
		if err := json.Unmarshal(sent[i], &got); err != nil {
			t.Fatal(err)
		}
		delete(got, "id")
		delete(got, "type")
		if len(got) != 3 || string(got["domain"]) != `"hassio"` || string(got["service"]) != `"`+c.tool+`"` ||
			string(got["service_data"]) != `{"app":"core_samba"}` {
			t.Fatalf("%s: Home Assistant received %s", c.tool, sent[i])
		}
	}
}

// No App action reaches the own App, named by its slug or as self, an App
// Home Assistant does not hold, or any App without a rule that asks:
// nothing waits and no service reaches Home Assistant. The control is the
// test above, where the same server and rule let Samba through.
func TestServedAppActionsRefuseTheOwnAppAnUnknownAppAndNoRule(t *testing.T) {
	t.Parallel()
	r := startAppServer(t)
	r.setRules(t, askForApps)
	accessToken := r.authorize(t, rules.ProfileLocal)
	for slug, want := range map[string]string{
		provisiontest.AppSlug: "own_app", strings.ToUpper(provisiontest.AppSlug): "own_app", "nowhere": "unresolved",
		"self": "", // refused by its shape, before the rules
	} {
		text, isError := r.callToolWith(t, accessToken, "app_stop", map[string]any{"app": slug})
		decision, _, _ := r.lastRecord(t, "app_stop")
		if !isError || len(r.approvals(t)) != 0 || (want != "" && decision != want) {
			t.Errorf("%s: isError %t, decision %q, waiting %d: %s", slug, isError, decision, len(r.approvals(t)), text)
		}
	}
	r.setRules(t, readEverything, askForBackups)
	text, isError := r.callToolWith(t, accessToken, "app_stop", map[string]any{"app": "core_samba"})
	if decision, _, _ := r.lastRecord(t, "app_stop"); !isError || decision != "deny" || len(r.approvals(t)) != 0 {
		t.Errorf("without a rule for Apps: isError %t, decision %q: %s", isError, decision, text)
	}
	if sent := appServices(r.home); len(sent) != 0 {
		t.Errorf("Home Assistant received %d App services", len(sent))
	}
}
