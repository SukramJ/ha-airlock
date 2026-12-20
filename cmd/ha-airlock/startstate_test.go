// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// lookedBack starts a server that saw sensor.a removed, and makes the
// stand-in answer the first history read with first and every later one,
// the look-back, with back. The start of the period lies after the cut;
// it returns the cut and the start, once the start has passed.
func lookedBack(t *testing.T, first, back func(cut, start time.Time) string) (r *running, cut, start time.Time) {
	t.Helper()
	r = recorded(t, "sensor.a", "sensor.b")
	r.fire(t, entityRegistryEv, `{"action":"remove","entity_id":"sensor.a"}`)
	entries, _ := r.lineageOf(t)
	cut = entries["sensor.a"].Removed
	if cut.IsZero() {
		t.Fatalf("no removal recorded: %+v", entries)
	}
	start = cut.Truncate(time.Second).Add(2 * time.Second)
	for !time.Now().After(start) {
		time.Sleep(100 * time.Millisecond)
	}
	r.home.Mu.Lock()
	r.home.CoreResults["history/history_during_period"] = first(cut, start)
	r.home.CoreThen = map[string]map[string]string{"history/history_during_period": {"history/history_during_period": back(cut, start)}}
	r.home.Mu.Unlock()
	return r, cut, start
}

type stateAt struct {
	State       string `json:"state"`
	LastUpdated string `json:"last_updated"`
}

// statesAt reads the history of the ids from start: each id's states
// with their times.
func (r *running) statesAt(t *testing.T, token string, start time.Time, ids ...string) map[string][]stateAt {
	t.Helper()
	text, isError := r.callToolWith(t, token, "history_read", map[string]any{"start_time": start.UTC().Format(time.RFC3339), "entity_ids": ids})
	var out struct {
		Data struct {
			Entities []struct {
				EntityID string    `json:"entity_id"`
				States   []stateAt `json:"states"`
			} `json:"entities"`
		} `json:"data"`
	}
	if isError || json.Unmarshal([]byte(text), &out) != nil {
		t.Fatalf("history_read: %s", text)
	}
	got := map[string][]stateAt{}
	for _, e := range out.Data.Entities {
		got[e.EntityID] = e.States
	}
	return got
}

// ADR 0042: a cut id's answer holds no state at the start, which the gate
// drops; on the server as main builds it, the tool reads the time before
// the start, and the successor's last state there comes first, with its
// own time. The control, sensor.b, holds its state at the start and is
// not looked back for.
func TestServedCutIDsStartStateComesBackWithItsRealTime(t *testing.T) {
	t.Parallel()
	r, _, start := lookedBack(t,
		func(_, start time.Time) string {
			return historyRows(map[string][][2]string{
				"sensor.a": {{"start", epoch(start)}},
				"sensor.b": {{"start", epoch(start)}},
			})
		},
		func(cut, _ time.Time) string {
			return historyRows(map[string][][2]string{
				"sensor.a": {{"predecessor", epoch(cut.Add(-time.Hour))}, {"successor", epoch(cut.Add(500 * time.Millisecond))}},
			})
		})
	token := r.authorize(t, rules.ProfileLocal)
	got := r.statesAt(t, token, start, "sensor.a", "sensor.b")

	a := got["sensor.a"]
	if len(a) != 1 || a[0].State != "successor" {
		t.Fatalf("sensor.a: %+v, want the successor's state before the start", a)
	}
	if at, err := time.Parse(time.RFC3339Nano, a[0].LastUpdated); err != nil || !at.Before(start) {
		t.Errorf("sensor.a's first state is at %s, want its own time before the start %s", a[0].LastUpdated, start)
	}
	if b := got["sensor.b"]; len(b) != 1 || b[0].State != "start" {
		t.Errorf("the control: %+v, want its state at the start", b)
	}
	if sent := r.sentCommand("history/history_during_period"); sent != 2 {
		t.Errorf("sent %d history reads, want the read and one look-back", sent)
	}
}

// The look-back's answer is cut as the first was: where the time before
// the start holds only the predecessor's states, none of them is
// returned, though the read looks back twice.
func TestServedLookBackHandsOutNoPredecessorsState(t *testing.T) {
	t.Parallel()
	r, _, start := lookedBack(t,
		func(_, start time.Time) string {
			return historyRows(map[string][][2]string{"sensor.a": {{"start", epoch(start)}}})
		},
		func(cut, _ time.Time) string {
			return historyRows(map[string][][2]string{
				"sensor.a": {{"predecessor", epoch(cut.Add(-time.Hour))}, {"last of the predecessor", epoch(cut.Add(-time.Millisecond))}},
			})
		})
	token := r.authorize(t, rules.ProfileLocal)
	if got := r.statesAt(t, token, start, "sensor.a"); len(got["sensor.a"]) != 0 {
		t.Errorf("sensor.a: %s, want no state of the predecessor", fmt.Sprint(got["sensor.a"]))
	}
	if sent := r.sentCommand("history/history_during_period"); sent != 3 {
		t.Errorf("sent %d history reads, want the read and two look-backs", sent)
	}
}
