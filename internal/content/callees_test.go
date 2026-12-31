// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/content"
)

// A configuration the check cannot read is searched for the scripts and
// automations it names where a step calls one, and nowhere else: a name in
// a message, an alias or a condition calls nothing.
func TestCalleesAreFoundInCallPosition(t *testing.T) {
	t.Parallel()
	b := []content.Callee{{Entity: "script.b"}}
	for config, want := range map[string][]content.Callee{
		`{"sequence":[{"action":"script.turn_on","target":{"entity_id":"script.b"}}]}`:                                                                                   b,
		`{"sequence":[{"action":"script.turn_on","target":{"entity_id":["script.b","script.B"]}}]}`:                                                                      b,
		`{"sequence":[{"service":"script.toggle","entity_id":"script.b"}]}`:                                                                                              b,
		`{"sequence":[{"action":"homeassistant.turn_on","data":{"entity_id":"script.b"}}]}`:                                                                              b,
		`{"sequence":[{"action":"script.turn_on","target":{"entity_id":"{{ 'script.b' if x else 'light.a' }}"}}]}`:                                                       b,
		`{"sequence":[{"action":"{{ x }}","target":{"entity_id":"script.b"}}]}`:                                                                                          b,
		`{"sequence":[{"action":"script.b","data":{"to":"script.c"}}]}`:                                                                                                  {{Key: "b"}},
		`{"sequence":[{"action":"{{ 'script.b' }}"}]}`:                                                                                                                   {{Key: "b"}},
		`{"sequence":[{"choose":[{"conditions":"{{ x }}","sequence":[{"action":"automation.trigger","target":{"entity_id":"automation.n"}}]}]}]}`:                        {{Entity: "automation.n"}},
		`{"actions":[{"action":"script.turn_off","target":{"entity_id":"script.b"}}]}`:                                                                                   nil,
		`{"alias":"script.b","sequence":[{"action":"notify.send_message","data":{"message":"script.b ran"}},{"condition":"state","entity_id":"script.b","state":"on"}]}`: nil,
		`{"sequence":`: nil,
	} {
		if got := content.CalleesIn(json.RawMessage(config)); !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", config, got, want)
		}
	}
}
