// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"fmt"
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
	entry := func(domain, title, reason, placeholders string) string {
		return `{"created_at":1.5,"entry_id":"` + domain + `1","domain":"` + domain + `","modified_at":2.5,"title":"` + title +
			`","source":"user","state":"setup_retry","supports_options":true,"supports_remove_device":false,"supports_unload":true,` +
			`"supports_reconfigure":false,"supported_subentry_types":{},"pref_disable_new_entities":false,"pref_disable_polling":false,` +
			`"disabled_by":null,"reason":` + reason + `,"error_reason_translation_domain":"` + domain + `","error_reason_translation_key":"cannot_connect",` +
			`"error_reason_translation_placeholders":` + placeholders + `,"num_subentries":0,"later":"later-value"}`
	}
	r.put(map[string]string{"config_entries/get": "[" +
		entry("buienradar", "52.0907,5.1214", `"Cannot connect to host for url https://api.example.org/data?lat=52.09&appid=0123456789"`, "null") + "," +
		entry("mqtt", "Kitchen broker", "null", `{"host":"placeholder-value"}`) + "," +
		strings.Replace(entry("custom", "Custom", "null", "null"), `"cannot_connect"`, `"no answer of the Lab's host"`, 1) + "]"})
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

// What Core fills into a translated failure reaches no client: it is part of
// the reason's text there, not only of the key that is left out. A value the
// text does not hold as Core states it, a number a format rounds, cannot be
// placed, so the text goes whole; so does one that is the reason's key where
// that key is itself text. The controls: the message's own words stay around
// a replaced value, and a text without placeholders, or with a key of a
// key's form for its text, stays whole.
func TestServedConfigEntryReasonLosesItsPlaceholders(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	var manyPlaceholders strings.Builder
	for i := range 100 {
		fmt.Fprintf(&manyPlaceholders, `,"p%d":"connection"`, i)
	}
	cases := []struct{ name, reason, key, placeholders, want string }{
		{"value", "No connection to canary-host in time", "no_connection", `{"host":"canary-host"}`, "No connection to [redacted] in time"},
		{"every_occurrence", "Host canary-host: no route to canary-host today", "no_connection", `{"host":"canary-host"}`, "Host [redacted]: no route to [redacted] today"},
		{"value_in_value", "No connection to canary-host-attic in time", "no_connection", `{"name":"canary-host","host":"canary-host-attic"}`, "No connection to [redacted] in time"},
		{"overlapping", "No connection to abcde in time", "no_connection", `{"a":"abc","b":"cde"}`, "No connection to [redacted] in time"},
		{"several_lines", "Failed: canary-one\ncanary-two at last", "no_connection", `{"error":"canary-one\ncanary-two"}`, "Failed: [redacted] at last"},
		{"number", "Failed with status 4711 of the host", "no_connection", `{"status":4711}`, "Failed with status [redacted] of the host"},
		{"rounded", "Used 12.35 GB of the drive", "drive_full", `{"used":12.3456}`, "[redacted]"},
		{"one_unplaced", "No connection to canary-host with 12.35", "no_connection", `{"host":"canary-host","used":12.3456}`, "[redacted]"},
		{"a_list", "No connection to ['canary-host']", "no_connection", `{"hosts":["canary-host"]}`, "[redacted]"},
		{"not_an_object", "No connection to canary-host", "no_connection", `["canary-host"]`, "[redacted]"},
		{"beside_a_quote", "Device Bob's key 'abc-secret' rejected", "rejected", `{"name":"Bob"}`, "Device [redacted]'s key [redacted] rejected"},
		{"in_a_credential", "Login failed password=hunter2hunter2 for bob", "login", `{"field":"password"}`, "[redacted]"},
		{"before_a_mapping", "Error from nas: {'a': [1, 2], 'pin': 1234}", "error", `{"host":"nas"}`, "Error from [redacted]: [redacted]"},
		{"start_of_a_url", "Cannot reach http://nas.local:8080/api/KEYKEYKEY/status", "unreachable", `{"url":"http://nas.local:8080"}`, "Cannot reach [redacted]/[redacted]"},
		{"cut_with_a_url", "Cannot reach http://nas.local:8080/api/KEYKEYKEY", "unreachable", `{"url":"http://nas.local:8080/api/KEYKEYKEY"}`, "[redacted]"},
		{"in_a_position", "No data at 52.37, 4.89 after 3 attempts", "no_data", `{"attempts":3}`, "[redacted]"},
		{"in_the_mark", "Lamp red, key 'abc-secret' lost", "lamp", `{"color":"red"}`, "Lamp [redacted], key [redacted] lost"},
		{"very_long", "No connection to canary-host " + strings.Repeat("b", 20000), "no_connection", `{"host":"canary-host"}`, "[redacted]"},
		{"very_many", "No connection to canary-host", "no_connection", `{"host":"canary-host"` + manyPlaceholders.String() + `}`, "[redacted]"},
		{"text_as_key", "Canary Key 57", "Canary Key 57", `null`, "[redacted]"},
		{"empty_value", "No connection in time", "no_connection", `{"host":""}`, "No connection in time"},
		{"key_as_text", "no_connection", "no_connection", `null`, "no_connection"},
		{"no_placeholders", "No connection in time", "no_connection", `{}`, "No connection in time"},
	}
	entries := make([]string, 0, len(cases))
	for _, c := range cases {
		reason, err := json.Marshal(c.reason)
		if err != nil {
			t.Fatal(err)
		}
		entries = append(entries, fmt.Sprintf(`{"created_at":1.5,"entry_id":%q,"domain":"custom","modified_at":2.5,"title":"Custom",`+
			`"source":"user","state":"setup_retry","disabled_by":null,"reason":%s,"error_reason_translation_domain":"custom",`+
			`"error_reason_translation_key":%q,"error_reason_translation_placeholders":%s,"num_subentries":0}`,
			c.name, reason, c.key, c.placeholders))
	}
	r.put(map[string]string{"config_entries/get": "[" + strings.Join(entries, ",") + "]"})
	r.setRules(t, readEverything)

	text, isError := r.callToolWith(t, r.authorize(t, rules.ProfileLocal), "config_entries_list", map[string]any{})
	var got struct {
		Data struct {
			Entries []struct {
				ID     string `json:"entry_id"`
				Reason string `json:"reason"`
			} `json:"entries"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(text), &got); isError || err != nil || len(got.Data.Entries) != len(cases) {
		t.Fatalf("isError %t, %v, %d entries: %s", isError, err, len(got.Data.Entries), text)
	}
	for i, c := range cases {
		if e := got.Data.Entries[i]; e.ID != c.name || e.Reason != c.want {
			t.Errorf("%s: %s gives %q, want %q", c.name, e.ID, e.Reason, c.want)
		}
	}
}
