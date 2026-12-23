// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// The list of integrations leaves rebuilt, on the server as main builds
// it: for a local client a title that is a position is replaced, a
// failure's text loses its URL's query as the log's line does, and neither
// the placeholders nor a key Core adds later is passed on. A remote client
// is given neither title nor text, but the state and the reason's key. The
// control: the plain title and the text's own words for the local client.
func TestServedConfigEntriesLeaveRebuilt(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	entry := func(domain, title, reason string) string {
		return `{"created_at":1.5,"entry_id":"` + domain + `1","domain":"` + domain + `","modified_at":2.5,"title":"` + title +
			`","source":"user","state":"setup_retry","supports_options":true,"supports_remove_device":false,"supports_unload":true,` +
			`"supports_reconfigure":false,"supported_subentry_types":{},"pref_disable_new_entities":false,"pref_disable_polling":false,` +
			`"disabled_by":null,"reason":` + reason + `,"error_reason_translation_domain":"` + domain + `","error_reason_translation_key":"cannot_connect",` +
			`"error_reason_translation_placeholders":{"host":"placeholder-value"},"num_subentries":0,"later":"later-value"}`
	}
	r.put(map[string]string{"config_entries/get": "[" +
		entry("buienradar", "52.0907,5.1214", `"Cannot connect to host for url https://api.example.org/data?lat=52.09&appid=0123456789"`) + "," +
		entry("mqtt", "Kitchen broker", "null") + "," +
		strings.Replace(entry("custom", "Custom", "null"), `"cannot_connect"`, `"no answer of the Lab's host"`, 1) + "]"})
	r.setRules(t, readEverything, readEverythingRemote,
		rule("diagnose-remote", `{"profile":"remote"}`, everything, "diagnose", "allow"))

	for _, profile := range []string{rules.ProfileLocal, rules.ProfileRemote} {
		text, isError := r.callToolWith(t, r.authorize(t, profile), "config_entries_list", map[string]any{})
		if isError || !strings.Contains(text, "cannot_connect") || !strings.Contains(text, "setup_retry") {
			t.Fatalf("%s: isError %t: %s", profile, isError, text)
		}
		for _, not := range []string{"52.09", "0123456789", "placeholder-value", "later", "Lab's host"} {
			if strings.Contains(text, not) {
				t.Errorf("%s: %q leaves: %s", profile, not, text)
			}
		}
		for _, local := range []string{"Kitchen broker", "Cannot connect to host"} {
			if strings.Contains(text, local) != (profile == rules.ProfileLocal) {
				t.Errorf("%s: %q: %s", profile, local, text)
			}
		}
	}
}
