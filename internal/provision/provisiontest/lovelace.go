// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package provisiontest

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
)

// lovelaceCommand answers the dashboards' commands as Core does at
// 7cabde12812:
//
//   - lovelace/dashboards/list gives every dashboard, storage and YAML
//     (components/lovelace/dashboard.py:326-342);
//   - lovelace/dashboards/create refuses a url_path without a hyphen
//     (dashboard.py:291-294) or one taken (:296-301), files the dashboard
//     under its url_path slugified (helpers/collection.py:96-106) in
//     storage mode, and answers the item;
//   - lovelace/dashboards/update merges the fields into the item, an icon
//     null removing it (dashboard.py:312-320); delete removes the item and
//     its configuration (components/lovelace/__init__.py:193-195); both
//     find the item by its id, else not_found, and never a YAML dashboard;
//   - lovelace/config answers the configuration or config_not_found
//     (websocket.py:44-66); lovelace/config/save replaces it whole
//     (dashboard.py:156) and is refused for a YAML dashboard (:73-75).
//
// A lovelace/config command without a url_path string, or with force, is
// counted in Unnamed and refused. Called with Mu held.
func (h *Home) lovelaceCommand(commandType string, raw json.RawMessage) (result, errorCode string) {
	// Wire-decoded JSON: the fields of a lovelace command.
	var msg map[string]any
	_ = json.Unmarshal(raw, &msg)
	if h.DashboardConfigs == nil {
		h.DashboardConfigs = map[string]string{}
	}
	if strings.HasPrefix(commandType, "lovelace/config") {
		return h.lovelaceConfig(commandType, msg)
	}
	switch commandType {
	case "lovelace/dashboards/list":
		items := make([]json.RawMessage, 0, len(h.Dashboards))
		for _, path := range slices.Sorted(maps.Keys(h.Dashboards)) {
			items = append(items, json.RawMessage(h.Dashboards[path]))
		}
		out, _ := json.Marshal(items)
		return string(out), ""
	case "lovelace/dashboards/create":
		path, _ := msg["url_path"].(string)
		if !strings.Contains(path, "-") {
			return "", "invalid_format"
		}
		if _, taken := h.Dashboards[path]; taken {
			return "", "home_assistant_error"
		}
		delete(msg, "type")
		delete(msg, "id")
		msg["id"] = strings.ReplaceAll(path, "-", "_")
		msg["mode"] = "storage"
		item, _ := json.Marshal(msg)
		h.Dashboards[path] = string(item)
		return string(item), ""
	case "lovelace/dashboards/update", "lovelace/dashboards/delete":
		return h.lovelaceItem(commandType, msg)
	}
	return "", "unknown_command"
}

// dashboard returns the listed dashboard of the url_path.
func (h *Home) dashboard(path string) (map[string]any, bool) {
	raw, ok := h.Dashboards[path]
	if !ok {
		return nil, false
	}
	var item map[string]any
	_ = json.Unmarshal([]byte(raw), &item)
	return item, true
}

// lovelaceConfig answers lovelace/config and lovelace/config/save.
// Called with Mu held.
func (h *Home) lovelaceConfig(commandType string, msg map[string]any) (result, errorCode string) {
	path, ok := msg["url_path"].(string)
	if _, force := msg["force"]; !ok || path == "" || force {
		h.Unnamed++
		return "", "invalid_format"
	}
	dashboard, listed := h.dashboard(path)
	switch {
	case !listed:
		return "", "config_not_found"
	case commandType == "lovelace/config":
		config, ok := h.DashboardConfigs[path]
		h.ConfigReads++
		if h.OnConfigRead != nil {
			h.OnConfigRead(h, h.ConfigReads)
		}
		if !ok {
			return "", "config_not_found"
		}
		return config, ""
	case commandType == "lovelace/config/save":
		if dashboard["mode"] != "storage" {
			return "", "error"
		}
		config, _ := json.Marshal(msg["config"])
		h.DashboardConfigs[path] = string(config)
		return "null", ""
	}
	return "", "unknown_command"
}

// lovelaceItem answers lovelace/dashboards/update and delete. Called with
// Mu held.
func (h *Home) lovelaceItem(commandType string, msg map[string]any) (result, errorCode string) {
	id, _ := msg["dashboard_id"].(string)
	for path, raw := range h.Dashboards {
		var item map[string]any
		_ = json.Unmarshal([]byte(raw), &item)
		if item["id"] != id || item["mode"] != "storage" {
			continue
		}
		if commandType == "lovelace/dashboards/delete" {
			delete(h.Dashboards, path)
			delete(h.DashboardConfigs, path)
			return "null", ""
		}
		for key, value := range msg {
			switch key {
			case "type", "id", "dashboard_id":
			case "icon":
				if value == nil {
					delete(item, "icon")
					continue
				}
				item[key] = value
			default:
				item[key] = value
			}
		}
		out, _ := json.Marshal(item)
		h.Dashboards[path] = string(out)
		return string(out), ""
	}
	return "", "not_found"
}
