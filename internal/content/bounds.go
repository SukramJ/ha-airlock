// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// maxDepth is how many objects and lists a configuration may stand in one
// another. Home Assistant gives out no deeper one: every answer of Core is
// encoded by orjson (helpers/json.py:65-66 @54d338d0c8d), which refuses a
// value more than 254 levels deep (measured with the 3.13.0 Core pins,
// package_constraints.txt:56: 254 pass, 255 do not).
const maxDepth = 254

// MaxClientBytes bounds the configuration a client writes, white space
// between its values not counted, before it is composed. It is six times
// what the owner is shown at most (approval.MaxDifferenceBytes), because
// JSON may write one byte as an escape of six: no configuration that could
// be put before the owner is refused here.
const MaxClientBytes = 6 * 64 << 10

// ClientSize refuses a configuration a client wrote that is larger than
// MaxClientBytes. The checks of each kind bound the depth themselves.
func ClientSize(raw json.RawMessage) *Refusal {
	if _, size := extent(raw); size > MaxClientBytes {
		return &Refusal{Reason: fmt.Sprintf("the configuration is larger than %d bytes", MaxClientBytes)}
	}
	return nil
}

// tooDeep refuses a configuration nested deeper than maxDepth. It comes
// before everything that takes a configuration apart level by level.
func tooDeep(raw json.RawMessage) *Refusal {
	if depth, _ := extent(raw); depth > maxDepth {
		return &Refusal{Reason: fmt.Sprintf("the configuration is nested deeper than %d levels", maxDepth)}
	}
	return nil
}

// extent reads a JSON text once, copying nothing, and returns how deep it
// is nested and its size without the white space between its values.
func extent(raw json.RawMessage) (depth, size int) {
	level, quoted := 0, false
	for i := 0; i < len(raw); i++ {
		switch c := raw[i]; {
		case quoted && c == '\\':
			i++
			size++
		case c == '"':
			quoted = !quoted
		case quoted:
		case c == '{' || c == '[':
			level++
			depth = max(depth, level)
		case c == '}' || c == ']':
			level--
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			continue
		}
		size++
	}
	return depth, size
}

// tree is a JSON value taken apart once, for a walk that needs every string
// in it: its memory grows with the text, not with the text times its depth.
type tree struct {
	// kind is '{', '[', '"' or 0 for a value that holds no string.
	kind byte
	text string
	keys []string
	// items are the values of a list, or of an object in the order of
	// keys.
	items []tree
	// twice says that the object holds a key twice.
	twice bool
}

func parse(raw json.RawMessage) (tree, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	// A number stays as written: one Go cannot hold is still JSON.
	dec.UseNumber()
	return parseNext(dec)
}

func parseNext(dec *json.Decoder) (tree, error) {
	token, err := dec.Token()
	if err != nil {
		return tree{}, err
	}
	switch v := token.(type) {
	case string:
		return tree{kind: '"', text: v}, nil
	case json.Delim:
		t := tree{kind: byte(v)} //nolint:gosec // one of [ ] { }
		for dec.More() {
			if v == '{' {
				key, err := dec.Token()
				if err != nil {
					return tree{}, err
				}
				name, ok := key.(string)
				if !ok {
					return tree{}, errors.New("a key is not a string")
				}
				t.keys = append(t.keys, name)
			}
			item, err := parseNext(dec)
			if err != nil {
				return tree{}, err
			}
			t.items = append(t.items, item)
		}
		if _, err := dec.Token(); err != nil {
			return tree{}, err
		}
		t.sort()
		return t, nil
	}
	return tree{}, nil
}

// sort puts an object's keys in order, with their values, and notes a key
// given twice.
func (t *tree) sort() {
	if len(t.keys) < 2 {
		return
	}
	order := make([]int, len(t.keys))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return strings.Compare(t.keys[a], t.keys[b]) })
	keys, items := make([]string, len(order)), make([]tree, len(order))
	for to, from := range order {
		keys[to], items[to] = t.keys[from], t.items[from]
		t.twice = t.twice || to > 0 && keys[to] == keys[to-1]
	}
	t.keys, t.items = keys, items
}

// eachString calls visit for every key (key true) and every string value
// under raw, at any depth, in key order, with its place; the first refusal
// ends the walk. at writes the place of a key below a place, so each kind
// of configuration names its places in its own notation.
func eachString(place string, raw json.RawMessage, at func(place, key string) string, visit func(place, s string, key bool) *Refusal) *Refusal {
	t, err := parse(raw)
	if err != nil {
		return &Refusal{Place: place, Reason: "not valid JSON"}
	}
	return t.eachString(place, at, visit)
}

func (t *tree) eachString(place string, at func(place, key string) string, visit func(place, s string, key bool) *Refusal) *Refusal {
	switch t.kind {
	case '"':
		return visit(place, t.text, false)
	case '{':
		if t.twice {
			return &Refusal{Place: place, Reason: "an object holds a key twice"}
		}
		for i, key := range t.keys {
			below := at(place, key)
			if r := visit(below, key, true); r != nil {
				return r
			}
			if r := t.items[i].eachString(below, at, visit); r != nil {
				return r
			}
		}
	case '[':
		for i := range t.items {
			if r := t.items[i].eachString(index(place, i), at, visit); r != nil {
				return r
			}
		}
	}
	return nil
}

// index is the path to the item i of the list at place.
func index(place string, i int) string {
	return place + "[" + strconv.Itoa(i) + "]"
}
