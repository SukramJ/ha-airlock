// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// summaryOf calls statistics_summary for one id over the two hours from
// start.
func (r *running) summaryOf(t *testing.T, token, id string, start time.Time) (string, bool) {
	t.Helper()
	return r.callToolWith(t, token, "statistics_summary", map[string]any{
		"start_time": start.UTC().Format(time.RFC3339), "end_time": start.Add(2 * time.Hour).UTC().Format(time.RFC3339), "statistic_id": id,
	})
}

// ADR 0045: an aggregate cannot be cut after the fact. On the server as
// main builds it, a summary of an id whose predecessor was removed is
// refused for a period that starts before the removal, naming the time;
// from the removal on it runs, without change. The control, an id never
// removed, is answered whole. A client of the remote profile is refused
// a period that starts before ha-airlock first saw the entity.
func TestServedSummaryOfACutIdStartsAtTheCut(t *testing.T) {
	t.Parallel()
	r := recorded(t, "sensor.a", "sensor.b")
	r.fire(t, entityRegistryEv, `{"action":"remove","entity_id":"sensor.a"}`)
	entries, _ := r.lineageOf(t)
	cut := entries["sensor.a"].Removed
	if cut.IsZero() {
		t.Fatalf("no removal recorded: %+v", entries)
	}
	r.home.Mu.Lock()
	r.home.CoreResults["recorder/statistic_during_period"] = `{"max":4,"mean":2.5,"min":1,"change":3}`
	r.home.Mu.Unlock()
	local := r.authorize(t, rules.ProfileLocal)

	text, isError := r.summaryOf(t, local, "sensor.a", cut.Add(-time.Hour))
	if !isError || !strings.Contains(text, "start_time must be that time or later") || strings.Contains(text, "2.5") {
		t.Errorf("a period before the cut: isError %t: %s; want refused, no value", isError, text)
	}
	if n := strings.Count(text, "recorder/statistic_during_period"); n != 1 {
		t.Errorf("a period before the cut names the command %d times: %s; want once", n, text)
	}
	text, isError = r.summaryOf(t, local, "sensor.a", cut.Truncate(time.Second).Add(time.Second))
	if isError || !strings.Contains(text, `"change":null`) || !strings.Contains(text, `"mean":2.5`) {
		t.Errorf("a period after the cut: isError %t: %s; want it without change", isError, text)
	}
	text, isError = r.summaryOf(t, local, "sensor.b", cut.Add(-time.Hour))
	if isError || !strings.Contains(text, `"change":3`) {
		t.Errorf("the control: isError %t: %s; want it whole", isError, text)
	}

	first := entries["sensor.b"].FirstObserved
	remote := r.authorize(t, rules.ProfileRemote)
	if text, isError := r.summaryOf(t, remote, "sensor.b", first.Add(-time.Hour)); !isError || strings.Contains(text, "2.5") {
		t.Errorf("a remote period before the first sight: isError %t: %s; want refused", isError, text)
	}
}

// ADR 0045: a summary of an entity is decided as its rows are. On the
// server as main builds it, an entity the registry does not hold, and one
// a deny selects, are refused with nothing sent.
func TestServedStatisticsSummaryRefusesAnUnregisteredOrDeniedEntity(t *testing.T) {
	t.Parallel()
	start := time.Now().Add(-time.Hour)
	for name, c := range map[string]struct {
		id       string
		decision string
	}{
		"a registered entity": {id: "sensor.a", decision: "allow"},
		"a removed entity":    {id: "sensor.removed", decision: "unregistered"},
		"a private entity":    {id: "sensor.private", decision: "deny"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.home.Mu.Lock()
			r.home.CoreResults["config/entity_registry/list"] = "[" + historyEntry("sensor.a", "") + "," +
				historyEntry("sensor.private", `"private"`) + "]"
			r.home.CoreResults["recorder/statistic_during_period"] = `{"max":4,"mean":2.5,"min":1,"change":3}`
			r.home.Mu.Unlock()
			r.setRules(t, readEverything, denyPrivateReads)
			token := r.authorize(t, rules.ProfileLocal)

			text, isError := r.summaryOf(t, token, c.id, start)
			decision, _, _ := r.lastRecord(t, "statistics_summary")
			sent := r.sentCommand("recorder/statistic_during_period")
			if c.decision == "allow" {
				if isError || sent != 1 || !strings.Contains(text, `"mean":2.5`) {
					t.Fatalf("isError %t, sent %d: %s; want it run", isError, sent, text)
				}
				return
			}
			if !isError || sent != 0 || decision != c.decision {
				t.Fatalf("isError %t, sent %d, decision %q, want refused as %s with nothing sent: %s", isError, sent, decision, c.decision, text)
			}
		})
	}
}

// ADR 0045: an external statistic's summary is decided by its source, as
// its rows are (ADR 0044). On the server as main builds it, under a rule
// over tibber, tibber's series is summarised and opower's refused by the
// rules with nothing sent; an id Home Assistant holds nothing of is refused
// after the metadata, before the values.
func TestServedExternalSummaryIsDecidedBySourceAndRefusesAnUnknownID(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.home.Mu.Lock()
	r.home.CoreResults["recorder/get_statistics_metadata"] = externalStatistics
	r.home.CoreResults["recorder/statistic_during_period"] = `{"max":null,"mean":null,"min":null,"change":3.5}`
	r.home.Mu.Unlock()
	r.setRules(t, readTibber)
	token := r.authorize(t, rules.ProfileLocal)
	start := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	call := func(id string) (string, bool) {
		return r.callToolWith(t, token, "external_statistics_summary", map[string]any{"start_time": start, "statistic_id": id})
	}

	if text, isError := call("tibber:energy_home"); isError || !strings.Contains(text, `"change":3.5`) {
		t.Errorf("tibber: isError %t: %s; want it run", isError, text)
	}
	if text, isError := call("opower:elec"); !isError || r.sentCommand("recorder/get_statistics_metadata") != 1 {
		t.Errorf("opower: isError %t: %s; want refused by the rules with nothing sent", isError, text)
	}
	text, isError := call("tibber:gone")
	if !isError || !strings.Contains(text, "holds no external statistic tibber:gone") || r.sentCommand("recorder/statistic_during_period") != 1 {
		t.Errorf("an unknown id: isError %t: %s; want refused before the values", isError, text)
	}
}
