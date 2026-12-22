// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"net/http"
	"slices"
	"strings"
	"testing"
)

// The server as main builds it answers the rule editor's names only to an
// administrator with the page's token, reads Home Assistant for them with
// list commands only, and gives no names when a read fails. The control is
// the same request by a caller without the token, which reads nothing.
func TestServedNamesNeedTheGuardAndSendOnlyListCommands(t *testing.T) {
	t.Parallel()
	kitchen := `{"entity_id":"light.kitchen","area_id":"kitchen","labels":["airlock"],"platform":"hue","name":null,"original_name":"Kitchen light"}`
	r := startRegistryServer(t, nil, map[string]string{
		"config/entity_registry/list":        `[` + kitchen + `]`,
		"config/entity_registry/get_entries": `{"light.kitchen":` + kitchen + `}`,
		"config/area_registry/list":          `[` + kitchenArea + `]`,
		"config/floor_registry/list":         `[{"floor_id":"ground","name":"Ground floor","level":0}]`,
		"recorder/list_statistic_ids":        `[{"statistic_id":"tibber:energy_home","name":"Home","source":"tibber"}]`,
	}, nil)
	sent := func() []string {
		r.home.Mu.Lock()
		defer r.home.Mu.Unlock()
		return slices.Clone(r.home.CoreCommands)
	}

	before := len(sent())
	for name, token := range map[string]string{"no token": "", "a wrong token": r.pageToken(t) + "x"} {
		if got := r.apiRequest(t, http.MethodGet, "/api/v1/names?kind=areas", "admin-user-id", "system-admin", token); got.status != http.StatusForbidden {
			t.Errorf("%s: status %d, want 403: %s", name, got.status, got.body)
		}
	}
	if got := r.apiRequest(t, http.MethodGet, "/api/v1/names?kind=areas", "user-id", "system-users", r.pageToken(t)); got.status != http.StatusForbidden {
		t.Errorf("a user who is not an administrator: status %d, want 403", got.status)
	}
	if n := len(sent()); n != before {
		t.Fatalf("a refused request read Home Assistant: %v", sent()[before:])
	}

	for kind, want := range map[string]string{
		"areas":    `{"id":"kitchen","name":"Kitchen","count":1,"known":true}`,
		"floors":   `{"id":"ground","name":"Ground floor","count":0,"known":true}`,
		"entities": `{"id":"light.kitchen","name":"Kitchen light","count":1,"known":true}`,
		// An external statistic is no entity: it counts none (ADR 0044).
		"statistics": `{"id":"tibber:energy_home","name":"Home","count":0,"known":true}`,
		// A source of external statistics is an integration a rule can name,
		// its series counted apart from its entities (ADR 0044).
		"integrations": `{"id":"tibber","count":0,"series":1,"known":true}`,
	} {
		got := r.apiRequest(t, http.MethodGet, "/api/v1/names?kind="+kind, "admin-user-id", "system-admin", r.pageToken(t))
		if got.status != http.StatusOK || !strings.Contains(got.body, want) {
			t.Errorf("%s: status %d: %s; want %s", kind, got.status, got.body, want)
		}
	}
	got := r.apiRequest(t, http.MethodGet, "/api/v1/names?kind=areas&ids=kitchen&ids=gone", "admin-user-id", "system-admin", r.pageToken(t))
	if !strings.Contains(got.body, `{"id":"gone","count":0,"known":false}`) {
		t.Errorf("a value Home Assistant does not know is marked: %s", got.body)
	}
	got = r.apiRequest(t, http.MethodGet, "/api/v1/names?kind=integrations&ids=tibber", "admin-user-id", "system-admin", r.pageToken(t))
	if !strings.Contains(got.body, `{"id":"tibber","count":0,"series":1,"known":true}`) {
		t.Errorf("a source of series only is known: %s", got.body)
	}
	for _, command := range sent()[before:] {
		if !strings.HasSuffix(command, "/list") && !strings.HasSuffix(command, "/list_composite_splits") &&
			command != "get_states" && command != "config/entity_registry/get_entries" && command != "recorder/list_statistic_ids" {
			t.Errorf("the names sent %s, which is not a read", command)
		}
	}

	r.home.Mu.Lock()
	r.home.CoreResults["config/floor_registry/list"] = `{"not":"a list"}`
	r.home.Mu.Unlock()
	failed := r.apiRequest(t, http.MethodGet, "/api/v1/names?kind=floors", "admin-user-id", "system-admin", r.pageToken(t))
	if failed.status != http.StatusBadGateway || strings.Contains(failed.body, `"items"`) {
		t.Errorf("a failed read: status %d: %s; want 502 and no names", failed.status, failed.body)
	}
}

// The server as main builds it answers the rule editor on a Home Assistant
// without the recorder: no external statistic is offered, and one a rule
// names is marked unknown. The control is a list Core answers in a form
// the server cannot read, which is a failure and no empty list.
func TestServedNamesOfStatisticsWithoutTheRecorder(t *testing.T) {
	t.Parallel()
	r := startRegistryServer(t, nil, nil, nil)
	ask := func(query string) page {
		return r.apiRequest(t, http.MethodGet, "/api/v1/names?kind=statistics"+query, "admin-user-id", "system-admin", r.pageToken(t))
	}
	r.home.Mu.Lock()
	delete(r.home.CoreResults, "recorder/list_statistic_ids")
	r.home.Mu.Unlock()
	if got := ask(""); got.status != http.StatusOK || !strings.Contains(got.body, `"items":[]`) {
		t.Errorf("without the recorder: status %d: %s; want 200 and no names", got.status, got.body)
	}
	if got := ask("&ids=m45b:energy"); got.status != http.StatusOK || !strings.Contains(got.body, `{"id":"m45b:energy","count":0,"known":false}`) {
		t.Errorf("a statistic a rule names, without the recorder: status %d: %s; want it marked unknown", got.status, got.body)
	}
	r.home.Mu.Lock()
	r.home.CoreResults["recorder/list_statistic_ids"] = `{"not":"a list"}`
	r.home.Mu.Unlock()
	if got := ask(""); got.status != http.StatusBadGateway || strings.Contains(got.body, `"items"`) {
		t.Errorf("a failed read: status %d: %s; want 502 and no names", got.status, got.body)
	}
}
