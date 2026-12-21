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

// A summary of a cut id is refused where its period starts before the
// cut, naming the time to start from; one that starts at or after it runs
// without change, which Core takes against the sum before the start. An
// id without a cut is answered as Core answers it (ADR 0045).
func TestASummaryThatStartsBeforeTheCutIsRefused(t *testing.T) {
	t.Parallel()
	cut := time.Date(2026, 11, 12, 9, 29, 59, 400_000_000, time.UTC)
	cuts := map[string]time.Time{"sensor.energy": cut, "sensor.other": {}}
	answer := json.RawMessage(`{"max":4,"mean":2.5,"min":1,"change":3}`)
	sent := func(id, start string) json.RawMessage {
		return json.RawMessage(`{"statistic_id":"` + id + `","fixed_period":{"start_time":"` + start +
			`","end_time":"2026-11-12T12:00:00Z"},"types":["change","max","mean","min"]}`)
	}

	_, err := cutSummary(answer, sent("sensor.energy", "2026-11-12T09:00:00Z"), cuts)
	if err == nil || err.Error() != "the statistic of sensor.energy is its entity's own only from 2026-11-12T09:30:00Z on; start_time must be that time or later" {
		t.Errorf("a period before the cut: %v", err)
	}
	// The time the refusal names is let through.
	for _, start := range []string{"2026-11-12T09:30:00Z", "2026-11-12T10:00:00Z", "2026-11-12T10:30:00+01:00"} {
		got, err := cutSummary(answer, sent("sensor.energy", start), cuts)
		if err != nil || string(got) != `{"change":null,"max":4,"mean":2.5,"min":1}` {
			t.Errorf("from %s: %s (%v), want it without change", start, got, err)
		}
	}
	for _, id := range []string{"sensor.other", "sensor.uncut"} {
		got, err := cutSummary(answer, sent(id, "2026-11-12T09:00:00Z"), cuts)
		if err != nil || string(got) != string(answer) {
			t.Errorf("%s: %s (%v), want Core's answer", id, got, err)
		}
	}
	if _, err := cutSummary(answer, json.RawMessage(`{"statistic_id":"sensor.energy"}`), cuts); err == nil {
		t.Error("a request without a start time was answered")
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
	if n != 3 {
		t.Errorf("%d tools read the recorder, want history_read, statistics_read and statistics_summary", n)
	}
}
