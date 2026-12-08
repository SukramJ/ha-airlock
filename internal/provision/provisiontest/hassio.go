// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package provisiontest

import (
	"encoding/json"
	"slices"
	"strings"
)

// Hassio stands in for the Supervisor's integration in Core as far as the
// reads of the Apps reach it: the devices of the Apps and of Core, their
// update entities and the Apps' running sensors in the entity registry,
// their states, and the release notes. Built as Core builds them
// (components/hassio/coordinator.py:1114-1132, entity.py:100-102, :213,
// update.py:63-90, binary_sensor.py:37-47; update/__init__.py:125-174
// @7cabde12812). It answers those commands whole: a test that sets it
// cans none of them.
type Hassio struct {
	Apps []App
	// CoreVersion and CoreLatest are Core's installed and latest version.
	CoreVersion, CoreLatest string
}

// App is one installed App.
type App struct {
	Slug, Name, Repository string
	// Version is the installed version, Latest the newest; an update is
	// available where they differ.
	Version, Latest string
	// Running, when not nil, is the state of the App's running sensor,
	// enabled; nil leaves it disabled, as Core creates it.
	Running *bool
	// ReleaseNotes are what update/release_notes answers for the App's
	// update entity.
	ReleaseNotes string
}

// UpdateEntity is the entity id of the App's update entity.
func (a App) UpdateEntity() string { return "update." + a.Slug + "_update" }

func (a App) sensor() string { return "binary_sensor." + a.Slug + "_running" }

const coreUpdate = "update.home_assistant_core_update"

// The supported features of Core's update entity,
// INSTALL|SPECIFIC_VERSION|BACKUP|PROGRESS, and of an App's,
// INSTALL|BACKUP|RELEASE_NOTES|PROGRESS (components/hassio/update.py:109-114,
// :429-433; update/const.py:34-41 @7cabde12812).
const (
	coreFeatures = 15
	appFeatures  = 29
)

// hassioCommand answers the commands the stand-in takes; handled is false
// for any other.
func (h *Home) hassioCommand(commandType string, raw json.RawMessage) (result, errorCode string, handled bool) {
	hs := h.Hassio
	switch commandType {
	case "config/device_registry/list":
		devices := make([]map[string]any, 0, 1+len(hs.Apps))
		devices = append(devices, map[string]any{
			"id": "dev-core", "identifiers": [][]string{{"hassio", "core"}}, "model": "Home Assistant Core",
			"name": "Home Assistant Core", "sw_version": hs.CoreVersion, "labels": []string{}, "area_id": nil,
		})
		for _, a := range hs.Apps {
			devices = append(devices, map[string]any{
				"id": "dev-" + a.Slug, "identifiers": [][]string{{"hassio", a.Slug}}, "model": "Home Assistant App",
				"name": a.Name, "name_by_user": nil, "sw_version": a.Version, "manufacturer": a.Repository,
				"labels": []string{}, "area_id": nil,
			})
		}
		return marshal(devices), "", true
	case "config/entity_registry/list":
		return marshal(hs.entries()), "", true
	case "config/entity_registry/get":
		// An entity of the stand-in is answered by it; any other is left to
		// the Home's canned answer.
		var asked struct {
			EntityID string `json:"entity_id"`
		}
		_ = json.Unmarshal(raw, &asked)
		for _, e := range hs.entries() {
			if e["entity_id"] == asked.EntityID {
				return marshal(e), "", true
			}
		}
		return "", "", false
	case "config/entity_registry/get_entries":
		var asked struct {
			EntityIDs []string `json:"entity_ids"`
		}
		_ = json.Unmarshal(raw, &asked)
		// Core answers every id asked about, null where it holds no entry
		// (components/config/entity_registry.py:151-175 @78677c03648).
		got := map[string]any{}
		for _, id := range asked.EntityIDs {
			got[id] = nil
		}
		for _, e := range hs.entries() {
			if id, _ := e["entity_id"].(string); slices.Contains(asked.EntityIDs, id) {
				got[id] = e
			}
		}
		return marshal(got), "", true
	case "get_states":
		states := []map[string]any{update(coreUpdate, "Home Assistant Core", hs.CoreVersion, hs.CoreLatest, coreFeatures)}
		for _, a := range hs.Apps {
			states = append(states, update(a.UpdateEntity(), a.Name, a.Version, a.Latest, appFeatures))
			if a.Running != nil {
				state := "off"
				if *a.Running {
					state = "on"
				}
				states = append(states, map[string]any{"entity_id": a.sensor(), "state": state, "attributes": map[string]any{}})
			}
		}
		return marshal(states), "", true
	case "update/release_notes":
		var asked struct {
			EntityID string `json:"entity_id"`
		}
		_ = json.Unmarshal(raw, &asked)
		for _, a := range hs.Apps {
			if a.UpdateEntity() == asked.EntityID {
				return marshal(map[string]any{"release_notes": a.ReleaseNotes, "messages": []any{}}), "", true
			}
		}
		if asked.EntityID == coreUpdate {
			// Core's update entity offers no release notes
			// (components/hassio/update.py:429-433 @7cabde12812).
			return "", "not_supported", true
		}
		return "", "not_found", true
	}
	return "", "", false
}

// entries are the registry entries of the update entities and of the
// running sensors, every one on its device.
func (hs *Hassio) entries() []map[string]any {
	entry := func(id, device, uniqueID string, disabled bool) map[string]any {
		e := map[string]any{
			"id": "entry-" + id, "entity_id": id, "device_id": device, "platform": "hassio", "unique_id": uniqueID,
			"labels": []string{}, "area_id": nil, "disabled_by": nil, "name": nil, "original_name": nil,
		}
		if disabled {
			e["disabled_by"] = "integration"
		}
		return e
	}
	out := make([]map[string]any, 0, 1+2*len(hs.Apps))
	out = append(out, entry(coreUpdate, "dev-core", "home_assistant_core_version_latest", false))
	for _, a := range hs.Apps {
		out = append(out,
			entry(a.UpdateEntity(), "dev-"+a.Slug, a.Slug+"_version_latest", false),
			entry(a.sensor(), "dev-"+a.Slug, a.Slug+"_state", a.Running == nil))
	}
	return out
}

// update is the state of an update entity. Core sets on where the latest
// version is newer than the installed one and not skipped
// (components/update/entity.py:324-355 @7cabde12812); the stand-in, which
// skips nothing, sets on where the two differ.
func update(id, title, installed, latest string, features int) map[string]any {
	state := "off"
	if !strings.EqualFold(installed, latest) {
		state = "on"
	}
	return map[string]any{"entity_id": id, "state": state, "attributes": map[string]any{
		"title": title, "installed_version": installed, "latest_version": latest, "in_progress": false,
		"supported_features": features,
	}}
}

func marshal(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}
