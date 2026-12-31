// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// A download as Core writes it (components/diagnostics/__init__.py:194-222),
// with a secret in the integration's data, the time zone, a custom
// integration's requirement, the manifest's links and a persistent
// issue's data and placeholders.
const secretDownload = `{
 "home_assistant":{"installation_type":"Home Assistant OS","version":"2026.12.0","dev":false,"hassio":true,
  "virtualenv":false,"python_version":"3.14.0","docker":true,"arch":"aarch64","timezone":"sec-zone",
  "os_name":"Linux","os_version":"6.12","supervisor":"2026.12.0","host_os":"Home Assistant OS 17.0",
  "docker_version":"28.0.0","chassis":"embedded","run_as_root":true},
 "custom_components":{"hacs":{"documentation":"https://sec-doc","version":"2.0.0","requirements":["git+https://sec-token@x"]}},
 "integration_manifest":{"domain":"demo","name":"Demo","codeowners":["sec-owner"],"documentation":"https://sec-doc",
  "requirements":["sec-req"],"config_flow":true,"iot_class":"calculated","loggers":["demo.x"],"is_built_in":true},
 "setup_times":{"null":{"setup":0.5}},
 "issues":[{"domain":"demo","issue_id":"bad_yaml","created":"2026-12-18T08:00:00+00:00","dismissed_version":null,
  "is_persistent":true,"data":{"token":"sec-issue"},"translation_placeholders":{"host":"sec-host"},
  "translation_key":"bad_yaml","severity":"error","is_fixable":false,"issue_domain":null,"learn_more_url":"https://sec-learn",
  "breaks_in_ha_version":null,"config_entry_id":null,"config_subentry_id":null},
  {"domain":"demo","issue_id":"scan SELECT 'sec-id'","created":"2026-12-18T08:00:00+00:00","translation_key":"scan sec-key"}],
 "data":{"config_entry":{"data":{"password":"sec-data"}},"devices":["sec-device"],"state":"sec-state"}
}`

// diagnostics_get returns Core's part of a download, rebuilt from typed
// keys, and never the integration's data, of which it counts the
// top-level keys (ADR 0035, O1). The time zone, the links, the code
// owners, a requirement and an issue's data and placeholders are left
// out. The control: the version, the manifest's name and the issue's id and key
// leave, where they are names.
func TestDiagnosticsWithholdTheIntegrationsData(t *testing.T) {
	t.Parallel()
	out, core := runAnswered(t, "diagnostics_get", `{"entry_id":"01JABCDEFGHJKMNPQRSTVWXYZ0"}`, secretDownload)
	if len(core.sent) != 1 || core.sent[0] != "GET /api/diagnostics/config_entry/{key} 01JABCDEFGHJKMNPQRSTVWXYZ0" {
		t.Fatalf("sent %v", core.sent)
	}
	if strings.Contains(out, "sec-") {
		t.Fatalf("a secret left: %s", out)
	}
	var got struct {
		HomeAssistant map[string]any            `json:"home_assistant"`
		Manifest      map[string]any            `json:"integration_manifest"`
		Custom        map[string]*string        `json:"custom_components"`
		Issues        []map[string]any          `json:"issues"`
		SetupTimes    map[string]map[string]any `json:"setup_times"`
		Withheld      int                       `json:"data_keys_withheld"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if got.Withheld != 3 || got.HomeAssistant["version"] != "2026.12.0" || got.Manifest["name"] != "Demo" ||
		got.Custom["hacs"] == nil || *got.Custom["hacs"] != "2.0.0" || len(got.Issues) != 2 ||
		got.Issues[0]["translation_key"] != "bad_yaml" || got.Issues[0]["issue_id"] != "bad_yaml" || got.Issues[1]["issue_id"] != "[redacted]" || got.SetupTimes["null"]["setup"] != 0.5 {
		t.Fatalf("the download: %s", out)
	}
}

// diagnostics_list passes the domains and the two flags Core states
// (components/diagnostics/__init__.py:123-141), and nothing else.
func TestDiagnosticsListLeavesTheDomainsAndTheirHandlers(t *testing.T) {
	t.Parallel()
	out, _ := runAnswered(t, "diagnostics_list", `{}`,
		`[{"domain":"demo","handlers":{"config_entry":true,"device":false},"added":"sec-x"},{"domain":"Sec Bad","handlers":{}}]`)
	if out != `{"integrations":[{"domain":"demo","handlers":{"config_entry":true,"device":false}}]}` {
		t.Fatalf("the list: %s", out)
	}
}
