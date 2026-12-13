// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/SukramJ/ha-airlock/internal/redact"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

const (
	systemLogDefaultLimit = 50
	systemLogMaxLimit     = 200
)

// systemLogList reads the errors and warnings Core has collected.
func systemLogList() Tool {
	return Tool{
		Name:  "system_log_list",
		Title: "List system log entries",
		Description: "Returns the errors and warnings Home Assistant Core has collected since it started, " +
			"newest first: logger name, message, level, source, count and timestamps. " +
			"What a message quotes of the configuration is replaced; where an error stands is kept." + localOnlyNote,
		Tier: R0, LocalOnly: true,
		Class: rules.Diagnose, Subjects: Subjects{Source: SourceNone},
		Endpoints: []Endpoint{Command("system_log/list")},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "limit": {"type": "integer", "minimum": 1, "maximum": 200, "description": "How many entries to return. Default 50."}
  },
  "additionalProperties": false
}`),
		Cleans:  true,
		Handler: runSystemLogList,
	}
}

func runSystemLogList(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
	params := struct {
		Limit *int `json:"limit"`
	}{}
	if err := decodeArgs(args, &params); err != nil {
		return nil, err
	}
	limit := systemLogDefaultLimit
	if params.Limit != nil {
		limit = *params.Limit
	}
	if limit < 1 || limit > systemLogMaxLimit {
		return nil, fmt.Errorf("limit must be between 1 and %d", systemLogMaxLimit)
	}

	var entries []logEntry
	if err := core.Call(ctx, "system_log/list", nil, &entries); err != nil {
		return nil, fmt.Errorf("system_log/list: %w", err)
	}
	if len(entries) > limit {
		entries = entries[:limit]
	}
	redactions := 0
	for i := range entries {
		redactions += entries[i].clean()
	}
	out, err := json.Marshal(struct {
		Entries    []logEntry `json:"entries"`
		Redactions int        `json:"redactions"`
	}{Entries: entries, Redactions: redactions})
	if err != nil {
		return nil, fmt.Errorf("encode result: %w", err)
	}
	return out, nil
}

// logEntry is one record of Core's system log, in the fields Core gives it
// (components/system_log/__init__.py:202-213 @7cabde12812). Only these leave:
// a field Core adds later is dropped, not passed on unread.
type logEntry struct {
	Name          string    `json:"name"`
	Message       []string  `json:"message"`
	Level         string    `json:"level"`
	Source        logSource `json:"source"`
	Timestamp     float64   `json:"timestamp"`
	Exception     string    `json:"exception"`
	Count         int       `json:"count"`
	FirstOccurred float64   `json:"first_occurred"`
}

// clean rebuilds the entry's messages and traceback with redact.LogText,
// and returns how many parts it replaced. The messages quote what the owner
// configured, a value from secrets.yaml included (measured on Core
// 2026.12.0, see redact.LogText).
func (e *logEntry) clean() int {
	count := 0
	for i, m := range e.Message {
		var n int
		e.Message[i], n = redact.LogText(e.Name, m)
		count += n
	}
	var n int
	e.Exception, n = redact.LogText(e.Name, e.Exception)
	return count + n
}

// logSource is where a record was logged: Core sends a file and a line as
// a two-element list.
type logSource struct {
	File string
	Line int
}

// UnmarshalJSON reads Core's [file, line].
func (s *logSource) UnmarshalJSON(b []byte) error {
	var pair []json.RawMessage
	if err := json.Unmarshal(b, &pair); err != nil {
		return fmt.Errorf("source: %w", err)
	}
	if len(pair) != 2 {
		return fmt.Errorf("source: %d elements, want 2", len(pair))
	}
	if err := json.Unmarshal(pair[0], &s.File); err != nil {
		return fmt.Errorf("source file: %w", err)
	}
	if err := json.Unmarshal(pair[1], &s.Line); err != nil {
		return fmt.Errorf("source line: %w", err)
	}
	return nil
}

// MarshalJSON writes the source back as Core gives it.
func (s logSource) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal([2]any{s.File, s.Line}) // any: a JSON array of a string and a number
	if err != nil {
		return nil, fmt.Errorf("source: %w", err)
	}
	return b, nil
}

// decodeArgs decodes a tool's arguments strictly: an unknown field is an
// error, not something to ignore. Absent arguments are an empty object.
func decodeArgs(args json.RawMessage, into any) error { //nolint:revive // into is the tool's own argument struct: any is the encoding/json contract
	if len(bytes.TrimSpace(args)) == 0 {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(args))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		return fmt.Errorf("invalid arguments: %w", err)
	}
	if dec.More() {
		return errors.New("invalid arguments: more than one JSON value")
	}
	return nil
}
