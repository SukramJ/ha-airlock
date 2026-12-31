// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Shapes of the identifiers tools accept. An argument is checked against
// its shape before it is put into a command: a tool passes on values of a
// known kind, never text of the client's choosing.
var (
	domainShape   = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)
	itemIDShape   = regexp.MustCompile(`^[A-Za-z0-9_]{1,128}$`)
	entityIDShape = regexp.MustCompile(`^[a-z0-9_]{1,64}\.[a-z0-9_]{1,128}$`)
)

// repairsListIssues reads what Home Assistant asks the owner to repair.
func repairsListIssues() Tool {
	return Tool{
		Name:  "repairs_list_issues",
		Title: "List repair issues",
		Description: "Returns the issues Home Assistant's Repairs dashboard lists: the integration, severity, " +
			"whether the issue is fixable or ignored, and the version in which it breaks. " +
			"What an issue's texts quote of the configuration is replaced, an id or a key that is no name as well, and " +
			"of a link only the site is left." + localOnlyNote,
		Tier: R0, LocalOnly: true,
		Class: rules.Diagnose, Subjects: Subjects{Source: SourceNone},
		Endpoints:   []Endpoint{Command("repairs/list_issues")},
		InputSchema: json.RawMessage(`{"type": "object", "properties": {}, "additionalProperties": false}`),
		Cleans:      true,
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			if err := decodeArgs(args, &struct{}{}); err != nil {
				return nil, err
			}
			return listIssues(ctx, core)
		},
	}
}

// localOnlyNote ends the description of a tool that is LocalOnly.
const localOnlyNote = " Open to a client of the local profile only."

// The longest period of a logbook read. Core builds every entry of it
// before the limit cuts them, as one answer (components/logbook/
// websocket_api.py:463-515 @cdb49efc161), and without entity ids those of
// every entity: a week with them, as history_read reads, and a day without.
const (
	logbookMaxWindow    = historyMaxWindow
	logbookMaxWindowAll = 24 * time.Hour
	// logbookLate is how much later than its start_time says a call without
	// an end_time may arrive.
	logbookLate = 5 * time.Minute
)

const (
	logbookDefaultLimit = 100
	logbookMaxLimit     = 500
	logbookMaxEntities  = 20
)

// logbookEvents reads what happened in a period of time.
func logbookEvents() Tool {
	return Tool{
		Name:  "logbook_events",
		Title: "Read the logbook",
		Description: "Returns logbook entries of a period of time, oldest first: state changes, automation runs " +
			"and service calls, with the entity, the time and what caused them. The period is at most 24 hours, or at " +
			"most 7 days for up to 20 entities that entity_ids names.",
		Tier:  R0,
		Class: rules.Read, Subjects: Subjects{Source: SourceListed, Of: rules.TargetEntity},
		// An entry is not about one entity each
		// (components/logbook/processor.py:404-417, :508-509, :537-546 at
		// core 78677c03648), so the list is decided whole.
		// The gate cuts the entries to the limit after it left out what a
		// remote client is not given: a cut before would let the flag tell
		// of a left-out entry.
		Result: Shape{Items: "events", Flags: []string{"truncated"}, Whole: true, Limit: Limit{Arg: "limit", Default: logbookDefaultLimit, Flag: "truncated"}, Rows: &Rows{
			// An entry is about entity_id, and carries the entity whose
			// change caused it as context_entity_id with its state as
			// context_state (components/logbook/processor.py:382-391,
			// :507-509 at core 7cabde12812). The service a call caused it
			// by is context_domain, context_service and context_event_type
			// (:520-522). Everything else may be free text that names a
			// place: an automation's message and source are its trigger,
			// such as "person.x entered Work" (components/zone/trigger.py:184,
			// components/automation/logbook.py:38-43), copied into
			// context_message and context_source (processor.py:529-546), and
			// logbook.log writes any name and message under any entity
			// (components/logbook/services.py:29-36).
			Subjects: []string{"entity_id", "context_entity_id"},
			Keep: []string{
				"when", "entity_id", "state",
				"context_entity_id", "context_event_type", "context_domain", "context_service",
			},
			// when is a number of seconds (components/logbook/
			// processor.py:425-433, websocket_api.py:464,508 at core
			// 357c709e39a); context_state is read from the context's own
			// row, whose time the answer does not carry (:502-509).
			When: "when", Undated: map[string]string{"context_state": "context_entity_id"},
		}},
		Endpoints: []Endpoint{Command("logbook/get_events")},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "start_time": {"type": "string", "format": "date-time", "description": "Start of the period, RFC 3339, for example 2026-11-12T08:00:00Z."},
    "end_time": {"type": "string", "format": "date-time", "description": "End of the period, at most 24 hours after start_time, or 7 days with entity_ids. Now if left out."},
    "entity_ids": {"type": "array", "items": {"type": "string"}, "maxItems": 20, "description": "Only entries of these entities. All where left out."},
    "limit": {"type": "integer", "minimum": 1, "maximum": 500, "description": "How many entries to return. Default 100."}
  },
  "required": ["start_time"],
  "additionalProperties": false
}`),
		Handler: runLogbookEvents,
	}
}

func runLogbookEvents(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
	in := struct {
		StartTime string   `json:"start_time"`
		EndTime   *string  `json:"end_time"`
		EntityIDs []string `json:"entity_ids"`
		Limit     *int     `json:"limit"`
	}{}
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	start, end, err := period(in.StartTime, in.EndTime, time.Now())
	if err != nil {
		return nil, err
	}
	length := end.Sub(start)
	if in.EndTime == nil {
		// "The last 24 hours" were counted before the call arrived.
		length -= logbookLate
	}
	switch {
	case length > logbookMaxWindow:
		return nil, errors.New("the period from start_time to end_time must be at most 7 days")
	case length > logbookMaxWindowAll && len(in.EntityIDs) == 0:
		return nil, errors.New("without entity_ids the period from start_time to end_time must be at most 24 hours")
	}
	// params holds strings and one list of strings: a JSON object of mixed
	// values, which is what any is for here.
	params := map[string]any{"start_time": start.Format(time.RFC3339)}
	if in.EndTime != nil {
		params["end_time"] = end.Format(time.RFC3339)
	}
	if len(in.EntityIDs) > logbookMaxEntities {
		return nil, fmt.Errorf("at most %d entity_ids", logbookMaxEntities)
	}
	for _, id := range in.EntityIDs {
		if !entityIDShape.MatchString(id) {
			return nil, errors.New("entity_ids must be entity ids such as light.kitchen")
		}
	}
	if len(in.EntityIDs) > 0 {
		params["entity_ids"] = in.EntityIDs
	}
	limit := logbookDefaultLimit
	if in.Limit != nil {
		limit = *in.Limit
	}
	if limit < 1 || limit > logbookMaxLimit {
		return nil, fmt.Errorf("limit must be between 1 and %d", logbookMaxLimit)
	}

	var events []json.RawMessage
	if err := core.Call(ctx, "logbook/get_events", params, &events); err != nil {
		return nil, fmt.Errorf("logbook/get_events: %w", err)
	}
	// The gate cuts to the limit (Shape.Limit).
	if events == nil {
		events = []json.RawMessage{}
	}
	out, err := json.Marshal(struct {
		Events    []json.RawMessage `json:"events"`
		Truncated bool              `json:"truncated"`
	}{Events: events})
	if err != nil {
		return nil, fmt.Errorf("encode result: %w", err)
	}
	return out, nil
}
