// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/hacore"
)

// listsCore answers input_boolean/list with lists in turn, as Core would
// before and after a create, and input_boolean/create with create.
type listsCore struct {
	// lists are wire-decoded JSON, as Core answers them; a nil list is an
	// answer that fails.
	lists  [][]map[string]any
	create error
	listed int
}

func (c *listsCore) Call(_ context.Context, command string, _, out any) error { //nolint:revive // command-specific JSON: any is the encoding/json contract
	switch command {
	case "input_boolean/list":
		list := c.lists[c.listed]
		c.listed++
		if list == nil {
			return errors.New("the list could not be read")
		}
		raw, _ := json.Marshal(list)
		return json.Unmarshal(raw, out)
	case "input_boolean/create":
		return c.create
	case "config/entity_registry/list":
		return json.Unmarshal([]byte(`[]`), out)
	case "search/related":
		return json.Unmarshal([]byte(`{}`), out)
	}
	return fmt.Errorf("unexpected command %s", command)
}

func (*listsCore) Do(context.Context, string, string, string, any, any) error { //nolint:revive // endpoint-specific JSON: any is the encoding/json contract
	return errors.New("no REST call expected")
}

// A helper create whose answer is lost, or an error, is taken as made under
// an id only where that id cannot be another's: not held before the create,
// the only new helper that holds every field asked for. Where the helper
// cannot be told it is unconfirmed without a key, so no undo deletes a
// helper the create did not add; where nothing new is stored, or the
// command never reached Core, the error stands and the change is not made.
func TestLostHelperCreateIsTakenAsMadeOnlyUnderAnIDThatIsItsOwn(t *testing.T) {
	t.Parallel()
	lost := errors.New("read answer to input_boolean/create: unexpected EOF")
	guests := map[string]any{"id": "guests", "name": "Guests", "icon": "mdi:account"}
	guests2 := map[string]any{"id": "guests_2", "name": "Guests", "icon": "mdi:account"}
	other := map[string]any{"id": "guests", "name": "Guests", "icon": "mdi:home"}
	kitchen := map[string]any{"id": "kitchen", "name": "Kitchen"}
	none := []map[string]any{}
	rows := map[string]struct {
		before, after []map[string]any
		create        error
		key           string
		unconfirmed   bool
		listed        int
	}{
		"lost, stored":            {none, []map[string]any{guests}, lost, "guests", true, 2},
		"lost, name was held":     {[]map[string]any{guests}, []map[string]any{guests, guests2}, lost, "guests_2", true, 2},
		"error after the store":   {none, []map[string]any{guests}, &hacore.CommandError{Code: "unknown_error"}, "guests", true, 2},
		"lost, nothing stored":    {none, none, lost, "", false, 2},
		"lost, another field":     {none, []map[string]any{other}, lost, "", true, 2},
		"lost, another helper":    {none, []map[string]any{kitchen}, lost, "", true, 2},
		"lost, two match":         {none, []map[string]any{guests, guests2}, lost, "", true, 2},
		"lost, list unreadable":   {none, nil, lost, "", true, 2},
		"never sent":              {none, []map[string]any{guests}, fmt.Errorf("connect to core: %w: refused", hacore.ErrNotSent), "", false, 1},
		"refused, nothing stored": {none, none, &hacore.CommandError{Code: "invalid_format"}, "", false, 2},
	}
	tool := toolNamed(t, "input_boolean_create")
	for name, row := range rows {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			core := &listsCore{lists: [][]map[string]any{row.before, row.after}, create: row.create}
			plan, err := tool.Plan(context.Background(), core, json.RawMessage(`{"name":"Guests","icon":"mdi:account"}`))
			if err != nil {
				t.Fatal(err)
			}
			core.listed = 0 // the plan reads the list as well
			_, _, err = plan.Apply(context.Background(), core)
			var unconfirmed *catalog.Unconfirmed
			if got := errors.As(err, &unconfirmed); got != row.unconfirmed || err == nil {
				t.Fatalf("unconfirmed = %t, want %t: %v", got, row.unconfirmed, err)
			}
			if unconfirmed != nil && unconfirmed.Key != row.key {
				t.Fatalf("key %q, want %q: %v", unconfirmed.Key, row.key, err)
			}
			if core.listed != row.listed {
				t.Fatalf("the list was read %d times, want %d", core.listed, row.listed)
			}
		})
	}
}

// toolNamed is the catalogue's tool of the name.
func toolNamed(t *testing.T, name string) catalog.Tool {
	t.Helper()
	tools := catalog.All()
	for i := range tools {
		if tools[i].Name == name {
			return tools[i]
		}
	}
	t.Fatalf("no tool %s", name)
	return catalog.Tool{}
}

// A helper create whose answer is lost and whose list then holds no new
// helper stored nothing: its error says the write was not made, so that the
// gate records an error, not an unknown outcome. The control: a new helper
// as asked for is the create's, unconfirmed under its id.
func TestAHelperCreateThatStoredNothingIsNotWritten(t *testing.T) {
	t.Parallel()
	lost := errors.New("read answer to input_boolean/create: context deadline exceeded")
	guests := map[string]any{"id": "guests", "name": "Guests"}
	tool := toolNamed(t, "input_boolean_create")
	for name, row := range map[string]struct {
		after   []map[string]any
		written bool
	}{
		"nothing stored":      {[]map[string]any{}, false},
		"stored as asked for": {[]map[string]any{guests}, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			core := &listsCore{lists: [][]map[string]any{{}, row.after}, create: lost}
			plan, err := tool.Plan(context.Background(), core, json.RawMessage(`{"name":"Guests"}`))
			if err != nil {
				t.Fatal(err)
			}
			core.listed = 0 // the plan reads the list as well
			_, _, err = plan.Apply(context.Background(), core)
			var notWritten *catalog.NotWritten
			var unconfirmed *catalog.Unconfirmed
			switch {
			case !errors.Is(err, lost):
				t.Fatalf("the create's own error is not kept: %v", err)
			case row.written && (!errors.As(err, &unconfirmed) || unconfirmed.Key != "guests" || errors.As(err, &notWritten)):
				t.Fatalf("a create that stored its helper: %v", err)
			case !row.written && !errors.As(err, &notWritten):
				t.Fatalf("a create that stored nothing is not NotWritten: %v", err)
			}
		})
	}
}

func (*listsCore) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}
