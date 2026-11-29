// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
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
		})
	}
}
