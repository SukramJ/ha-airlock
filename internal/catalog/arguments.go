// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"unicode"
	"unicode/utf8"
)

// CheckArguments says why a call's arguments could be read in more than one
// way: a name given twice, at any depth, or a name the tool's schema
// declares in another spelling, upper and lower case included. A decoder
// takes the last of two equal names and matches a field in another case,
// while the key of an approval sorts the names and the page shows them all,
// so such arguments could be approved as one thing and run as another. The
// gate asks it for every call, before anything reads the arguments. A name
// the tool does not know in any spelling reaches no field; the tool's own
// decoder refuses it.
func (t *Tool) CheckArguments(args json.RawMessage) error {
	if absent(args) {
		return nil
	}
	names, err := namesOnce(args)
	if err != nil {
		return err
	}
	var schema struct {
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if len(t.InputSchema) != 0 {
		if err := json.Unmarshal(t.InputSchema, &schema); err != nil {
			return fmt.Errorf("the tool's schema cannot be read: %w", err)
		}
	}
	spelled := map[string]bool{}
	for name := range schema.Properties {
		spelled[folded(name)] = true
	}
	for _, name := range names {
		if _, declared := schema.Properties[name]; !declared && spelled[folded(name)] {
			return unknownField(name)
		}
	}
	return nil
}

// folded is a name without what a lenient decoder overlooks in one: its case
// and the characters between its words. The case goes the way of
// strings.EqualFold, so that a letter outside ASCII that folds to one inside
// is found too.
func folded(name string) string {
	return strings.Map(func(r rune) rune {
		if r == '_' || r == '-' {
			return -1
		}
		least := r
		for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
			least = min(least, next)
		}
		return least
	}, name)
}

// decodeArgs decodes a tool's arguments strictly: a field that is unknown,
// written in another case or given twice is an error, not something to
// ignore. Absent arguments are an empty object.
func decodeArgs(args json.RawMessage, into any) error { //nolint:revive // into is the tool's own argument struct: any is the encoding/json contract
	if absent(args) {
		return nil
	}
	names, err := namesOnce(args)
	if err != nil {
		return err
	}
	if fields := reflect.TypeOf(into).Elem(); fields.Kind() == reflect.Struct {
		declared := map[string]bool{}
		for field := range fields.Fields() {
			if name, _, _ := strings.Cut(field.Tag.Get("json"), ","); name != "-" {
				declared[name] = true
			}
		}
		for _, name := range names {
			if !declared[name] {
				return unknownField(name)
			}
		}
	}
	if err := json.Unmarshal(args, into); err != nil {
		return fmt.Errorf("invalid arguments: %w", err)
	}
	return nil
}

// absent says whether a call gave no arguments: nothing, or null.
func absent(args json.RawMessage) bool {
	trimmed := bytes.TrimSpace(args)
	return len(trimmed) == 0 || string(trimmed) == "null"
}

// namesOnce reads args as one JSON object and returns the names of its
// members. A name that occurs twice in one object, at any depth, is an
// error. It keeps its own stack, so nested arguments cost no recursion.
func namesOnce(args json.RawMessage) ([]string, error) {
	dec := json.NewDecoder(bytes.NewReader(args))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, errors.New("invalid arguments: not a JSON object")
	}
	// open are the objects and arrays around the next token: the names an
	// object has had so far, nil for an array. value says that the next
	// token of an object is the value of the name before it.
	type level struct {
		names map[string]bool
		value bool
	}
	open := []level{{names: map[string]bool{}}}
	var top []string
	for len(open) > 0 {
		t, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("invalid arguments: %w", err)
		}
		at := &open[len(open)-1]
		delim, _ := t.(json.Delim)
		switch {
		case delim == '}' || delim == ']':
			open = open[:len(open)-1]
			continue
		case at.names != nil && !at.value:
			name, _ := t.(string)
			if at.names[name] {
				return nil, fmt.Errorf("invalid arguments: %s occurs twice", quoted(name))
			}
			at.names[name], at.value = true, true
			if len(open) == 1 {
				top = append(top, name)
			}
			continue
		}
		at.value = false
		switch delim {
		case '{':
			open = append(open, level{names: map[string]bool{}})
		case '[':
			open = append(open, level{})
		}
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("invalid arguments: more than one JSON value")
	}
	return top, nil
}

func unknownField(name string) error {
	return fmt.Errorf("invalid arguments: unknown field %s", quoted(name))
}

// maxQuoted bounds a name the client chose where an error quotes it.
const maxQuoted = 64

// quoted is a name the client chose as an error names it: in quotes, and
// no more than its beginning.
func quoted(name string) string {
	if len(name) <= maxQuoted {
		return fmt.Sprintf("%q", name)
	}
	cut := maxQuoted
	for cut > 0 && !utf8.RuneStart(name[cut]) {
		cut--
	}
	return fmt.Sprintf("%q… (%d bytes)", name[:cut], len(name))
}
