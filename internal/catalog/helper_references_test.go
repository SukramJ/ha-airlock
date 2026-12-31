// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/phrase"
)

// The approval of a helper's creation names the entity id Home Assistant
// will give it, and lists what names that id already. The slugs are what
// python-slugify answered for the names. A name ha-airlock cannot turn into
// one is said to be one, and nothing is claimed for it.
func TestHelperCreationNamesTheEntityItWillGet(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{
		"Movie night": "movie_night", "Küche Süd": "kuche_sud", "Straße": "strasse", "Bob's lamp": "bob_s_lamp",
		"1,000 l": "1000_l", "a - b": "a_b", "--": "unknown", "C&A": "c_a", "Wohnzimmer (2)": "wohnzimmer_2", "50 %": "50",
		"x_y": "x_y", "9,a,9,8": "9_a_98", "ÆÐÞ øÿ": "aedth_oy",
		// Taken: by a stored helper, and by one written in YAML.
		"Party": "party_2", "From yaml": "from_yaml_3",
		"A&amp;B": "", "Café №1": "", "台所": "", "Ku\u0308che": "",
	} {
		home := newHelperHome()
		home.registry = append(home.registry,
			map[string]any{"entity_id": "input_boolean.a", "platform": "input_boolean", "unique_id": "from_yaml"},
			map[string]any{"entity_id": "input_boolean.b", "platform": "input_boolean", "unique_id": "from_yaml_2"})
		home.related = map[string]map[string][]string{"input_boolean." + want: {"automation": {"automation.wake_up"}, "area": {"hall"}}}
		raw, _ := json.Marshal(name)
		change, err := plan(t, home, "input_boolean_create", `{"name":`+string(raw)+`}`)
		if err != nil {
			t.Errorf("%q: %v", name, err)
			continue
		}
		if want == "" {
			if change.Sentence.Object != "" || change.Note != phrase.HelperIDUnknown || len(change.Referrers) != 0 {
				t.Errorf("%q: object %q, note %v, referrers %v; want none and the note", name, change.Sentence.Object, change.Note, change.Referrers)
			}
			continue
		}
		if change.Object != "" || change.Sentence.Object != "input_boolean."+want || change.Note != phrase.None ||
			!slices.Equal(change.Referrers, []string{"automation.wake_up"}) {
			t.Errorf("%q: object %q, note %v, referrers %v; want input_boolean.%s", name, change.Sentence.Object, change.Note, change.Referrers, want)
		}
	}
}

func TestHelperChangeAndDeletionListWhatRefersToIt(t *testing.T) {
	t.Parallel()
	for tool, args := range map[string]string{
		"input_boolean_update": `{"entity_id":"input_boolean.party","name":"x"}`,
		"input_boolean_delete": `{"entity_id":"input_boolean.party"}`,
	} {
		home := newHelperHome()
		home.related = map[string]map[string][]string{"input_boolean.party": {"script": {"script.b"}, "automation": {"automation.a"}, "label": {"x"}}}
		change, err := plan(t, home, tool, args)
		if err != nil || !slices.Equal(change.Referrers, []string{"automation.a", "script.b"}) {
			t.Errorf("%s: referrers %v, %v", tool, change.Referrers, err)
		}
	}
}

// A change of settings that can move the helper's present value says so; one
// that cannot does not.
func TestHelperChangeSaysWhereItCanMoveTheValue(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		domain, before, after string
		moves                 bool
	}{
		{"input_select", `{"name":"a","options":["x","y"]}`, `{"name":"a","options":["x"]}`, true},
		{"input_select", `{"name":"a","options":["x","y"]}`, `{"name":"b","options":["y","x","z"]}`, false},
		{"input_number", `{"name":"a","min":0,"max":10}`, `{"name":"a","min":1,"max":10}`, true},
		{"input_number", `{"name":"a","min":0,"max":10}`, `{"name":"a","min":0,"max":9.5}`, true},
		{"input_number", `{"name":"a","min":0,"max":10}`, `{"name":"b","min":-1,"max":11,"step":2}`, false},
		{"counter", `{"name":"a","minimum":null,"maximum":null}`, `{"name":"a","maximum":5}`, true},
		{"counter", `{"name":"a","minimum":1,"maximum":5}`, `{"name":"a","step":2}`, false},
		{"input_text", `{"name":"a","mode":"text","min":0,"max":255}`, `{"name":"a","mode":"text"}`, true},
		{"input_text", `{"name":"a","mode":"text","min":0,"max":100}`, `{"name":"a","mode":"text","pattern":"[a-z]+"}`, true},
		{"input_text", `{"name":"a","mode":"text","min":0,"max":100,"pattern":"x"}`, `{"name":"b","mode":"text"}`, false},
		{"input_datetime", `{"name":"a","has_date":true,"has_time":true}`, `{"name":"a","has_time":true}`, true},
		{"input_datetime", `{"name":"a","has_date":false,"has_time":true}`, `{"name":"b","has_time":true}`, false},
		{"input_boolean", `{"name":"a"}`, `{"name":"b","initial":true}`, false},
		{"timer", `{"name":"a","duration":"0:01:00"}`, `{"name":"a","duration":"0:02:00"}`, false},
	} {
		home := homeOf(c.domain)
		var item map[string]any
		_ = json.Unmarshal([]byte(c.before), &item)
		item["id"] = "party"
		home.items[1] = item
		change, err := plan(t, home, c.domain+"_update", strings.Replace(c.after, "{", `{"entity_id":"`+c.domain+`.party",`, 1))
		if err != nil || (change.Note == phrase.HelperValueMoves) != c.moves {
			t.Errorf("%s %s to %s: note %v, %v; want one %t", c.domain, c.before, c.after, change.Note, err, c.moves)
		}
	}
}
