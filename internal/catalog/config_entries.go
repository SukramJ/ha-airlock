// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"

	"github.com/SukramJ/ha-airlock/internal/redact"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// configEntriesList reads which integrations are set up and in what state.
func configEntriesList() Tool {
	return Tool{
		Name:  "config_entries_list",
		Title: "List integrations",
		Description: "Returns the configured integrations (config entries) with their state, for example loaded, " +
			"setup_error or setup_retry, and the key of a failure's reason. Optionally for one integration domain. " +
			"What a reason's text quotes is replaced, and so is a title that is a position; a client of the remote " +
			"profile is given neither title nor reason text.",
		Tier:  R0,
		Class: rules.Diagnose, Subjects: Subjects{Source: SourceNone},
		Endpoints: []Endpoint{Command("config_entries/get")},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "domain": {"type": "string", "pattern": "^[a-z0-9_]{1,64}$", "description": "Integration domain, for example mqtt. All integrations if left out."}
  },
  "additionalProperties": false
}`),
		Cleans: true,
		// Both are free text of an integration or of the owner, which can
		// name where someone is or what they use (ADR 0023, decision 5).
		LocalKeys: []string{"title", "reason"},
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			in := struct {
				Domain *string `json:"domain"`
			}{}
			if err := decodeArgs(args, &in); err != nil {
				return nil, err
			}
			var params map[string]string
			if in.Domain != nil {
				if !domainShape.MatchString(*in.Domain) {
					return nil, errors.New("domain must be an integration domain such as mqtt")
				}
				params = map[string]string{"domain": *in.Domain}
			}
			return listConfigEntries(ctx, core, params)
		},
	}
}

// configEntry is what leaves of a config entry: the keys Core states
// (homeassistant/config_entries.py:702-728 @357c709e39a) that are typed,
// and two of free text. What Core adds later is not returned until it is
// read. error_reason_translation_placeholders are values an integration
// puts into its message, of any kind, and stay out.
type configEntry struct {
	EntryID             string  `json:"entry_id"`
	Domain              string  `json:"domain"`
	Title               string  `json:"title"`
	State               string  `json:"state"`
	Source              string  `json:"source"`
	DisabledBy          *string `json:"disabled_by"`
	Reason              *string `json:"reason"`
	ReasonDomain        *string `json:"error_reason_translation_domain"`
	ReasonKey           *string `json:"error_reason_translation_key"`
	SupportsOptions     bool    `json:"supports_options"`
	SupportsUnload      bool    `json:"supports_unload"`
	SupportsReconfigure bool    `json:"supports_reconfigure"`
	NumSubentries       int     `json:"num_subentries"`
	CreatedAt           float64 `json:"created_at"`
	ModifiedAt          float64 `json:"modified_at"`
}

// configEntriesLogger is the logger Core falls back to where an entry's
// integration gives none of its own: the reason is cleaned as a line of
// it, which is one whose quoted parts are replaced.
const configEntriesLogger = "homeassistant.config_entries"

// fixedName is what an integration's domain, an entry's source and a
// translation key are written as. Core takes any string an integration
// gives as the key of a reason (homeassistant/config_entries.py:782-784
// @357c709e39a), so one of another shape is text, and replaced.
var fixedName = regexp.MustCompile(`^[a-z0-9_-]{1,128}$`)

// position is a pair of decimal numbers, as an integration that has no
// name for a place titles its entry (components/buienradar/config_flow.py:106,
// components/weatherkit/config_flow.py:101 @357c709e39a). The numbers of
// an address or a version are joined by a dot, not separated.
var position = regexp.MustCompile(`[-+]?\d{1,3}\.\d+°?\s*[,;/ ]\s*[-+]?\d{1,3}\.\d+`)

// listConfigEntries rebuilds Core's list. A reason is an exception's text
// (homeassistant/config_entries.py:779-782 @357c709e39a), which Core also
// logs, and is cleaned as system_log_list cleans a line.
func listConfigEntries(ctx context.Context, core Core, params map[string]string) (json.RawMessage, error) {
	entries := []configEntry{}
	if err := core.Call(ctx, "config_entries/get", params, &entries); err != nil {
		return nil, fmt.Errorf("config_entries/get: %w", err)
	}
	count := 0
	for i := range entries {
		e := &entries[i]
		if position.MatchString(e.Title) {
			e.Title = redact.Mark
			count++
		}
		for _, name := range []*string{&e.Domain, &e.Source, e.ReasonDomain, e.ReasonKey} {
			if name != nil && !fixedName.MatchString(*name) {
				*name = redact.Mark
				count++
			}
		}
		if e.Reason != nil {
			clean, n := redact.LogText(configEntriesLogger, *e.Reason)
			if position.MatchString(clean) {
				clean = position.ReplaceAllString(clean, redact.Mark)
				n++
			}
			e.Reason = &clean
			count += n
		}
	}
	if entries == nil {
		entries = []configEntry{}
	}
	out, err := json.Marshal(struct {
		Entries    []configEntry `json:"entries"`
		Redactions int           `json:"redactions"`
	}{entries, count})
	if err != nil {
		return nil, fmt.Errorf("encode result: %w", err)
	}
	return out, nil
}
