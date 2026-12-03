// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
)

// A creation under the key of a deleted entity takes its registry entry
// back: Core pops the deleted entry by domain, platform and unique id and
// restores its labels, area, device class, entity id and the rest
// (helpers/entity_registry.py:1689-1712 @cb180946f06), measured for a
// script and a helper on the owner's instance (notes/script-key-restore-
// fact-note.md). A client chooses a script's key and a helper's name, so a
// creation could land with what the owner's rules select on and the
// approval never showed. The gate reads the entry back after the write and
// takes back a creation that did not land fresh.

// freshEntry says whether the value of a registry entry's key is what
// Core gives an entry it restores nothing into (helpers/entity_registry.py:
// 1713-1723 @cb180946f06): no labels, area, device class, name or icon, no
// categories, the aliases [COMPUTED_NAME], which config/entity_registry/get
// answers [null] (:116-118, :435), and neither disabled_by nor hidden_by,
// which a script or a helper is created without. A key that is absent is
// fresh: an older Core may not answer it.
func freshEntry(key string, value json.RawMessage) bool {
	v := bytes.TrimSpace(value)
	if len(v) == 0 || bytes.Equal(v, []byte("null")) {
		return true
	}
	switch key {
	case "labels":
		var labels []string
		return json.Unmarshal(v, &labels) == nil && len(labels) == 0
	case "categories":
		var categories map[string]json.RawMessage
		return json.Unmarshal(v, &categories) == nil && len(categories) == 0
	case "aliases":
		// An entry written before aliases_v2 holds [] (:1040-1047).
		var aliases []*string
		return json.Unmarshal(v, &aliases) == nil && (len(aliases) == 0 || len(aliases) == 1 && aliases[0] == nil)
	}
	return false
}

// restoredKeys are the keys of a registry entry that count when it is read
// back: every key of attachedKeys Core restores but the registry id, which
// is new either way, and the options, which a fresh entry may carry too
// (helpers/entity_registry.py:1710-1712 @cb180946f06); and the device
// class, which Core restores (:1696) and the rules select on.
func restoredKeys() []string {
	keys := slices.DeleteFunc(slices.Clone(attachedKeys), func(k string) bool { return k == "id" || k == "options" || k == "entity_id" })
	return append(keys, "device_class")
}

// restoredReader is a creation's Restored for an entity of the domain and
// the platform filed under the key key returns once Apply has run. The
// entity that stands for it is the one Apply returned, or, where that is
// empty, the one the entity registry lists for the key; where it lists
// none, nothing was registered and nothing is restored. The entry is read
// with config/entity_registry/get, whose answer carries the device class
// and the aliases the list leaves out (helpers/entity_registry.py:404-425,
// :428-442 @cb180946f06). expected is the entity id a fresh entry gets,
// empty where Core chooses it from a name.
func restoredReader(domain, platform string, key, expected func() string) func(ctx context.Context, core Core, object string) ([]string, error) {
	return func(ctx context.Context, core Core, object string) ([]string, error) {
		if object == "" {
			k := key()
			if k == "" {
				return nil, nil
			}
			var entries []editorEntry
			if err := core.Call(ctx, "config/entity_registry/list", nil, &entries); err != nil {
				return nil, fmt.Errorf("config/entity_registry/list: %w", err)
			}
			for i := range entries {
				if entries[i].of(domain, platform) && entries[i].UniqueID == k {
					object = entries[i].EntityID
				}
			}
			if object == "" {
				return nil, nil
			}
		}
		var entry map[string]json.RawMessage
		if err := core.Call(ctx, "config/entity_registry/get", map[string]string{"entity_id": object}, &entry); err != nil {
			return nil, fmt.Errorf("config/entity_registry/get: %w", err)
		}
		var out []string
		if want := expected(); want != "" && object != want {
			out = append(out, "entity_id")
		}
		for _, k := range restoredKeys() {
			if !freshEntry(k, entry[k]) {
				out = append(out, k)
			}
		}
		slices.Sort(out)
		return out, nil
	}
}
