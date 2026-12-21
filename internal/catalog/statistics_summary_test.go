// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"strings"
	"testing"
)

// A summary sends one fixed period with both times and every type named,
// and returns Core's four values under the id and the period it asked for;
// a value Core does not answer is null (ADR 0045).
func TestStatisticsSummarySendsAFixedPeriodAndEveryType(t *testing.T) {
	t.Parallel()
	answers := map[string]string{"recorder/statistic_during_period": `{"max":4,"mean":2.5,"min":1,"extra":"x"}`}
	out, core, err := runExternal(t, "statistics_summary",
		`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T10:00:00+01:00","statistic_id":"sensor.energy"}`, answers)
	if err != nil {
		t.Fatal(err)
	}
	wantSent := `recorder/statistic_during_period {"statistic_id":"sensor.energy",` +
		`"fixed_period":{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T10:00:00+01:00"},"types":["change","max","mean","min"]}`
	if strings.Join(core.sent, "\n") != wantSent {
		t.Errorf("sent:\n%s\nwant:\n%s", strings.Join(core.sent, "\n"), wantSent)
	}
	want := `{"statistic_id":"sensor.energy","start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T10:00:00+01:00",` +
		`"max":4,"mean":2.5,"min":1,"change":null}`
	if out != want {
		t.Errorf("summary:\n got %s\nwant %s", out, want)
	}
}

// An entity's summary takes no external statistic and the external one no
// entity, each naming the other tool; an end before the start is refused.
// Nothing is sent.
func TestStatisticsSummaryRefusesTheOtherKindOfId(t *testing.T) {
	t.Parallel()
	for name, args := range map[string]string{
		"statistics_summary":          `{"start_time":"2026-11-12T08:00:00Z","statistic_id":"tibber:energy_home"}`,
		"external_statistics_summary": `{"start_time":"2026-11-12T08:00:00Z","statistic_id":"sensor.energy"}`,
	} {
		_, core, err := runExternal(t, name, args, map[string]string{})
		if err == nil || len(core.sent) != 0 {
			t.Errorf("%s: %v, sent %v; want refused with nothing sent", name, err, core.sent)
		}
	}
	_, core, err := runExternal(t, "statistics_summary",
		`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T07:00:00Z","statistic_id":"sensor.energy"}`, map[string]string{})
	if err == nil || len(core.sent) != 0 {
		t.Errorf("an end before the start: %v, sent %v", err, core.sent)
	}
}

// An external summary asks for the metadata first and refuses an id Core
// holds nothing of, or one whose stored source is not its prefix, before
// the values are asked for (ADR 0044, decisions 4 and 5).
func TestExternalStatisticsSummaryAsksForTheMetadataFirst(t *testing.T) {
	t.Parallel()
	answers := map[string]string{
		"recorder/get_statistics_metadata": externalList,
		"recorder/statistic_during_period": `{"max":null,"mean":null,"min":null,"change":3.5}`,
	}
	out, core, err := runExternal(t, "external_statistics_summary",
		`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T10:00:00Z","statistic_id":"tibber:energy_home"}`, answers)
	if err != nil {
		t.Fatal(err)
	}
	if len(core.sent) != 2 || core.sent[0] != `recorder/get_statistics_metadata {"statistic_ids":["tibber:energy_home"]}` {
		t.Errorf("sent %v", core.sent)
	}
	if !strings.Contains(out, `"change":3.5`) {
		t.Errorf("summary: %s", out)
	}
	for _, id := range []string{"tibber:gone", "opower:elec"} {
		_, core, err := runExternal(t, "external_statistics_summary",
			`{"start_time":"2026-11-12T08:00:00Z","statistic_id":"`+id+`"}`, answers)
		if err == nil || !strings.Contains(err.Error(), "holds no external statistic "+id) || len(core.sent) != 1 {
			t.Errorf("%s: %v, sent %v; want refused after the metadata", id, err, core.sent)
		}
	}
}
