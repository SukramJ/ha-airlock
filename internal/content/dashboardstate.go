// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content

import (
	"encoding/json"
	"maps"
)

// A dashboard's state, as the tools record it and the gate checks it, is
// the panel and its configuration together:
//
//	{"dashboard": {"url_path", "title", "icon", "show_in_sidebar", "require_admin"},
//	 "config": <the configuration, or null where Home Assistant holds none>}
//
// Core keeps the two apart (components/lovelace/__init__.py:250-256,
// dashboard.py:146-159 @7cabde12812), and every tool records both, so that
// one check governs a creation, a save, a change of the panel and a
// deletion alike, and an undo compares the whole.

// dashboardPanelKeys are the panel's fields a state holds. id and mode are
// not among them: the id is read from the list in the call that needs it
// (ADR 0017, decision 11), and only a dashboard in storage mode is ever
// recorded (decision 8).
var dashboardPanelKeys = []string{"url_path", "title", "icon", "show_in_sidebar", "require_admin"}

// DashboardState reads a dashboard's state as a tool records it and says
// which entities its configuration names, with places below "config". The
// configuration passes Dashboard, the stored form; null is a dashboard
// without one, which names nothing.
func DashboardState(state json.RawMessage) (Named, *Refusal) {
	return dashboardWhole(state, Dashboard)
}

// DashboardView reads what dashboard_get returns, the same shape as a
// state with the configuration in the form a client writes, and says which
// entities it names. It passes only what DashboardConfig composes, so that
// what a client reads is what it could have written.
//
// dashboard_get passes a stored form it could not give back as a client's
// as text. Text is never passed; its refusal is the reason the stored form
// was not read, so that the audit record names it.
func DashboardView(view json.RawMessage) (Named, *Refusal) {
	return dashboardWhole(view, func(client json.RawMessage) (Named, *Refusal) {
		if kind(client) == '"' {
			var stored string
			if err := json.Unmarshal(client, &stored); err == nil {
				if _, r := DashboardClient(json.RawMessage(stored)); r != nil {
					return Named{}, r
				}
			}
			return Named{}, &Refusal{Reason: "the stored configuration is not read as a client's"}
		}
		_, named, r := DashboardConfig(client)
		return named, r
	})
}

// DashboardClient returns a stored configuration in the form a client
// writes, once Dashboard has read it whole; the refusal otherwise.
func DashboardClient(stored json.RawMessage) (json.RawMessage, *Refusal) {
	if _, r := Dashboard(stored); r != nil {
		return nil, r
	}
	return decomposeDashboard(stored)
}

func dashboardWhole(state json.RawMessage, config func(json.RawMessage) (Named, *Refusal)) (Named, *Refusal) {
	top, err := object(state)
	if err != nil {
		return Named{}, &Refusal{Reason: "a dashboard's state is a JSON object of dashboard and config"}
	}
	if r := dashOnlyKeys("", top, "dashboard", "config"); r != nil {
		return Named{}, r
	}
	if r := dashboardPanel(top["dashboard"]); r != nil {
		return Named{}, r
	}
	raw, ok := top["config"]
	if !ok {
		return Named{}, &Refusal{Place: "config", Reason: "a dashboard's state holds its config, null where there is none"}
	}
	if kind(raw) == 'n' {
		return Named{Places: newPlaces()}, nil
	}
	named, r := config(raw)
	if r != nil {
		return Named{}, &Refusal{Place: dashAt("config", r.Place), Reason: r.Reason}
	}
	return Named{
		Control: named.Control, Read: named.Read,
		Places: Places{Control: underConfig(named.Places.Control), Read: underConfig(named.Places.Read)},
	}, nil
}

// dashboardPanel checks the panel's fields of a state: what Core's list
// gives a dashboard in storage mode (components/lovelace/const.py:72-77,
// :88-96 @7cabde12812), and nothing else.
func dashboardPanel(raw json.RawMessage) *Refusal {
	const place = "dashboard"
	fields, err := object(raw)
	if err != nil {
		return &Refusal{Place: place, Reason: "the dashboard is a JSON object of its panel's fields"}
	}
	if r := dashOnlyKeys(place, fields, dashboardPanelKeys...); r != nil {
		return r
	}
	for _, key := range []string{"url_path", "title"} {
		if kind(fields[key]) != '"' {
			return &Refusal{Place: dashAt(place, key), Reason: key + " is a string"}
		}
	}
	if icon, ok := fields["icon"]; ok && kind(icon) != '"' {
		return &Refusal{Place: dashAt(place, "icon"), Reason: "icon is a string"}
	}
	for _, key := range []string{"show_in_sidebar", "require_admin"} {
		if k := kind(fields[key]); k != 't' && k != 'f' {
			return &Refusal{Place: dashAt(place, key), Reason: key + " is true or false"}
		}
	}
	return nil
}

// underConfig places every entity below the state's config.
func underConfig(places map[string]string) map[string]string {
	out := make(map[string]string, len(places))
	for id, place := range maps.All(places) {
		out[id] = dashAt("config", place)
	}
	return out
}
