// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

var (
	cutAt     = time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	cutSecond = float64(cutAt.Unix())
	cutMs     = 1000 * cutSecond
)

// The start state carries the start of the period as its time, so for a
// cut id it is dropped whether the start lies before the cut or after
// it; a state up to the cut is dropped, one after it kept. An id without a
// cut is left whole, its start state among it.
func TestAHistoryCutDropsTheStartStateAndWhatLiesBeforeTheCut(t *testing.T) {
	t.Parallel()
	for name, start := range map[string]float64{"start before the cut": cutSecond - 7200, "start after the cut": cutSecond + 60} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			sent := fmt.Sprintf(`{"start_time":%q}`, time.Unix(int64(start), 0).UTC().Format(time.RFC3339))
			answer := fmt.Sprintf(`{"sensor.a":[{"s":"start","lu":%[1]f},{"s":"at","lu":%[2]f},{"s":"after","lu":%[3]f},{"s":"no time"}],`+
				`"sensor.b":[{"s":"start","lu":%[1]f},{"s":"after","lu":%[3]f}]}`, start, cutSecond, cutSecond+120)
			got, err := cutHistory(json.RawMessage(answer), json.RawMessage(sent), map[string]time.Time{"sensor.a": cutAt})
			if err != nil {
				t.Fatal(err)
			}
			var out map[string][]struct {
				S string `json:"s"`
			}
			if err := json.Unmarshal(got, &out); err != nil {
				t.Fatal(err)
			}
			if fmt.Sprint(out["sensor.a"]) != "[{after}]" || fmt.Sprint(out["sensor.b"]) != "[{start} {after}]" {
				t.Errorf("got %v", out)
			}
		})
	}
}

// A statistics cut drops each row that starts before the cut, leaves out
// sum in every row kept and change in the earliest, whatever the order
// Core answers in, and a last reset before the cut. An id without a cut
// is left whole.
func TestAStatisticsCutDropsRowsBeforeTheCutEverySumAndTheFirstChange(t *testing.T) {
	t.Parallel()
	answer := fmt.Sprintf(`{"sensor.a":[`+
		`{"start":%[2]f,"mean":3,"sum":63,"change":3,"last_reset":%[3]f},`+
		`{"start":%[1]f,"mean":2,"sum":60,"change":10,"last_reset":%[4]f},`+
		`{"start":%[4]f,"mean":1,"sum":50,"change":1}],`+
		`"sensor.b":[{"start":%[4]f,"mean":1,"sum":7,"change":1,"last_reset":%[4]f}]}`,
		cutMs, cutMs+3600000, cutMs+60000, cutMs-3600000)
	got, err := cutStatistics(json.RawMessage(answer), nil, map[string]time.Time{"sensor.a": cutAt})
	if err != nil {
		t.Fatal(err)
	}
	var out map[string][]struct {
		Mean      float64  `json:"mean"`
		Sum       *float64 `json:"sum"`
		Change    *float64 `json:"change"`
		LastReset *float64 `json:"last_reset"`
	}
	if err := json.Unmarshal(got, &out); err != nil {
		t.Fatal(err)
	}
	a := out["sensor.a"]
	if len(a) != 2 || a[0].Mean != 3 || a[1].Mean != 2 {
		t.Fatalf("sensor.a: %+v, want the two rows from the cut on", a)
	}
	if a[0].Sum != nil || a[1].Sum != nil || a[1].Change != nil || a[0].Change == nil || *a[0].Change != 3 {
		t.Errorf("sensor.a: %+v, want no sum and no change of the earliest row", a)
	}
	if a[0].LastReset == nil || a[1].LastReset != nil {
		t.Errorf("sensor.a: %+v, want the last reset after the cut only", a)
	}
	if b := out["sensor.b"]; len(b) != 1 || b[0].Sum == nil || b[0].Change == nil || b[0].LastReset == nil {
		t.Errorf("sensor.b: %+v, want it whole", b)
	}
}

// Every read of the recorder declares its every command with a cutter:
// the gate's connection refuses one without, and a tool that read the
// recorder around it would hand a predecessor's rows out.
func TestEveryRecordedCommandIsCut(t *testing.T) {
	t.Parallel()
	n := 0
	for _, tool := range All() {
		if !tool.Subjects.Recorded {
			continue
		}
		n++
		for _, e := range tool.Endpoints {
			if e.Cut() == nil {
				t.Errorf("%s declares %v without a cutter", tool.Name, e)
			}
		}
	}
	if n != 2 {
		t.Errorf("%d tools read the recorder, want history_read and statistics_read", n)
	}
}
