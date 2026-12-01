// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package resolve

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// NameKind is one list of a selector, named as the rule text names it.
type NameKind string

// The kinds of names, one per list of rules.Selector.
const (
	NameEntities         NameKind = "entities"
	NameDomains          NameKind = "domains"
	NameDevices          NameKind = "devices"
	NameAreas            NameKind = "areas"
	NameFloors           NameKind = "floors"
	NameLabels           NameKind = "labels"
	NameDeviceClasses    NameKind = "device_classes"
	NameIntegrations     NameKind = "integrations"
	NameEntityCategories NameKind = "entity_categories"
)

// NameKinds are every kind of name.
var NameKinds = []NameKind{
	NameEntities, NameDomains, NameDevices, NameAreas, NameFloors, NameLabels,
	NameDeviceClasses, NameIntegrations, NameEntityCategories,
}

// Name is a value a selector can hold, what Home Assistant calls it, and
// the number of entities a selector holding only that value would match.
// Name is Home Assistant's text: untrusted, shown, never decided on; empty
// where the value has no name of its own (a domain, a device class).
type Name struct {
	ID    string
	Name  string
	Count int
}

// ReadNames reads the values of one kind that Home Assistant knows, sorted
// by name, then id. Entities are resolved as a decision resolves them, so
// the count is what a rule selecting that value would match; an entity
// that cannot be resolved is left out of the counts. Floors and labels are
// read from their registries, so one that nothing carries is listed with
// no entities.
func ReadNames(ctx context.Context, core Core, app string, kind NameKind) ([]Name, error) {
	if !slices.Contains(NameKinds, kind) {
		return nil, fmt.Errorf("no kind of name %q", kind)
	}
	ids, err := Entities(ctx, core)
	if err != nil {
		return nil, err
	}
	snap, err := ReadSnapshot(ctx, core, app, ids)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	switch kind {
	case NameAreas:
		for _, a := range snap.reg.areas {
			names[a.ID] = a.Name
		}
	case NameDevices:
		for _, d := range snap.reg.devices {
			names[d.ID] = cmp.Or(deref(d.NameByUser), deref(d.Name))
		}
	case NameFloors, NameLabels:
		if names, err = ReadRegistryNames(ctx, core, kind); err != nil {
			return nil, err
		}
	case NameEntities:
		for _, id := range ids {
			names[id] = ""
			if e := snap.entries[id]; e != nil {
				names[id] = cmp.Or(deref(e.Name), deref(e.OriginalName))
			}
		}
	default:
	}
	counts := map[string]int{}
	for _, id := range ids {
		t, err := snap.Entity(id)
		if err != nil {
			continue
		}
		for _, v := range valuesOf(kind, t) {
			if v != "" {
				counts[v]++
			}
		}
	}
	for v := range counts {
		if _, ok := names[v]; !ok {
			names[v] = ""
		}
	}
	out := make([]Name, 0, len(names))
	for id, name := range names {
		out = append(out, Name{ID: id, Name: name, Count: counts[id]})
	}
	slices.SortFunc(out, func(a, b Name) int {
		return cmp.Or(cmp.Compare(strings.ToLower(cmp.Or(a.Name, a.ID)), strings.ToLower(cmp.Or(b.Name, b.ID))), cmp.Compare(a.ID, b.ID))
	})
	return out, nil
}

// valuesOf returns the values of the kind an entity carries, as a selector
// of that kind reads them.
func valuesOf(kind NameKind, t rules.Target) []string {
	switch kind {
	case NameEntities:
		return []string{t.ID}
	case NameDomains:
		domain, _, _ := strings.Cut(t.ID, ".")
		return []string{domain}
	case NameDevices:
		return t.Devices
	case NameAreas:
		return []string{t.Area}
	case NameFloors:
		return []string{t.Floor}
	case NameLabels:
		return t.Labels
	case NameDeviceClasses:
		return []string{t.DeviceClass}
	case NameIntegrations:
		return []string{t.Integration}
	case NameEntityCategories:
		return []string{t.EntityCategory}
	}
	return nil
}

// ReadRegistryNames reads the floors or the labels Home Assistant knows,
// each id with its name. Every item carries both
// (components/config/floor_registry.py:163-166, label_registry.py:136-137
// @cb180946f06).
func ReadRegistryNames(ctx context.Context, core Core, kind NameKind) (map[string]string, error) {
	command, key := "config/floor_registry/list", "floor_id"
	switch kind {
	case NameFloors:
	case NameLabels:
		command, key = "config/label_registry/list", "label_id"
	default:
		return nil, fmt.Errorf("no registry of names for %q", kind)
	}
	var items []map[string]any // wire-decoded JSON before the two fields are taken
	if err := core.Call(ctx, command, nil, &items); err != nil {
		return nil, fmt.Errorf("read %s: %w", command, err)
	}
	names := make(map[string]string, len(items))
	for _, item := range items {
		id, _ := item[key].(string)
		name, _ := item["name"].(string)
		if id != "" {
			names[id] = name
		}
	}
	return names, nil
}
