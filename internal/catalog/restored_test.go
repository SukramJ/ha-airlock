// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
)

// entryCore answers config/entity_registry/get with one registry entry.
type entryCore struct {
	// entry is wire-decoded JSON, as Core answers it.
	entry map[string]any
}

func (c entryCore) Call(_ context.Context, _ string, _, out any) error { //nolint:revive // command-specific JSON: any is the encoding/json contract
	raw, _ := json.Marshal(c.entry)
	return json.Unmarshal(raw, out)
}

func (entryCore) Do(context.Context, string, string, string, any, any) error { //nolint:revive // endpoint-specific JSON: any is the encoding/json contract
	return nil
}

// A creation's read-back names every field of the entry that is not what
// Core gives an entry it restores nothing into, and no other: one row per
// field, beside a fresh entry as Core 2026.12 answers it and as an older
// Core does.
func TestReadBackNamesEveryRestoredField(t *testing.T) {
	t.Parallel()
	fresh := map[string]any{
		"entity_id": "script.night", "id": "new", "labels": []any{}, "area_id": nil, "name": nil, "icon": nil,
		"aliases": []any{nil}, "categories": map[string]any{}, "device_class": nil, "disabled_by": nil, "hidden_by": nil,
		"options": map[string]any{"conversation": map[string]any{"should_expose": false}},
	}
	tool, _ := catalog.Lookup("script_create")
	change, err := tool.Plan(context.Background(), nil, json.RawMessage(`{"object_id":"night","name":"Night","sequence":[{"action":"light.turn_on","target":{"entity_id":"light.a"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]map[string]any{
		"":             {},
		"older core":   {"aliases": []any{}},
		"entity_id":    {"entity_id": "script.old"},
		"labels":       {"labels": []any{"airlock"}},
		"area_id":      {"area_id": "kitchen"},
		"name":         {"name": "Old"},
		"icon":         {"icon": "mdi:flask"},
		"aliases":      {"aliases": []any{nil, "Old"}},
		"categories":   {"categories": map[string]any{"script": "c1"}},
		"device_class": {"device_class": "presence"},
		"disabled_by":  {"disabled_by": "user"},
		"hidden_by":    {"hidden_by": "user"},
	}
	for field, over := range rows {
		entry := maps.Clone(fresh)
		maps.Copy(entry, over)
		object, _ := entry["entity_id"].(string)
		got, err := change.Restored(context.Background(), entryCore{entry}, object)
		want := []string{field}
		if field == "" || field == "older core" {
			want = nil
		}
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%s: restored = %v (%v), want %v", field, got, err, want)
		}
	}
}

func (entryCore) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}
