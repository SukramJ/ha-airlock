// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

// at is 2026-11-12T08:00:00Z in seconds since the epoch.
const at = 1794470400

// Each read of the recorder sends exactly its declared command, with every
// parameter spelled out, so that a default of Core cannot change what it
// reads.
func TestRecordedReadsSendTheirCommandWithEveryParameter(t *testing.T) {
	t.Parallel()
	cases := []struct {
		tool, args, command, params, answer string
	}{
		{
			"history_read", `{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T10:00:00+01:00","entity_ids":["sensor.a"]}`,
			"history/history_during_period",
			`{"end_time":"2026-11-12T10:00:00+01:00","entity_ids":["sensor.a"],"include_start_time_state":true,"minimal_response":true,` +
				`"no_attributes":true,"significant_changes_only":true,"start_time":"2026-11-12T08:00:00Z"}`,
			`{"sensor.a":[{"s":"1","lu":1794470400}]}`,
		},
		{
			"history_read", `{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-19T08:00:00Z","entity_ids":["sensor.a","light.b"],` +
				`"include_attributes":true,"significant_changes_only":false}`,
			"history/history_during_period",
			`{"end_time":"2026-11-19T08:00:00Z","entity_ids":["sensor.a","light.b"],"include_start_time_state":true,"minimal_response":false,` +
				`"no_attributes":false,"significant_changes_only":false,"start_time":"2026-11-12T08:00:00Z"}`,
			`{"sensor.a":[{"s":"1","lu":1794470400}],"light.b":[{"s":"on","lu":1794470400}]}`,
		},
		{"statistics_list", `{}`, "recorder/list_statistic_ids", `null`, `[]`},
		{"statistics_list", `{"statistic_type":"sum"}`, "recorder/list_statistic_ids", `{"statistic_type":"sum"}`, `[]`},
		{
			"statistics_read", `{"statistic_ids":["sensor.energy"],"period":"hour","start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-13T08:00:00Z"}`,
			"recorder/statistics_during_period",
			`{"end_time":"2026-11-13T08:00:00Z","period":"hour","start_time":"2026-11-12T08:00:00Z","statistic_ids":["sensor.energy"],` +
				`"types":["change","last_reset","max","mean","min","state","sum"]}`,
			`{}`,
		},
	}
	for _, tc := range cases {
		_, core, err := runTool(t, tc.tool, tc.args, tc.answer)
		if err != nil {
			t.Errorf("%s %s: %v", tc.tool, tc.args, err)
			continue
		}
		if len(core.commands) != 1 || core.commands[0] != tc.command || core.params[0] != tc.params {
			t.Errorf("%s %s: sent %v with %v, want %s with %s", tc.tool, tc.args, core.commands, core.params, tc.command, tc.params)
		}
	}
}

// Left out, the end of the period is now, and it is sent all the same.
func TestRecordedReadsSendNowAsTheEndLeftOut(t *testing.T) {
	t.Parallel()
	start := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	for tool, args := range map[string]string{
		"history_read":    `{"start_time":"` + start + `","entity_ids":["sensor.a"]}`,
		"statistics_read": `{"start_time":"` + start + `","statistic_ids":["sensor.a"],"period":"5minute"}`,
	} {
		_, core, err := runTool(t, tool, args, `{}`)
		if err != nil {
			t.Fatalf("%s %s: %v", tool, args, err)
		}
		var sent struct {
			EndTime string `json:"end_time"`
		}
		_ = json.Unmarshal([]byte(core.params[0]), &sent)
		end, err := time.Parse(time.RFC3339, sent.EndTime)
		if err != nil || time.Since(end) > time.Minute || end.Before(time.Now().Add(-time.Minute)) {
			t.Errorf("%s sent end_time %q, want now", tool, sent.EndTime)
		}
	}
}

func TestRecordedReadsRefuseArgumentsOutsideTheirBounds(t *testing.T) {
	t.Parallel()
	ids := func(n int) string {
		list := make([]string, n)
		for i := range list {
			list[i] = fmt.Sprintf(`"sensor.s%d"`, i)
		}
		return "[" + strings.Join(list, ",") + "]"
	}
	future := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	history := func(rest string) string { return `{"start_time":"2026-11-12T08:00:00Z",` + rest + `}` }
	statistics := func(period, end, list string) string {
		return `{"start_time":"2026-11-12T08:00:00Z","end_time":"` + end + `","period":"` + period + `","statistic_ids":` + list + `}`
	}
	cases := map[string][]string{
		"history_read": {
			`{}`,
			history(`"entity_ids":[]`),
			history(`"entity_ids":` + ids(21)),
			history(`"end_time":"2026-11-19T08:00:01Z","entity_ids":["sensor.a"]`),
			history(`"end_time":"2026-11-12T07:00:00Z","entity_ids":["sensor.a"]`),
			history(`"end_time":"2026-11-12T08:00:00Z","entity_ids":["sensor.a"]`),
			history(`"end_time":"soon","entity_ids":["sensor.a"]`),
			history(`"end_time":"2026-11-12T09:00:00Z","entity_ids":["Sensor.A"]`),
			history(`"end_time":"2026-11-12T09:00:00Z","entity_ids":["sensor:a"]`),
			history(`"end_time":"2026-11-12T09:00:00Z","entity_ids":["sensor.a","sensor.a"]`),
			history(`"end_time":"2026-11-12T09:00:00Z","entity_ids":["sensor.a"],"minimal_response":false`),
			// Without an end, a week back from now is the bound.
			`{"start_time":"2026-11-12T08:00:00Z","entity_ids":["sensor.a"]}`,
			`{"start_time":"` + future + `","entity_ids":["sensor.a"]}`,
			`{"start_time":"yesterday","entity_ids":["sensor.a"]}`,
		},
		"statistics_list": {`{"statistic_type":"max"}`, `{"statistic_ids":["sensor.a"]}`},
		"statistics_read": {
			`{}`,
			statistics("hour", "2026-11-12T09:00:00Z", `[]`),
			statistics("hour", "2026-11-12T09:00:00Z", ids(21)),
			statistics("hour", "2026-11-12T09:00:00Z", `["sensor.a","sensor.a"]`),
			statistics("hour", "2026-11-12T09:00:00Z", `["Sensor.A"]`),
			statistics("hour", "2026-11-12T07:00:00Z", `["sensor.a"]`),
			statistics("second", "2026-11-12T09:00:00Z", `["sensor.a"]`),
			statistics("", "2026-11-12T09:00:00Z", `["sensor.a"]`),
			statistics("5minute", "2026-11-19T08:05:00Z", `["sensor.a"]`),
			statistics("hour", time.Date(2026, 11, 12, 8, 0, 0, 0, time.UTC).Add(2001*time.Hour).Format(time.RFC3339), `["sensor.a"]`),
			statistics("day", time.Date(2026, 11, 12, 8, 0, 0, 0, time.UTC).AddDate(0, 0, 2001).Format(time.RFC3339), `["sensor.a"]`),
			`{"start_time":"2026-11-12T08:00:00Z","statistic_ids":["sensor.a"]}`,
		},
	}
	for tool, argsList := range cases {
		for _, args := range argsList {
			_, core, err := runTool(t, tool, args, `{}`)
			if err == nil {
				t.Errorf("%s accepted %s", tool, args)
			}
			if len(core.commands) != 0 {
				t.Errorf("%s reached Home Assistant with %s", tool, args)
			}
		}
	}

	// The bounds themselves are allowed; a week and a month are bounded by
	// what Core keeps.
	for tool, args := range map[string]string{
		"history_read":    history(`"end_time":"2026-11-19T08:00:00Z","entity_ids":` + ids(20)),
		"statistics_read": statistics("5minute", "2026-11-19T08:00:00Z", ids(20)),
	} {
		if _, _, err := runTool(t, tool, args, `{}`); err != nil {
			t.Errorf("%s refused %s: %v", tool, args, err)
		}
	}
	for _, args := range []string{
		statistics("hour", time.Date(2026, 11, 12, 8, 0, 0, 0, time.UTC).Add(2000*time.Hour).Format(time.RFC3339), `["sensor.a"]`),
		statistics("day", time.Date(2026, 11, 12, 8, 0, 0, 0, time.UTC).AddDate(0, 0, 2000).Format(time.RFC3339), `["sensor.a"]`),
		statistics("week", "2036-11-12T08:00:00Z", `["sensor.a"]`),
		statistics("month", "2036-11-12T08:00:00Z", `["sensor.a"]`),
	} {
		if _, _, err := runTool(t, "statistics_read", args, `{}`); err != nil {
			t.Errorf("statistics_read refused %s: %v", args, err)
		}
	}
}

// An external statistic is refused by name: the client learns why, not
// only that the id has the wrong shape.
func TestStatisticsReadRefusesAnExternalStatisticByName(t *testing.T) {
	t.Parallel()
	_, _, err := runTool(t, "statistics_read",
		`{"start_time":"2026-11-12T08:00:00Z","period":"hour","statistic_ids":["sensor.a","airlockmeasure:m4_external"]}`, `{}`)
	if err == nil || !strings.Contains(err.Error(), "airlockmeasure:m4_external is an external statistic") {
		t.Errorf("error %v, want one naming the external statistic", err)
	}
}

// A state over time leaves as a state with its times in RFC 3339; what Core
// adds that the tool does not know is dropped, and the attributes only
// where they were asked for.
func TestHistoryReadReshapesCoresStates(t *testing.T) {
	t.Parallel()
	answer := fmt.Sprintf(`{"sensor.a":[
  {"s":"21.5","a":{"unit_of_measurement":"°C"},"lu":%d.25,"lc":%d.123456,"c":"01ABC"},
  {"s":null,"lu":%d}
]}`, at, at, at+60)
	cases := []struct{ args, want string }{
		{
			`{"start_time":"2026-11-12T07:00:00Z","end_time":"2026-11-12T09:00:00Z","entity_ids":["sensor.a"]}`,
			`{"entities":[{"entity_id":"sensor.a","states":[` +
				`{"state":"21.5","last_changed":"2026-11-12T08:00:00.123456Z","last_updated":"2026-11-12T08:00:00.25Z"},` +
				`{"state":null,"last_updated":"2026-11-12T08:01:00Z"}]}],"truncated":false}`,
		},
		{
			`{"start_time":"2026-11-12T07:00:00Z","end_time":"2026-11-12T09:00:00Z","entity_ids":["sensor.a"],"include_attributes":true}`,
			`{"entities":[{"entity_id":"sensor.a","states":[` +
				`{"state":"21.5","attributes":{"unit_of_measurement":"°C"},"last_changed":"2026-11-12T08:00:00.123456Z","last_updated":"2026-11-12T08:00:00.25Z"},` +
				`{"state":null,"last_updated":"2026-11-12T08:01:00Z"}]}],"truncated":false}`,
		},
	}
	for _, tc := range cases {
		out, _, err := runTool(t, "history_read", tc.args, answer)
		if err != nil || out != tc.want {
			t.Errorf("%s:\n got %s (%v)\nwant %s", tc.args, out, err, tc.want)
		}
	}
}

// Only the ids asked for leave, in the order asked: an id Core answers for
// that was not asked is about an entity no rule decided. An id Core does
// not answer for is there with nothing.
func TestRecordedReadsReturnOnlyTheIdsAsked(t *testing.T) {
	t.Parallel()
	history := fmt.Sprintf(`{"sensor.other":[{"s":"1","lu":%d}],"sensor.a":[{"s":"2","lu":%d}]}`, at, at)
	out, _, err := runTool(t, "history_read",
		`{"start_time":"2026-11-12T07:00:00Z","end_time":"2026-11-12T09:00:00Z","entity_ids":["sensor.b","sensor.a"]}`, history)
	want := `{"entities":[{"entity_id":"sensor.b","states":[]},` +
		`{"entity_id":"sensor.a","states":[{"state":"2","last_updated":"2026-11-12T08:00:00Z"}]}],"truncated":false}`
	if err != nil || out != want {
		t.Errorf("history_read:\n got %s (%v)\nwant %s", out, err, want)
	}

	statistics := fmt.Sprintf(`{"sensor.other":[{"start":%d000,"end":%d000}],"sensor.a":[`+
		`{"start":%d000,"end":%d000,"mean":1.5,"min":1,"max":2,"sum":null,"state":null,"change":null,"last_reset":%d000,"extra":true}]}`,
		at, at+3600, at, at+3600, at-86400)
	out, _, err = runTool(t, "statistics_read",
		`{"start_time":"2026-11-12T07:00:00Z","end_time":"2026-11-12T09:00:00Z","period":"hour","statistic_ids":["sensor.b","sensor.a"]}`, statistics)
	want = `{"statistics":[{"statistic_id":"sensor.b","rows":[]},{"statistic_id":"sensor.a","rows":[` +
		`{"start":"2026-11-12T08:00:00Z","end":"2026-11-12T09:00:00Z","mean":1.5,"min":1,"max":2,"sum":null,"state":null,"change":null,` +
		`"last_reset":"2026-11-11T08:00:00Z"}]}],"truncated":false}`
	if err != nil || out != want {
		t.Errorf("statistics_read:\n got %s (%v)\nwant %s", out, err, want)
	}
}

// Beyond 2000 states in all, the oldest go, across every entity, and the
// result says so; at 2000 nothing goes.
func TestHistoryReadKeepsTheNewest2000States(t *testing.T) {
	t.Parallel()
	// sensor.a changes every two seconds, sensor.b every three: their
	// states interleave in time.
	answer := func(a, b int) string {
		sa, sb := make([]string, 0, a), make([]string, 0, b)
		for i := range a {
			sa = append(sa, fmt.Sprintf(`{"s":"%d","lu":%d}`, i, at+2*i))
		}
		for i := range b {
			sb = append(sb, fmt.Sprintf(`{"s":"%d","lu":%d}`, i, at+3*i))
		}
		return `{"sensor.a":[` + strings.Join(sa, ",") + `],"sensor.b":[` + strings.Join(sb, ",") + `]}`
	}
	args := `{"start_time":"2026-11-12T07:00:00Z","end_time":"2026-11-14T09:00:00Z","entity_ids":["sensor.a","sensor.b"]}`
	type result struct {
		Entities []struct {
			EntityID string `json:"entity_id"`
			States   []struct {
				LastUpdated string `json:"last_updated"`
			} `json:"states"`
		} `json:"entities"`
		Truncated bool `json:"truncated"`
	}
	cases := []struct {
		a, b      int
		truncated bool
	}{{1200, 800, false}, {1500, 1000, true}}
	for _, tc := range cases {
		out, _, err := runTool(t, "history_read", args, answer(tc.a, tc.b))
		if err != nil {
			t.Fatal(err)
		}
		var r result
		if err := json.Unmarshal([]byte(out), &r); err != nil {
			t.Fatal(err)
		}
		total := len(r.Entities[0].States) + len(r.Entities[1].States)
		if total != min(tc.a+tc.b, 2000) || r.Truncated != tc.truncated {
			t.Errorf("%d+%d states: %d left, truncated %t", tc.a, tc.b, total, r.Truncated)
		}
		if !tc.truncated {
			continue
		}
		// Every state left is at least as new as every state cut, and each
		// entity keeps its newest.
		var oldestKept, newestCut time.Time
		for i, e := range r.Entities {
			n, step := []int{tc.a, tc.b}[i], []int{2, 3}[i]
			last := time.Unix(int64(at+step*(n-1)), 0).UTC().Format(time.RFC3339Nano)
			if e.States[len(e.States)-1].LastUpdated != last {
				t.Errorf("%s ends at %s, want its newest %s", e.EntityID, e.States[len(e.States)-1].LastUpdated, last)
			}
			first, _ := time.Parse(time.RFC3339Nano, e.States[0].LastUpdated)
			if oldestKept.IsZero() || first.Before(oldestKept) {
				oldestKept = first
			}
			if cut := n - len(e.States); cut > 0 {
				if c := time.Unix(int64(at+step*(cut-1)), 0); c.After(newestCut) {
					newestCut = c
				}
			}
		}
		if newestCut.IsZero() || newestCut.After(oldestKept) {
			t.Errorf("a state of %s was cut while one of %s was kept", newestCut, oldestKept)
		}
	}
}

// Statistics rows are cut like states: the oldest first, and said.
func TestStatisticsReadKeepsTheNewest2000Rows(t *testing.T) {
	t.Parallel()
	rows := make([]string, 0, 2100)
	for i := range 2100 {
		rows = append(rows, fmt.Sprintf(`{"start":%d000,"end":%d000,"mean":%d}`, at+300*i, at+300*(i+1), i))
	}
	out, _, err := runTool(t, "statistics_read",
		`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-19T08:00:00Z","period":"5minute","statistic_ids":["sensor.a"]}`,
		`{"sensor.a":[`+strings.Join(rows, ",")+`]}`)
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		Statistics []struct {
			Rows []struct {
				Mean float64 `json:"mean"`
			} `json:"rows"`
		} `json:"statistics"`
		Truncated bool `json:"truncated"`
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatal(err)
	}
	got := r.Statistics[0].Rows
	if !r.Truncated || len(got) != 2000 || got[0].Mean != 100 || got[1999].Mean != 2099 {
		t.Errorf("%d rows from %v to %v, truncated %t; want 2000 from 100 to 2099, truncated", len(got), got[0].Mean, got[len(got)-1].Mean, r.Truncated)
	}
}

// The list holds only statistics of entities, with exactly the fields
// Core lists: an external statistic, whose id holds a colon, no rule can
// select, and a field the tool does not know is not passed on.
func TestStatisticsListDropsExternalStatisticsAndUnknownFields(t *testing.T) {
	t.Parallel()
	answer := `[
  {"statistic_id":"sensor.energy","display_unit_of_measurement":"kWh","statistics_unit_of_measurement":"kWh","has_mean":false,"has_sum":true,
   "mean_type":0,"name":null,"source":"recorder","unit_class":"energy","secret":"x"},
  {"statistic_id":"airlockmeasure:m4_external","display_unit_of_measurement":null,"statistics_unit_of_measurement":null,"has_mean":true,
   "has_sum":false,"mean_type":1,"name":"External","source":"airlockmeasure","unit_class":null},
  {"statistic_id":"Not An Entity","has_mean":true,"has_sum":false,"mean_type":1,"source":"recorder"}
]`
	out, _, err := runTool(t, "statistics_list", `{}`, answer)
	want := `{"statistics":[{"statistic_id":"sensor.energy","display_unit_of_measurement":"kWh","statistics_unit_of_measurement":"kWh",` +
		`"has_mean":false,"has_sum":true,"mean_type":0,"name":null,"source":"recorder","unit_class":"energy"}]}`
	if err != nil || out != want {
		t.Errorf("statistics_list:\n got %s (%v)\nwant %s", out, err, want)
	}
}
