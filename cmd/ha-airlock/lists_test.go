// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"net/http"
	"strings"
	"testing"
)

// The server as main builds it filters a list by the owner's rules: an
// entity in an area a rule denies is not in entities_list, and the audit
// record counts it. The control is the same call with that rule disabled.
func TestServedListLeavesOutWhatARuleDenies(t *testing.T) {
	t.Parallel()
	kitchen := `{"entity_id":"light.kitchen","area_id":"kitchen","labels":[],"platform":"hue","name":null,"original_name":"Kitchen"}`
	cellar := `{"entity_id":"light.cellar","area_id":"cellar","labels":[],"platform":"hue","name":null,"original_name":"Cellar"}`
	results := map[string]string{
		"config/entity_registry/list":        `[` + cellar + `,` + kitchen + `]`,
		"config/entity_registry/get_entries": `{"light.cellar":` + cellar + `,"light.kitchen":` + kitchen + `}`,
		"config/area_registry/list":          `[{"area_id":"kitchen","name":"Kitchen","labels":[]},{"area_id":"cellar","name":"Cellar","labels":[]}]`,
	}
	hideCellar := func(enabled string) string {
		return `{"id":"hide-cellar","name":"Hide the cellar","enabled":` + enabled + `,"clients":{},"subject":{"areas":["cellar"]},` +
			`"except":{},"classes":["read"],"effect":"deny"}`
	}
	for name, c := range map[string]struct {
		enabled string
		listed  bool
	}{
		"rule enabled":  {"true", false},
		"rule disabled": {"false", true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startRegistryServer(t, []string{hideCellar(c.enabled)}, results, nil)
			accessToken := r.authorize(t, "local")

			text, isError := r.callTool(t, accessToken, "entities_list")

			if isError || !strings.Contains(text, "light.kitchen") || strings.Contains(text, "light.cellar") != c.listed {
				t.Fatalf("isError = %t, light.cellar listed: want %t: %s", isError, c.listed, text)
			}
			if audited := r.auditText(t); strings.Contains(audited, `"omitted":1`) == c.listed {
				t.Fatalf("the audit log counts the omission: want %t:\n%s", !c.listed, audited)
			}
			served := r.apiRequest(t, http.MethodGet, "/api/v1/audit", "admin-user-id", "system-admin", r.pageToken(t))
			if strings.Contains(served.body, `"omitted":1`) == c.listed {
				t.Fatalf("the page's API counts the omission: want %t:\n%s", !c.listed, served.body)
			}
		})
	}
}

// The server as main builds it refuses a list when no rule allows the
// caller to read: the rule set holds only a denial, the call is refused,
// recorded as deny, and no registry is read. The control is the same call
// with a rule that allows reading.
func TestServedListIsRefusedWithoutARuleAllowingRead(t *testing.T) {
	t.Parallel()
	const hideCellar = `{"id":"hide-cellar","name":"Hide the cellar","enabled":true,"clients":{},"subject":{"areas":["cellar"]},` +
		`"except":{},"classes":["read"],"effect":"deny"}`
	for name, c := range map[string]struct {
		set     []string
		refused bool
	}{
		"only a denial":       {[]string{hideCellar}, true},
		"an allow and denial": {[]string{readEverything, hideCellar}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.home.Mu.Lock()
			r.home.CoreResults["config/entity_registry/list"] = `[]`
			r.home.Mu.Unlock()
			r.setRules(t, c.set...)
			accessToken := r.authorize(t, "local")

			text, isError := r.callTool(t, accessToken, "entities_list")

			if isError != c.refused || strings.Contains(text, "the owner's rules do not allow this call") != c.refused {
				t.Fatalf("isError = %t, want %t: %s", isError, c.refused, text)
			}
			if audited := r.auditText(t); strings.Contains(audited, `"decision":"deny"`) != c.refused {
				t.Fatalf("the audit log records a denial: want %t:\n%s", c.refused, audited)
			}
			if read := len(r.sentCore("config/entity_registry/list")) > 0; read == c.refused {
				t.Fatalf("the entity registry was read: %t, want %t", read, !c.refused)
			}
		})
	}
}
