// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"strings"
	"testing"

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
