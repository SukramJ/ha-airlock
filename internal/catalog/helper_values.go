// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// expected is the entity id Home Assistant will give a new helper of the
// state, or "" where its name cannot be turned into one here. The item's id
// is the slug of the name, with _2, _3 and so on while a helper of the
// domain has it (helpers/collection.py:96-107 @cdb49efc161); those written
// in YAML count too and are found by their registry entry's unique id. The
// entity id is taken to be <domain>.<id>: a creation whose entity gets
// another one is taken back (planCreate).
func (d helperDomain) expected(ctx context.Context, core Core, state map[string]json.RawMessage) (string, error) {
	var name string
	if err := json.Unmarshal(state["name"], &name); err != nil {
		return "", fmt.Errorf("the helper's name: %w", err)
	}
	base, ok := slugOf(name)
	if !ok {
		return "", nil
	}
	taken := map[string]bool{}
	items, err := d.items(ctx, core)
	if err != nil {
		return "", err
	}
	for _, it := range items {
		taken[it.id] = true
	}
	var entries []editorEntry
	if err := core.Call(ctx, "config/entity_registry/list", nil, &entries); err != nil {
		return "", fmt.Errorf("config/entity_registry/list: %w", err)
	}
	for i := range entries {
		if entries[i].of(d.domain, d.domain) {
			taken[entries[i].UniqueID] = true
		}
	}
	id := base
	for n := 2; taken[id]; n++ {
		id = base + "_" + strconv.Itoa(n)
	}
	return d.domain + "." + id, nil
}

// latinLetters are the letters of U+00C0 to U+00FF, in lower case, as
// python-slugify 9.2.1, the version Core pins
// (homeassistant/package_constraints.txt:69 @cdb49efc161), wrote them with
// text-unidecode 1.3 when it was run on each.
var latinLetters = map[rune]string{
	'à': "a", 'á': "a", 'â': "a", 'ã': "a", 'ä': "a", 'å': "a", 'æ': "ae", 'ç': "c",
	'è': "e", 'é': "e", 'ê': "e", 'ë': "e", 'ì': "i", 'í': "i", 'î': "i", 'ï': "i",
	'ð': "d", 'ñ': "n", 'ò': "o", 'ó': "o", 'ô': "o", 'õ': "o", 'ö': "o", 'ø': "o",
	'ù': "u", 'ú': "u", 'û': "u", 'ü': "u", 'ý': "y", 'þ': "th", 'ß': "ss", 'ÿ': "y",
}

// slugOf is Core's slug of a name (util/__init__.py:39-44 @cdb49efc161,
// which calls python-slugify): lower-case letters and digits, whatever stands
// between them one underscore, a comma between two digits dropped, "unknown"
// where nothing is left. ok is false for a name whose slug depends on what is
// not copied here: a character that is neither ASCII nor one of
// latinLetters, and a character reference such as &amp;.
func slugOf(name string) (slug string, ok bool) {
	if strings.ContainsRune(name, '&') && strings.ContainsRune(name, ';') {
		return "", false
	}
	var plain strings.Builder
	for _, r := range strings.ToLower(name) {
		switch letters, known := latinLetters[r]; {
		case known:
			plain.WriteString(letters)
		case r < 0x80:
			plain.WriteRune(r)
		default:
			return "", false
		}
	}
	text := plain.String()
	digit := func(i int) bool { return i >= 0 && i < len(text) && text[i] >= '0' && text[i] <= '9' }
	var out strings.Builder
	gap := false
	for i := range len(text) {
		c := text[i]
		switch {
		case c >= 'a' && c <= 'z', digit(i):
			if gap && out.Len() > 0 {
				out.WriteByte('_')
			}
			gap = false
			out.WriteByte(c)
		case c == ',' && digit(i-1) && digit(i+1):
		default:
			gap = true
		}
	}
	if out.Len() == 0 {
		return "unknown", true
	}
	return out.String(), true
}

// movesValue says whether replacing the settings before by after can move
// the value the helper has now: an option is gone, a limit is narrower, a
// text must match another pattern, or a date and time helper holds another
// part. Settings that cannot be read for it can. The Core lines are at
// phrase.HelperValueMoves.
func (d helperDomain) movesValue(before json.RawMessage, after map[string]json.RawMessage) bool {
	var was map[string]json.RawMessage
	if json.Unmarshal(before, &was) != nil {
		return true
	}
	number := func(fields map[string]json.RawMessage, key string) *float64 {
		var n *float64
		_ = json.Unmarshal(fields[key], &n)
		return n
	}
	// narrower compares two limits; an absent one is the domain's default,
	// nil where that is none.
	narrower := func(key string, absent *float64, lower bool) bool {
		old, now := number(was, key), number(after, key)
		if old == nil {
			old = absent
		}
		if now == nil {
			now = absent
		}
		switch {
		case now == nil:
			return false
		case old == nil:
			return true
		case lower:
			return *now > *old
		}
		return *now < *old
	}
	// other compares a field whose absence is the given default.
	other := func(key, absent string) bool {
		value := func(fields map[string]json.RawMessage) json.RawMessage {
			if v, ok := fields[key]; ok {
				return v
			}
			return json.RawMessage(absent)
		}
		return !sameJSON(value(was), value(after))
	}
	switch d.domain {
	case "input_select":
		var old, now []string
		if json.Unmarshal(was["options"], &old) != nil || json.Unmarshal(after["options"], &now) != nil {
			return true
		}
		return slices.ContainsFunc(old, func(option string) bool { return !slices.Contains(now, option) })
	case "input_number":
		return narrower("min", nil, true) || narrower("max", nil, false)
	case "counter":
		return narrower("minimum", nil, true) || narrower("maximum", nil, false)
	case "input_text":
		// The defaults of components/input_text/__init__.py:49-50, :68-73
		// @cdb49efc161.
		shortest, longest := 0.0, 100.0
		return narrower("min", &shortest, true) || narrower("max", &longest, false) || after["pattern"] != nil && other("pattern", "null")
	case "input_datetime":
		return other("has_date", "false") || other("has_time", "false")
	}
	return false
}
