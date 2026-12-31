// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// An integration's diagnostics are what the integration chose to return,
// cleaned only by the key list it chose: Core's download view passes the
// answer on as it is (components/diagnostics/__init__.py:222, :301 at core
// 4bd327bcfb7) and calls no redaction itself; async_redact_data is the
// integration's to call (components/diagnostics/util.py:29-56). No shape
// is declared, so the integration's data cannot be rebuilt nor decided per
// entity: it never leaves, and the tool returns Core's own part, rebuilt
// from typed keys, with how many top-level keys of the data were withheld
// (ADR 0035, O1).

const diagnosticsPath = "/api/diagnostics/config_entry/{key}"

var (
	// entryIDShape is a config entry's id: a ULID today
	// (config_entries.py:500), letters and digits.
	entryIDShape = regexp.MustCompile(`^[0-9A-Za-z]{1,64}$`)
	// loggerShape is a Python logger's name in a manifest.
	loggerShape = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)
	// diagTextShape is a short word of Core's part: a version, a name, a
	// class of an integration.
	diagTextShape = regexp.MustCompile(`^[A-Za-z0-9 _.+:()/-]{0,128}$`)
)

// systemInfoKept are the keys of Core's system info that leave
// (helpers/system_info.py:54-118), with run_as_root, which the download
// adds (components/diagnostics/__init__.py:204-206). The time zone is
// left out: it says where the home is.
var systemInfoKept = map[string]bool{
	"arch": true, "dev": true, "docker": true, "hassio": true, "installation_type": true, "os_name": true,
	"os_version": true, "python_version": true, "version": true, "virtualenv": true, "container_arch": true,
	"supervisor": true, "host_os": true, "docker_version": true, "chassis": true, "run_as_root": true,
}

// manifestKept are the keys of an integration's manifest that leave
// (loader.py:297-336), each a word, a flag or a list of names. Left out:
// requirements (a requirement can be a URL with a token), the links,
// the code owners, and the discovery matchers.
var manifestKept = map[string]bool{
	"domain": true, "name": true, "integration_type": true, "iot_class": true, "quality_scale": true,
	"version": true, "config_flow": true, "is_built_in": true, "overwrites_built_in": true,
	"single_config_entry": true, "dependencies": true, "after_dependencies": true, "loggers": true,
}

// diagnosticsIssue is a repair issue of the integration as the download
// holds it (helpers/issue_registry.py:81-106), without its data and its
// placeholders.
type diagnosticsIssue struct {
	Domain            string  `json:"domain"`
	IssueID           string  `json:"issue_id"`
	Created           string  `json:"created"`
	IsPersistent      bool    `json:"is_persistent"`
	DismissedVersion  *string `json:"dismissed_version"`
	BreaksInHAVersion *string `json:"breaks_in_ha_version,omitempty"`
	IsFixable         *bool   `json:"is_fixable,omitempty"`
	IssueDomain       *string `json:"issue_domain,omitempty"`
	Severity          *string `json:"severity,omitempty"`
	TranslationKey    *string `json:"translation_key,omitempty"`
}

// diagnosticsHandlers is an integration that offers diagnostics, and for
// what (components/diagnostics/__init__.py:130-139).
type diagnosticsHandlers struct {
	Domain   string `json:"domain"`
	Handlers struct {
		ConfigEntry bool `json:"config_entry"`
		Device      bool `json:"device"`
	} `json:"handlers"`
}

// diagnosticsList lists the integrations that offer diagnostics.
func diagnosticsList() Tool {
	return Tool{
		Name:  "diagnostics_list",
		Title: "List integrations with diagnostics",
		Description: "Returns the integrations that offer diagnostics, each with whether it offers them for a " +
			"config entry and for a device.",
		Tier:      R0,
		Class:     rules.Diagnose,
		Subjects:  Subjects{Source: SourceNone},
		Endpoints: []Endpoint{Command("diagnostics/list")},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {},
  "additionalProperties": false
}`),
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			if err := decodeArgs(args, &struct{}{}); err != nil {
				return nil, err
			}
			// components/diagnostics/__init__.py:123-141.
			var answer []diagnosticsHandlers
			if err := core.Call(ctx, "diagnostics/list", nil, &answer); err != nil {
				return nil, fmt.Errorf("diagnostics/list: %w", err)
			}
			kept := slices.DeleteFunc(answer, func(a diagnosticsHandlers) bool { return !domainShape.MatchString(a.Domain) })
			if kept == nil {
				kept = []diagnosticsHandlers{}
			}
			return encodeResult(struct {
				Integrations []diagnosticsHandlers `json:"integrations"`
			}{kept})
		},
	}
}

// keepTyped copies of raw the keys kept that hold a flag, a short word,
// or a list of names; it returns them and how many keys it left out.
func keepTyped(raw map[string]json.RawMessage, kept map[string]bool) (out map[string]any, omitted int) { //nolint:revive // the kept values are of the types checked here
	out = map[string]any{}
	for key, value := range raw {
		if !kept[key] {
			omitted++
			continue
		}
		var flag bool
		var word string
		var names []string
		switch {
		case string(value) == "null":
			out[key] = nil
		case json.Unmarshal(value, &flag) == nil:
			out[key] = flag
		case json.Unmarshal(value, &word) == nil && diagTextShape.MatchString(word):
			out[key] = word
		case json.Unmarshal(value, &names) == nil && allNames(names):
			out[key] = names
		default:
			omitted++
		}
	}
	return out, omitted
}

// allNames reports whether every name is a domain or a logger's name.
func allNames(names []string) bool {
	for _, n := range names {
		if !loggerShape.MatchString(n) {
			return false
		}
	}
	return true
}

// rebuildDiagnostics makes what leaves of a download
// (components/diagnostics/__init__.py:194-222).
func rebuildDiagnostics(raw map[string]json.RawMessage) (json.RawMessage, error) {
	omitted := 0
	var system, manifest map[string]json.RawMessage
	if err := json.Unmarshal(raw["home_assistant"], &system); err != nil {
		return nil, fmt.Errorf("decode home_assistant: %w", err)
	}
	if err := json.Unmarshal(raw["integration_manifest"], &manifest); err != nil {
		return nil, fmt.Errorf("decode integration_manifest: %w", err)
	}
	homeAssistant, n := keepTyped(system, systemInfoKept)
	omitted += n
	integration, n := keepTyped(manifest, manifestKept)
	omitted += n

	// Of the custom integrations only which and their version: a
	// requirement can be a URL with a token (__init__.py:209-216).
	var custom map[string]struct {
		Version *string `json:"version"`
	}
	if err := json.Unmarshal(raw["custom_components"], &custom); err != nil {
		return nil, fmt.Errorf("decode custom_components: %w", err)
	}
	customs := map[string]*string{}
	for domain, c := range custom {
		if !domainShape.MatchString(domain) {
			omitted++
			continue
		}
		if c.Version != nil && !diagTextShape.MatchString(*c.Version) {
			c.Version = nil
			omitted++
		}
		customs[domain] = c.Version
	}

	var setupTimes map[string]map[string]float64
	if s, ok := raw["setup_times"]; ok {
		if err := json.Unmarshal(s, &setupTimes); err != nil {
			return nil, fmt.Errorf("decode setup_times: %w", err)
		}
	}
	// By the group of the setup: "null" for the integration, a config
	// entry's id for an entry (config_entries.py:1013-1015).
	for group, phases := range setupTimes {
		if group != "null" && !entryIDShape.MatchString(group) {
			delete(setupTimes, group)
			omitted++
			continue
		}
		for phase := range phases {
			if !domainShape.MatchString(phase) {
				delete(phases, phase)
				omitted++
			}
		}
	}

	issues := []diagnosticsIssue{}
	if s, ok := raw["issues"]; ok {
		if err := json.Unmarshal(s, &issues); err != nil {
			return nil, fmt.Errorf("decode issues: %w", err)
		}
	}
	for i := range issues {
		omitted += namesOnly(&issues[i].IssueID, issues[i].TranslationKey)
	}

	// The integration's data: only how many keys it holds at the top.
	withheld := 0
	if d, ok := raw["data"]; ok {
		var data map[string]json.RawMessage
		if json.Unmarshal(d, &data) == nil {
			withheld = len(data)
		} else if string(d) != "null" {
			withheld = 1
		}
	}
	for key := range raw {
		switch key {
		case "home_assistant", "integration_manifest", "custom_components", "setup_times", "issues", "data":
		default:
			omitted++
		}
	}
	return encodeResult(struct {
		HomeAssistant       map[string]any                `json:"home_assistant"`       //nolint:revive // typed by keepTyped
		IntegrationManifest map[string]any                `json:"integration_manifest"` //nolint:revive // typed by keepTyped
		CustomComponents    map[string]*string            `json:"custom_components"`
		SetupTimes          map[string]map[string]float64 `json:"setup_times"`
		Issues              []diagnosticsIssue            `json:"issues"`
		DataKeysWithheld    int                           `json:"data_keys_withheld"`
		Omitted             int                           `json:"omitted"`
	}{homeAssistant, integration, customs, setupTimes, issues, withheld, omitted})
}

// diagnosticsGet reads Core's part of a config entry's diagnostics.
func diagnosticsGet() Tool {
	return Tool{
		Name:  "diagnostics_get",
		Title: "Read a config entry's diagnostics",
		Description: "Returns Core's part of a config entry's diagnostics download: the system's versions and " +
			"installation, the integration's manifest (its name, class, version, dependencies, loggers), the " +
			"custom integrations and their versions, the setup times and the integration's repair issues. The " +
			"integration's own data is never returned: no shape is declared for it and each integration " +
			"cleans it by a key list of its own; data_keys_withheld counts its top-level keys. entry_id is " +
			"from config_entries_list; diagnostics_list names the integrations that offer it." + localOnlyNote,
		Tier: R0, LocalOnly: true,
		Class: rules.Diagnose, Subjects: Subjects{Source: SourceNone},
		Endpoints: []Endpoint{REST("GET", diagnosticsPath)},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "entry_id": {"type": "string", "pattern": "^[0-9A-Za-z]{1,64}$", "description": "The config entry's id, from config_entries_list."}
  },
  "required": ["entry_id"],
  "additionalProperties": false
}`),
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			in := struct {
				EntryID string `json:"entry_id"`
			}{}
			if err := decodeArgs(args, &in); err != nil {
				return nil, err
			}
			if !entryIDShape.MatchString(in.EntryID) {
				return nil, errors.New("entry_id must be a config entry's id, from config_entries_list")
			}
			// GET /api/diagnostics/{d_type}/{d_id}, admin only
			// (components/diagnostics/__init__.py:250-254); an unknown entry
			// or an integration without diagnostics answers 404 (:280-285, :300).
			var raw map[string]json.RawMessage
			if err := core.Do(ctx, "GET", diagnosticsPath, in.EntryID, nil, &raw); err != nil {
				return nil, fmt.Errorf("diagnostics: %w", err)
			}
			return rebuildDiagnostics(raw)
		},
	}
}
