// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/SukramJ/ha-airlock/internal/content"
	"github.com/SukramJ/ha-airlock/internal/redact"
)

// withSeenTexts lets no tool plan a change that writes a new name or text
// the owner cannot see as it is, nor the mark of a removed value for one.
func withSeenTexts(tools []Tool) []Tool {
	for i := range tools {
		plan, kind := tools[i].Plan, tools[i].Kind
		if plan == nil {
			continue
		}
		tools[i].Plan = func(ctx context.Context, core Core, args json.RawMessage) (Change, error) {
			change, err := plan(ctx, core, args)
			if err != nil {
				return change, err
			}
			if err := noRemovedValue(change.Before, change.After); err != nil {
				return Change{}, err
			}
			if err := seenTexts(kind, change.Before, change.After); err != nil {
				return Change{}, err
			}
			return change, nil
		}
	}
	return tools
}

// noRemovedValue refuses the state after a change that holds redact.Mark in
// a text the object does not hold already. A client is given the mark where a
// credential or a position was; written back with the rest of what it read,
// the mark would replace the value.
func noRemovedValue(before, after json.RawMessage) error {
	held := map[string]bool{}
	texts(before, func(_, s string) { held[s] = true })
	var refused error
	texts(after, func(field, s string) {
		if refused == nil && strings.Contains(s, redact.Mark) && !held[s] {
			refused = fmt.Errorf("%s holds %s, which stands for a value ha-airlock removed from a result and is no value itself; write the real value, or leave the change to the owner", field, redact.Mark)
		}
	})
	return refused
}

// writtenTexts are the fields of configuration that acts whose value is
// text for people. What its steps, triggers and entities hold is checked by
// content, and may name what an integration calls so.
var writtenTexts = map[Kind][]string{
	KindScene: {"name"}, KindScript: {"alias", "description"}, KindAutomation: {"alias", "description"},
}

// seenTexts refuses the state after a change where a text in it holds a
// character that is not seen where it is shown (content.SeenAt), unless the
// object holds that text already: what stands there may stay. An emoji is
// seen, with the characters it is written with.
func seenTexts(kind Kind, before, after json.RawMessage) error {
	held := map[string]bool{}
	texts(before, func(_, s string) { held[s] = true })
	var refused error
	check := func(field, s string) {
		if refused != nil || held[s] {
			return
		}
		for i, r := range s {
			if r == '\n' && field == "description" || content.SeenAt(s, i) {
				continue
			}
			if r == utf8.RuneError {
				refused = fmt.Errorf("%s holds a character that is not valid text", field)
				return
			}
			refused = fmt.Errorf("%s holds the character U+%04X, which is not seen where the text is shown; write the text without it", field, r)
			return
		}
	}
	fields, acts := writtenTexts[kind]
	if !acts {
		texts(after, check)
		return refused
	}
	var state map[string]json.RawMessage
	if len(after) == 0 {
		return nil
	}
	if err := json.Unmarshal(after, &state); err != nil {
		return fmt.Errorf("the state after the change: %w", err)
	}
	for _, field := range fields {
		var s string
		if json.Unmarshal(state[field], &s) == nil {
			check(field, s)
		}
	}
	return refused
}

// texts visits every string value of a JSON text with the key it stands
// under; a list's strings stand under the list's.
func texts(raw json.RawMessage, visit func(field, s string)) {
	if len(raw) == 0 {
		return
	}
	var value any // any: arbitrary JSON, walked by its decoded kinds
	if json.Unmarshal(raw, &value) != nil {
		return
	}
	var walk func(field string, value any)
	walk = func(field string, value any) {
		switch v := value.(type) {
		case string:
			visit(field, v)
		case []any:
			for _, item := range v {
				walk(field, item)
			}
		case map[string]any:
			for key, item := range v {
				walk(key, item)
			}
		}
	}
	walk("the text", value)
}
