// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"testing"
)

// The validation is rebuilt from typed fields under the key Core answers
// under: a unit that is no string passes as nothing, a type the tool does
// not know is dropped with its data, a statistic id an issue's data names
// is not passed on, and an id that is no entity's is left out (ADR 0045).
func TestStatisticsValidationRebuildsEveryIssue(t *testing.T) {
	t.Parallel()
	answer := `{
  "sensor.power": [
    {"type":"units_changed","data":{"statistic_id":"sensor.other","state_unit":{"injected":"text"},"state_unit_class":null,
     "metadata_unit":"W","metadata_unit_class":"power","supported_unit":"W, kW","extra":"x"}},
    {"type":"mean_type_changed","data":{"statistic_id":"sensor.power","metadata_mean_type":1,"state_mean_type":"2"}},
    {"type":"something_new","data":{"statistic_id":"sensor.power","note":"anything"}}
  ],
  "sensor.gone": [{"type":"no_state","data":{"statistic_id":"sensor.gone"}}],
  "sensor.unknown_only": [{"type":"something_new","data":{}}],
  "tibber:energy": [{"type":"no_state","data":{"statistic_id":"tibber:energy"}}],
  "Not An Entity": [{"type":"no_state","data":{}}]
}`
	out, core, err := runTool(t, "statistics_validate", `{}`, answer)
	want := `{"statistics":[` +
		`{"statistic_id":"sensor.gone","issues":[{"type":"no_state"}]},` +
		`{"statistic_id":"sensor.power","issues":[` +
		`{"type":"units_changed","metadata_unit":"W","metadata_unit_class":"power","supported_unit":"W, kW"},` +
		`{"type":"mean_type_changed","metadata_mean_type":1}]}]}`
	if err != nil || out != want {
		t.Errorf("statistics_validate:\n got %s (%v)\nwant %s", out, err, want)
	}
	if len(core.commands) != 1 || core.commands[0] != "recorder/validate_statistics" || core.params[0] != "null" {
		t.Errorf("sent %v %v, want recorder/validate_statistics without parameters", core.commands, core.params)
	}
}

func TestStatisticsValidationTakesNoArguments(t *testing.T) {
	t.Parallel()
	if _, _, err := runTool(t, "statistics_validate", `{"statistic_id":"sensor.a"}`, `{}`); err == nil {
		t.Error("an argument was taken")
	}
}
