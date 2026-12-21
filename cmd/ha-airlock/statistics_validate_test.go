// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// statisticsIssues is Core's validation answer: three sensors in the
// registry, one of them private, and one no longer there.
const statisticsIssues = `{
  "sensor.a": [{"type":"units_changed","data":{"statistic_id":"sensor.a","state_unit":"W","state_unit_class":"power",
    "metadata_unit":"kWh","metadata_unit_class":"energy","supported_unit":"kWh"}}],
  "sensor.b": [{"type":"state_class_removed","data":{"statistic_id":"sensor.b"}}],
  "sensor.private": [{"type":"entity_not_recorded","data":{"statistic_id":"sensor.private"}}],
  "sensor.removed": [{"type":"no_state","data":{"statistic_id":"sensor.removed"}}]
}`

// readSensorA opens the entity sensor.a alone to read.
const readSensorA = `{"id":"read-a","name":"A","enabled":true,"clients":{},"subject":{"entities":["sensor.a"]},` +
	`"except":{},"classes":["read"],"effect":"allow"}`

// G: the validation of statistics holds only the entities a rule selects
// (ADR 0045). On the server as main builds it, under a rule over all with
// a deny over a label, the private sensor's issue is not listed; under a
// rule over one entity, only that one's; a statistic of an entity gone
// from the registry is never listed; a client of the remote profile that
// no rule names is refused with nothing sent.
func TestServedStatisticsValidationHoldsOnlyWhatARuleSelects(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		set     []string
		profile string
		listed  []string
		refused bool
	}{
		"a rule over all and a deny": {set: []string{readEverything, denyPrivateReads}, profile: rules.ProfileLocal, listed: []string{"sensor.a", "sensor.b"}},
		"a rule over one entity":     {set: []string{readSensorA}, profile: rules.ProfileLocal, listed: []string{"sensor.a"}},
		"a remote client":            {set: []string{readEverything}, profile: rules.ProfileRemote, refused: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.home.Mu.Lock()
			r.home.CoreResults["config/entity_registry/list"] = "[" + historyEntry("sensor.a", "") + "," +
				historyEntry("sensor.b", "") + "," + historyEntry("sensor.private", `"private"`) + "]"
			r.home.CoreResults["recorder/validate_statistics"] = statisticsIssues
			r.home.CoreResults["config/entity_registry/get_entries"] = `{"sensor.a":` + historyEntry("sensor.a", "") +
				`,"sensor.b":` + historyEntry("sensor.b", "") + `,"sensor.private":` + historyEntry("sensor.private", `"private"`) +
				`,"sensor.removed":null}`
			r.home.Mu.Unlock()
			r.setRules(t, c.set...)
			accessToken := r.authorize(t, c.profile)

			text, isError := r.callToolWith(t, accessToken, "statistics_validate", map[string]any{})
			if c.refused {
				if !isError || r.sentCommand("recorder/validate_statistics") != 0 {
					t.Fatalf("isError %t, want refused with nothing sent: %s", isError, text)
				}
				return
			}
			if isError {
				t.Fatalf("refused: %s", text)
			}
			for _, id := range []string{"sensor.a", "sensor.b", "sensor.private", "sensor.removed"} {
				want := false
				for _, l := range c.listed {
					want = want || l == id
				}
				if got := strings.Contains(text, `"`+id+`"`); got != want {
					t.Errorf("%s listed %t, want %t: %s", id, got, want, text)
				}
			}
		})
	}
}
