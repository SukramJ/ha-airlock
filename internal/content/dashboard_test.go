// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// plainDashboard is a client's dashboard with every card of the table.
const plainDashboard = `{"views":[
 {"type":"sections","title":"Home","path":"home","icon":"mdi:home","max_columns":4,"sections":[
  {"type":"grid","column_span":2,"cards":[
   {"type":"heading","heading":"Living","heading_style":"title","icon":"mdi:sofa"},
   {"type":"tile","entity":"light.desk","name":"Desk","color":"amber","vertical":true,"control":"toggle"},
   {"type":"tile","entity":"sensor.temperature"},
   {"type":"entities","title":"Climate","entities":[{"entity":"sensor.humidity","name":"Humidity","icon":"mdi:water"},{"entity":"light.desk"}]}
  ]}
 ]},
 {"type":"masonry","title":"More","cards":[{"type":"tile","entity":"switch.fan"}]}
]}`

func TestDashboardConfigNamesEveryEntityByItsUse(t *testing.T) {
	stored, named, r := DashboardConfig(json.RawMessage(plainDashboard))
	if r != nil {
		t.Fatalf("refused: %v", r)
	}
	wantRead := []string{"light.desk", "sensor.humidity", "sensor.temperature", "switch.fan"}
	if !reflect.DeepEqual(named.Read, wantRead) {
		t.Errorf("read = %v, want %v", named.Read, wantRead)
	}
	if !reflect.DeepEqual(named.Control, []string{"light.desk"}) {
		t.Errorf("control = %v, want [light.desk]", named.Control)
	}
	if got := named.Places.Control["light.desk"]; got != "views[0].sections[0].cards[1].control" {
		t.Errorf("control place = %q", got)
	}
	if got := named.Places.Read["sensor.humidity"]; got != "views[0].sections[0].cards[3].entities[0].entity" {
		t.Errorf("read place = %q", got)
	}
	again, r := Dashboard(stored)
	if r != nil {
		t.Fatalf("the composed form is refused when read back: %v", r)
	}
	if !reflect.DeepEqual(again, named) {
		t.Errorf("read back names %+v, composed %+v", again, named)
	}
}

func TestDashboardAcceptsTheEmptyConfigOfAnUndo(t *testing.T) {
	if _, r := Dashboard(json.RawMessage(`{"views":[]}`)); r != nil {
		t.Fatalf("refused: %v", r)
	}
}

// TestDashboardConfigWritesEveryActionKeyItself pins that a stored card
// carries every action key of its type, none outside a switch: a missing
// key is more-info in the frontend, whose dialog controls.
func TestDashboardConfigWritesEveryActionKeyItself(t *testing.T) {
	none := map[string]any{"action": "none"}
	toggle := map[string]any{"action": "toggle"}
	cases := []struct {
		name, card string
		path       func(map[string]any) map[string]any
		want       map[string]any
	}{
		{
			name: "heading", card: `{"type":"heading","heading":"x"}`,
			want: map[string]any{"tap_action": none},
		},
		{
			name: "tile shown", card: `{"type":"tile","entity":"sensor.x"}`,
			want: map[string]any{"tap_action": none, "hold_action": none, "double_tap_action": none, "icon_tap_action": none, "icon_hold_action": none, "icon_double_tap_action": none},
		},
		{
			name: "tile switched", card: `{"type":"tile","entity":"input_boolean.x","control":"toggle"}`,
			want: map[string]any{"tap_action": none, "hold_action": none, "double_tap_action": none, "icon_tap_action": toggle, "icon_hold_action": none, "icon_double_tap_action": none},
		},
		{
			name: "entities row", card: `{"type":"entities","entities":[{"entity":"sensor.x"}]}`,
			path: func(card map[string]any) map[string]any {
				return card["entities"].([]any)[0].(map[string]any)
			},
			want: map[string]any{"tap_action": none, "hold_action": none, "double_tap_action": none},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stored, _, r := DashboardConfig(json.RawMessage(`{"views":[{"type":"masonry","cards":[` + tc.card + `]}]}`))
			if r != nil {
				t.Fatalf("refused: %v", r)
			}
			var top map[string]any
			if err := json.Unmarshal(stored, &top); err != nil {
				t.Fatal(err)
			}
			card := top["views"].([]any)[0].(map[string]any)["cards"].([]any)[0].(map[string]any)
			at := card
			if tc.path != nil {
				at = tc.path(card)
			}
			got := map[string]any{}
			for _, key := range cardActionKeys {
				if v, ok := at[key]; ok {
					got[key] = v
				}
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("action keys = %v, want %v", got, tc.want)
			}
		})
	}
	stored, _, r := DashboardConfig(json.RawMessage(`{"views":[{"type":"masonry","cards":[{"type":"entities","entities":[{"entity":"sensor.x"}]}]}]}`))
	if r != nil {
		t.Fatal(r)
	}
	for _, want := range []string{`"show_header_toggle":false`, `"type":"simple-entity"`} {
		if !strings.Contains(string(stored), want) {
			t.Errorf("an entities card lacks %s: %s", want, stored)
		}
	}
}

// TestDashboardRefusesWhatItCannotRead pins that nothing outside the table
// is composed or read, and says where.
func TestDashboardRefusesWhatItCannotRead(t *testing.T) {
	view := func(cards string) string { return `{"views":[{"type":"masonry","cards":[` + cards + `]}]}` }
	cases := []struct {
		name, client, place string
	}{
		{"strategy at the top", `{"strategy":{"type":"original-states"}}`, "strategy"},
		{"resources at the top", `{"views":[],"resources":[{"url":"/local/x.js","type":"module"}]}`, "resources"},
		{"background", `{"views":[],"background":"x"}`, "background"},
		{"strategy in a view", `{"views":[{"type":"sections","strategy":{"type":"x"}}]}`, "views[0].strategy"},
		{"badges in a view", `{"views":[{"type":"masonry","badges":[]}]}`, "views[0].badges"},
		{"visible in a view", `{"views":[{"type":"masonry","visible":false}]}`, "views[0].visible"},
		{"cards in a sections view", `{"views":[{"type":"sections","cards":[]}]}`, "views[0].cards"},
		{"sections in a masonry view", `{"views":[{"type":"masonry","sections":[]}]}`, "views[0].sections"},
		{"view without type", `{"views":[{"cards":[]}]}`, "views[0].type"},
		{"strategy in a section", `{"views":[{"type":"sections","sections":[{"type":"grid","strategy":{}}]}]}`, "views[0].sections[0].strategy"},
		{"section of another type", `{"views":[{"type":"sections","sections":[{"type":"x"}]}]}`, "views[0].sections[0].type"},
		{"custom card", view(`{"type":"custom:button-card","entity":"light.x"}`), "views[0].cards[0].type"},
		{"unknown card", view(`{"type":"button","entity":"light.x"}`), "views[0].cards[0].type"},
		{"unknown key", view(`{"type":"tile","entity":"light.x","state_content":"x"}`), "views[0].cards[0].state_content"},
		{"visibility", view(`{"type":"tile","entity":"light.x","visibility":[]}`), "views[0].cards[0].visibility"},
		{"tap action from the client", view(`{"type":"tile","entity":"light.x","tap_action":{"action":"none"}}`), "views[0].cards[0].tap_action"},
		{"icon hold action from the client", view(`{"type":"tile","entity":"light.x","icon_hold_action":{"action":"none"}}`), "views[0].cards[0].icon_hold_action"},
		{"features", view(`{"type":"tile","entity":"light.x","features":[]}`), "views[0].cards[0].features"},
		{"row action from the client", view(`{"type":"entities","entities":[{"entity":"light.x","tap_action":{"action":"toggle"}}]}`), "views[0].cards[0].entities[0].tap_action"},
		{"row type from the client", view(`{"type":"entities","entities":[{"entity":"light.x","type":"toggle"}]}`), "views[0].cards[0].entities[0].type"},
		{"row as a string", view(`{"type":"entities","entities":["light.x"]}`), "views[0].cards[0].entities[0]"},
		{"template", view(`{"type":"heading","heading":"{{ states('x') }}"}`), "views[0].cards[0].heading"},
		{"template in a key", `{"views":[{"type":"masonry","{% x %}":1}]}`, "views[0].{% x %}"},
		{"entity of upper case", view(`{"type":"tile","entity":"light.X"}`), "views[0].cards[0].entity"},
		{"entity all", view(`{"type":"tile","entity":"all"}`), "views[0].cards[0].entity"},
		{"tile without entity", view(`{"type":"tile"}`), "views[0].cards[0].entity"},
		{"control on a lock", view(`{"type":"tile","entity":"lock.door","control":"toggle"}`), "views[0].cards[0].control"},
		{"control on a script", view(`{"type":"tile","entity":"script.x","control":"toggle"}`), "views[0].cards[0].control"},
		{"control other than toggle", view(`{"type":"tile","entity":"light.x","control":"more-info"}`), "views[0].cards[0].control"},
		{"control on a heading", view(`{"type":"heading","control":"toggle"}`), "views[0].cards[0].control"},
		{"colour outside the set", view(`{"type":"tile","entity":"light.x","color":"url(x)"}`), "views[0].cards[0].color"},
		{"name not a string", view(`{"type":"tile","entity":"light.x","name":{"type":"entity"}}`), "views[0].cards[0].name"},
		{"icon not mdi", view(`{"type":"tile","entity":"light.x","icon":"https://x/y.svg"}`), "views[0].cards[0].icon"},
		{"heading style outside the set", view(`{"type":"heading","heading_style":"x"}`), "views[0].cards[0].heading_style"},
		{"badges on a heading", view(`{"type":"heading","badges":[]}`), "views[0].cards[0].badges"},
		{"max_columns not whole", `{"views":[{"type":"sections","max_columns":1.5}]}`, "views[0].max_columns"},
		{"path with a slash", `{"views":[{"type":"masonry","path":"a/b"}]}`, "views[0].path"},
		{"empty entities card", view(`{"type":"entities","entities":[]}`), "views[0].cards[0].entities"},
		{"key given twice", `{"views":[],"views":[]}`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, r := DashboardConfig(json.RawMessage(tc.client))
			if r == nil {
				t.Fatal("composed")
			}
			if r.Place != tc.place {
				t.Errorf("place = %q (%s), want %q", r.Place, r.Reason, tc.place)
			}
		})
	}
}

// TestDashboardRefusesAStoredFormThatActsOtherwise pins that a stored
// configuration is read only when it is exactly what ha-airlock composes.
func TestDashboardRefusesAStoredFormThatActsOtherwise(t *testing.T) {
	stored, _, r := DashboardConfig(json.RawMessage(`{"views":[{"type":"masonry","cards":[{"type":"tile","entity":"sensor.x"},{"type":"entities","entities":[{"entity":"sensor.y"}]},{"type":"heading","heading":"h"}]}]}`))
	if r != nil {
		t.Fatal(r)
	}
	if _, r := Dashboard(stored); r != nil {
		t.Fatalf("control: the composed form is refused: %v", r)
	}
	edits := map[string]func(string) string{
		"a tile's tap opens more-info": func(s string) string {
			return strings.Replace(s, `"tap_action":{"action":"none"}`, `"tap_action":{"action":"more-info"}`, 1)
		},
		"a tile's tap key is missing": func(s string) string {
			return strings.Replace(s, `"double_tap_action":{"action":"none"},`, ``, 1)
		},
		"a sensor's icon toggles": func(s string) string {
			return strings.Replace(s, `"icon_tap_action":{"action":"none"}`, `"icon_tap_action":{"action":"toggle"}`, 1)
		},
		"a call-service on a tile": func(s string) string {
			return strings.Replace(s, `"tap_action":{"action":"none"}`, `"tap_action":{"action":"perform-action","perform_action":"lock.unlock"}`, 1)
		},
		"the header toggle is on": func(s string) string {
			return strings.Replace(s, `"show_header_toggle":false`, `"show_header_toggle":true`, 1)
		},
		"the header toggle key is missing": func(s string) string {
			return strings.Replace(s, `"show_header_toggle":false,`, ``, 1)
		},
		"a row of the domain's type": func(s string) string {
			return strings.Replace(s, `"type":"simple-entity"`, `"type":"toggle"`, 1)
		},
		"a heading holds": func(s string) string {
			return strings.Replace(s, `"heading":"h",`, `"heading":"h","hold_action":{"action":"none"},`, 1)
		},
		"a control key stored": func(s string) string {
			return strings.Replace(s, `"entity":"sensor.x",`, `"entity":"sensor.x","control":"toggle",`, 1)
		},
		"a key given twice": func(s string) string {
			return strings.Replace(s, `"entity":"sensor.x",`, `"entity":"sensor.x","entity":"lock.door",`, 1)
		},
	}
	for name, edit := range edits {
		t.Run(name, func(t *testing.T) {
			changed := edit(string(stored))
			if changed == string(stored) {
				t.Fatalf("the edit did not apply to %s", stored)
			}
			if _, r := Dashboard(json.RawMessage(changed)); r == nil {
				t.Fatalf("read: %s", changed)
			}
		})
	}
}
