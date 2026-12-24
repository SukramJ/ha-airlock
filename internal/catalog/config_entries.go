// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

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
			"What a reason's text quotes and the values filled into it are replaced, and so is a title that is a " +
			"position; a client of the remote profile is given neither title nor reason text.",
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
// puts into its message, of any kind: they are read to be taken out of the
// reason, and stay out themselves.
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

// listedEntry is a config entry as Core lists it: what leaves, and the
// placeholders, which do not.
type listedEntry struct {
	configEntry
	Placeholders json.RawMessage `json:"error_reason_translation_placeholders"`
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
	var listed []listedEntry
	if err := core.Call(ctx, "config_entries/get", params, &listed); err != nil {
		return nil, fmt.Errorf("config_entries/get: %w", err)
	}
	count := 0
	entries := make([]configEntry, 0, len(listed))
	for i := range listed {
		e := &listed[i].configEntry
		if position.MatchString(e.Title) {
			e.Title = redact.Mark
			count++
		}
		// Before the key, which the reason can consist of, is replaced.
		if e.Reason != nil {
			clean, n := cleanReason(*e.Reason, e.ReasonKey, listed[i].Placeholders)
			e.Reason = &clean
			count += n
		}
		for _, name := range []*string{&e.Domain, &e.Source, e.ReasonDomain, e.ReasonKey} {
			if name != nil && !fixedName.MatchString(*name) {
				*name = redact.Mark
				count++
			}
		}
		entries = append(entries, *e)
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

// reasonMost and valuesMost bound the text in which placeholders are looked
// for and how many are, a search whose cost grows with both.
const (
	reasonMost = 16 << 10
	valuesMost = 64
)

// cleanReason returns a failure's text cleaned as a log line, without the
// values Core filled into it, and how many parts were replaced. An
// exception raised with a translation domain and key and no message has the
// translated message as its text, the values filled in unless one is
// missing, or the key where there is no translation (homeassistant/exceptions.py:50-52,84-86,
// helpers/translation.py:477-502 @357c709e39a).
//
// The line is cleaned first: a value taken out before could break the form
// by which a credential is known. A value of which that left a part, or
// which the text does not hold as listed, since a message can format it
// (str.format), cannot be placed: the text is then replaced whole.
func cleanReason(reason string, key *string, placeholders json.RawMessage) (clean string, redactions int) {
	if key != nil && reason == *key && !fixedName.MatchString(*key) {
		return redact.Mark, 1
	}
	clean, redactions = redact.LogText(configEntriesLogger, reason)
	if position.MatchString(clean) {
		clean = position.ReplaceAllString(clean, redact.Mark)
		redactions++
	}
	values, known := placeholderValues(placeholders)
	if !known {
		return redact.Mark, 1
	}
	if len(values) == 0 || reason == "" {
		return clean, redactions
	}
	if len(reason) > reasonMost || len(values) > valuesMost {
		return redact.Mark, 1
	}
	// The marks are left aside: a value can be a part of the mark.
	parts := strings.Split(clean, redact.Mark)
	covered := make([][]bool, len(parts))
	for i, part := range parts {
		covered[i] = make([]bool, len(part))
	}
	for _, value := range values {
		left := 0
		for i, part := range parts {
			left += cover(covered[i], part, value)
		}
		if held := cover(make([]bool, len(reason)), reason, value); held == 0 || left != held {
			return redact.Mark, 1
		}
	}
	for i, part := range parts {
		var n int
		parts[i], n = replaceCovered(part, covered[i])
		redactions += n
	}
	return strings.Join(parts, redact.Mark), redactions
}

// placeholderValues returns the placeholders' values as a message writes
// them unformatted, without empty ones; known is false for what is no
// mapping.
func placeholderValues(placeholders json.RawMessage) (values []string, known bool) {
	if len(placeholders) == 0 {
		return nil, true
	}
	var listed map[string]json.RawMessage
	if err := json.Unmarshal(placeholders, &listed); err != nil {
		return nil, false
	}
	for _, raw := range listed {
		value := string(raw)
		if strings.HasPrefix(value, `"`) {
			if err := json.Unmarshal(raw, &value); err != nil {
				return nil, false
			}
		}
		if value != "" {
			values = append(values, value)
		}
	}
	return values, true
}

// cover marks every occurrence of value in text, those that overlap
// included, and returns how many there are. value is not empty.
func cover(covered []bool, text, value string) int {
	count, done := 0, 0
	for from := 0; ; count++ {
		at := strings.Index(text[from:], value)
		if at < 0 {
			return count
		}
		start := from + at
		for i := max(start, done); i < start+len(value); i++ {
			covered[i] = true
		}
		done = start + len(value)
		from = start + 1
	}
}

// replaceCovered returns text with each covered run replaced, and how many
// there were.
func replaceCovered(text string, covered []bool) (clean string, runs int) {
	var out strings.Builder
	for i := range len(text) {
		switch {
		case !covered[i]:
			out.WriteByte(text[i])
		case i == 0 || !covered[i-1]:
			out.WriteString(redact.Mark)
			runs++
		}
	}
	return out.String(), runs
}
