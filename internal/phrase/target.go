// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package phrase

import "strings"

// Target is the state a scene sets on a lock, a cover or an alarm panel,
// and the position and tilt it sets on a cover beside it: the numbers as
// written, empty where it sets none (ADR 0026, decision 5).
type Target struct {
	State, Position, Tilt string
}

// Set is a Target with the entity it is set on.
type Set struct {
	Object string
	To     Target
}

// stateWords are the server's words for the states Core reproduces on a
// lock, a cover and an alarm panel (components/lock/reproduce_state.py:
// 16-23, components/cover/reproduce_state.py, components/
// alarm_control_panel/reproduce_state.py:16-24 @4bd327bcfb7). A state on
// the way to another calls the service of that other.
var stateWords = map[string][2]string{
	"locked":              {"locked", "verriegelt"},
	"locking":             {"locked", "verriegelt"},
	"unlocked":            {"unlocked", "entriegelt"},
	"unlocking":           {"unlocked", "entriegelt"},
	"open":                {"open", "offen"},
	"opening":             {"open", "offen"},
	"closed":              {"closed", "geschlossen"},
	"closing":             {"closed", "geschlossen"},
	"disarmed":            {"disarmed", "unscharf"},
	"armed_home":          {"armed, home", "scharf, zu Hause"},
	"armed_away":          {"armed, away", "scharf, abwesend"},
	"armed_night":         {"armed, night", "scharf, Nacht"},
	"armed_vacation":      {"armed, vacation", "scharf, Urlaub"},
	"armed_custom_bypass": {"armed, custom bypass", "scharf, eigene Auswahl"},
	"triggered":           {"triggered", "ausgelöst"},
}

// In renders the target in the language l; a state without a word is said
// as written.
func (t Target) In(l Language) string {
	out := said(stateWords, t.State, l)
	if out == "" {
		out = Value{Kind: Option, Text: t.State}.In(l)
	}
	position, tilt := ", position ", ", tilt "
	if l == German {
		position, tilt = ", Position ", ", Neigung "
	}
	if t.Position != "" {
		out += position + Value{Kind: Percent, Text: t.Position}.In(l)
	}
	if t.Tilt != "" {
		out += tilt + Value{Kind: Percent, Text: t.Tilt}.In(l)
	}
	return out
}

// Sets is what a sentence adds where the call sets states the owner is to
// be shown; empty for none.
func Sets(sets []Set, l Language) string {
	if len(sets) == 0 {
		return ""
	}
	said := make([]string, 0, len(sets))
	for _, s := range sets {
		if l == German {
			said = append(said, s.Object+" auf: "+s.To.In(l))
		} else {
			said = append(said, s.Object+" to: "+s.To.In(l))
		}
	}
	if l == German {
		return ". Gesetzt wird " + strings.Join(said, "; ")
	}
	return ". It sets " + strings.Join(said, "; ")
}
