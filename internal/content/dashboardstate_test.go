// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content

import (
	"encoding/json"
	"strings"
	"testing"
)

const statePanel = `{"url_path":"airlock-a","title":"A","icon":"mdi:flash","show_in_sidebar":true,"require_admin":false}`

func stateOf(config string) json.RawMessage {
	return json.RawMessage(`{"dashboard":` + statePanel + `,"config":` + config + `}`)
}

func TestDashboardStateNamesTheEntitiesOfItsConfigBelowConfig(t *testing.T) {
	stored, _, r := DashboardConfig(json.RawMessage(plainDashboard))
	if r != nil {
		t.Fatal(r)
	}
	named, refusal := DashboardState(stateOf(string(stored)))
	if refusal != nil {
		t.Fatalf("refused: %v", refusal)
	}
	if got := named.Places.Control["light.desk"]; got != "config.views[0].sections[0].cards[1].control" {
		t.Errorf("control place = %q", got)
	}
	if len(named.Read) != 4 {
		t.Errorf("read = %v", named.Read)
	}
	// A dashboard without a configuration names nothing.
	if named, refusal := DashboardState(stateOf("null")); refusal != nil || len(named.Read)+len(named.Control) != 0 {
		t.Errorf("no configuration: %+v, %v", named, refusal)
	}
}

func TestDashboardStateRefusesWhatItDoesNotHold(t *testing.T) {
	stored, _, r := DashboardConfig(json.RawMessage(plainDashboard))
	if r != nil {
		t.Fatal(r)
	}
	for name, c := range map[string]struct {
		state json.RawMessage
		place string
	}{
		"not an object":    {json.RawMessage(`[]`), ""},
		"no config":        {json.RawMessage(`{"dashboard":` + statePanel + `}`), "config"},
		"another key":      {json.RawMessage(`{"dashboard":` + statePanel + `,"config":null,"resources":[]}`), "resources"},
		"panel key":        {json.RawMessage(`{"dashboard":{"url_path":"a-b","title":"A","show_in_sidebar":true,"require_admin":false,"mode":"yaml"},"config":null}`), "dashboard.mode"},
		"panel title":      {json.RawMessage(`{"dashboard":{"url_path":"a-b","title":1,"show_in_sidebar":true,"require_admin":false},"config":null}`), "dashboard.title"},
		"panel flag":       {json.RawMessage(`{"dashboard":{"url_path":"a-b","title":"A","show_in_sidebar":"yes","require_admin":false},"config":null}`), "dashboard.show_in_sidebar"},
		"client form":      {stateOf(plainDashboard), "config"},
		"custom card":      {stateOf(`{"views":[{"type":"masonry","cards":[{"type":"custom:x"}]}]}`), "config.views[0].cards[0]"},
		"config as string": {stateOf(`"views: []"`), "config"},
	} {
		_, refusal := DashboardState(c.state)
		if refusal == nil || !strings.HasPrefix(refusal.Place, c.place) {
			t.Errorf("%s: %v, want a refusal at %q", name, refusal, c.place)
		}
	}
	// The control: the same state with the stored form passes.
	if _, refusal := DashboardState(stateOf(string(stored))); refusal != nil {
		t.Errorf("control: %v", refusal)
	}
}

// What a read returns is the form a client writes: DashboardClient gives
// it back from the stored form, and DashboardView passes it and refuses
// the stored form.
func TestDashboardViewPassesTheClientsFormOnly(t *testing.T) {
	stored, _, r := DashboardConfig(json.RawMessage(plainDashboard))
	if r != nil {
		t.Fatal(r)
	}
	client, refusal := DashboardClient(stored)
	if refusal != nil {
		t.Fatalf("client form: %v", refusal)
	}
	again, _, r := DashboardConfig(client)
	if r != nil || string(again) != string(stored) {
		t.Errorf("the client form composes to %s (%v), want %s", again, r, stored)
	}
	if _, refusal := DashboardView(stateOf(string(client))); refusal != nil {
		t.Errorf("the client form: %v", refusal)
	}
	if _, refusal := DashboardView(stateOf(string(stored))); refusal == nil {
		t.Error("the stored form passed as a client's")
	}
	if _, refusal := DashboardClient(json.RawMessage(`{"views":[{"type":"masonry","cards":[{"type":"custom:x"}]}]}`)); refusal == nil {
		t.Error("a custom card was given back")
	}
}
