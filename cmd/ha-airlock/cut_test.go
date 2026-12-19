// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// recorded starts a server whose registry holds the sensors, under rules
// that read everything for both profiles, and waits until the watcher has
// read them.
func recorded(t *testing.T, ids ...string) *running {
	t.Helper()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.setRegistry(ids...)
	r.setRules(t, readEverything, readEverythingRemote)
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"`+ids[0]+`","changes":{}}`)
	return r
}

// setRegistry makes the stand-in's entity registry hold the sensors, each
// under the registry entry "e-" and its id.
func (r *running) setRegistry(ids ...string) {
	entries := make([][2]string, 0, len(ids))
	for _, id := range ids {
		entries = append(entries, [2]string{id, "e-" + id})
	}
	r.setEntries(entries...)
}

// setEntries makes the stand-in's entity registry hold the sensors, each
// under the registry entry given, as every read of it answers
// (registryOf).
func (r *running) setEntries(held ...[2]string) {
	list, entries, states := make([]string, 0, len(held)), make([]string, 0, len(held)), make([]string, 0, len(held))
	for _, h := range held {
		id, entry := h[0], strings.Replace(historyEntry(h[0], ""), `{"entity_id"`, `{"id":"`+h[1]+`","entity_id"`, 1)
		list = append(list, entry)
		entries = append(entries, `"`+id+`":`+entry)
		states = append(states, `{"entity_id":"`+id+`","state":"1","attributes":{}}`)
	}
	r.put(map[string]string{
		"config/area_registry/list":          `[]`,
		"config/entity_registry/list":        "[" + strings.Join(list, ",") + "]",
		"config/entity_registry/get_entries": "{" + strings.Join(entries, ",") + "}",
		"get_states":                         "[" + strings.Join(states, ",") + "]",
	})
}

// answers makes the stand-in answer both reads of the recorder with the
// rows given.
func (r *running) answers(history, statistics string) {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	r.home.CoreResults["history/history_during_period"] = history
	r.home.CoreResults["recorder/statistics_during_period"] = statistics
}

// epoch is t as Core gives a state's time: seconds since the epoch.
func epoch(t time.Time) string { return fmt.Sprintf("%.6f", float64(t.UnixMicro())/1e6) }

// epochMs is t as Core gives a statistics row's time: milliseconds.
func epochMs(t time.Time) string { return strconv.FormatInt(t.UnixMilli(), 10) }

type readHistory struct {
	Entities []struct {
		EntityID string `json:"entity_id"`
		States   []struct {
			State string `json:"state"`
		} `json:"states"`
	} `json:"entities"`
}

type readStatistics struct {
	Statistics []struct {
		StatisticID string `json:"statistic_id"`
		Rows        []struct {
			Mean   *float64 `json:"mean"`
			Sum    *float64 `json:"sum"`
			Change *float64 `json:"change"`
		} `json:"rows"`
	} `json:"statistics"`
}

// states reads the history of the ids from start and returns each id's
// states.
func (r *running) states(t *testing.T, token string, start time.Time, ids ...string) map[string][]string {
	t.Helper()
	text, isError := r.callToolWith(t, token, "history_read", map[string]any{"start_time": start.UTC().Format(time.RFC3339), "entity_ids": ids})
	var out struct {
		Data readHistory `json:"data"`
	}
	if isError || json.Unmarshal([]byte(text), &out) != nil {
		t.Fatalf("history_read: %s", text)
	}
	got := map[string][]string{}
	for _, e := range out.Data.Entities {
		got[e.EntityID] = []string{}
		for _, s := range e.States {
			got[e.EntityID] = append(got[e.EntityID], s.State)
		}
	}
	return got
}

// statisticsRows reads the hourly statistics of the ids from start.
func (r *running) statisticsRows(t *testing.T, token string, start time.Time, ids ...string) readStatistics {
	t.Helper()
	text, isError := r.callToolWith(t, token, "statistics_read",
		map[string]any{"start_time": start.UTC().Format(time.RFC3339), "statistic_ids": ids, "period": "hour"})
	var out struct {
		Data readStatistics `json:"data"`
	}
	if isError || json.Unmarshal([]byte(text), &out) != nil {
		t.Fatalf("statistics_read: %s", text)
	}
	return out.Data
}

// historyRows is Core's compressed history answer: per id, its states as
// (state, time) pairs.
func historyRows(rows map[string][][2]string) string {
	out := map[string][]map[string]any{}
	for id, states := range rows {
		out[id] = []map[string]any{}
		for _, s := range states {
			out[id] = append(out[id], map[string]any{"s": s[0], "lu": json.RawMessage(s[1])})
		}
	}
	data, _ := json.Marshal(out)
	return string(data)
}

// ADR 0036: an entity removed and created again under its id answers with
// its predecessor's rows; on the server as main builds it, the removal an
// event named cuts them out of both reads for a local client: no state
// before it, no start state, no row of statistics that starts before it,
// no sum and no first change. The control, an entity never removed, is
// read whole, its start state and sums among it.
func TestServedRemovedPredecessorsRowsDoNotLeave(t *testing.T) {
	t.Parallel()
	r := recorded(t, "sensor.a", "sensor.b")
	r.fire(t, entityRegistryEv, `{"action":"remove","entity_id":"sensor.a"}`)
	entries, _ := r.lineageOf(t)
	cut := entries["sensor.a"].Removed
	if cut.IsZero() {
		t.Fatalf("no removal recorded: %+v", entries)
	}
	start := cut.Add(-2 * time.Hour).Truncate(time.Second)
	r.answers(historyRows(map[string][][2]string{
		"sensor.a": {{"start", epoch(start)}, {"predecessor", epoch(cut.Add(-time.Hour))}, {"successor", epoch(cut.Add(time.Hour))}},
		"sensor.b": {{"start", epoch(start)}, {"before", epoch(cut.Add(-time.Hour))}, {"after", epoch(cut.Add(time.Hour))}},
	}), `{"sensor.a":[`+
		`{"start":`+epochMs(cut.Add(-time.Hour))+`,"end":`+epochMs(cut)+`,"mean":1,"sum":50,"change":1},`+
		`{"start":`+epochMs(cut.Add(time.Hour))+`,"end":`+epochMs(cut.Add(2*time.Hour))+`,"mean":2,"sum":60,"change":10},`+
		`{"start":`+epochMs(cut.Add(2*time.Hour))+`,"end":`+epochMs(cut.Add(3*time.Hour))+`,"mean":3,"sum":63,"change":3}],`+
		`"sensor.b":[{"start":`+epochMs(cut.Add(-time.Hour))+`,"end":`+epochMs(cut)+`,"mean":1,"sum":7,"change":1}]}`)
	token := r.authorize(t, rules.ProfileLocal)

	got := r.states(t, token, start, "sensor.a", "sensor.b")
	if fmt.Sprint(got["sensor.a"]) != "[successor]" {
		t.Errorf("sensor.a: %v, want the successor's state only", got["sensor.a"])
	}
	if fmt.Sprint(got["sensor.b"]) != "[start before after]" {
		t.Errorf("the control: %v, want it whole", got["sensor.b"])
	}

	stats := r.statisticsRows(t, token, start, "sensor.a", "sensor.b")
	for _, s := range stats.Statistics {
		switch s.StatisticID {
		case "sensor.a":
			if len(s.Rows) != 2 || *s.Rows[0].Mean != 2 || s.Rows[0].Sum != nil || s.Rows[1].Sum != nil ||
				s.Rows[0].Change != nil || s.Rows[1].Change == nil || *s.Rows[1].Change != 3 {
				t.Errorf("sensor.a: %+v, want the two rows after the cut, no sum, no first change", s.Rows)
			}
		case "sensor.b":
			if len(s.Rows) != 1 || s.Rows[0].Sum == nil || *s.Rows[0].Sum != 7 || s.Rows[0].Change == nil {
				t.Errorf("the control: %+v, want it whole", s.Rows)
			}
		}
	}
}

// R2: a remote client reads an id from when ha-airlock first saw it, and
// nothing of an id it never saw; a local client reads both whole, the
// control.
func TestServedRemoteReadStartsAtFirstObserved(t *testing.T) {
	t.Parallel()
	r := recorded(t, "sensor.a")
	entries, _ := r.lineageOf(t)
	first := entries["sensor.a"].FirstObserved
	if first.IsZero() || !entries["sensor.a"].Registered {
		t.Fatalf("sensor.a was not observed: %+v", entries)
	}
	// sensor.new is registered after the last read: no read saw it.
	r.setRegistry("sensor.a", "sensor.new")
	start := first.Add(-2 * time.Hour).Truncate(time.Second)
	r.answers(historyRows(map[string][][2]string{
		// After the first sight, and before the read: a client of the
		// remote profile reads an id no read saw from the read's time on.
		"sensor.a":   {{"before", epoch(first.Add(-time.Hour))}, {"after", epoch(first.Add(time.Millisecond))}},
		"sensor.new": {{"unseen", epoch(first.Add(time.Millisecond))}},
	}), `{}`)

	remote := r.authorize(t, rules.ProfileRemote)
	got := r.states(t, remote, start, "sensor.a", "sensor.new")
	if fmt.Sprint(got["sensor.a"]) != "[after]" || len(got["sensor.new"]) != 0 {
		t.Errorf("remote: %v, want sensor.a from its first sight and nothing of sensor.new", got)
	}
	local := r.authorize(t, rules.ProfileLocal)
	got = r.states(t, local, start, "sensor.a", "sensor.new")
	if fmt.Sprint(got["sensor.a"]) != "[before after]" || fmt.Sprint(got["sensor.new"]) != "[unseen]" {
		t.Errorf("local: %v, want both whole", got)
	}
}

// Core moves a renamed entity's rows to its new id, a removed
// predecessor's among them (components/recorder/entity_registry.py:30-37
// @4bd327bcfb7). The new id takes the cut of the one it left, for a local
// client too; the control is read before the rename, cut the same way.
func TestServedRenamedSuccessorKeepsItsPredecessorsCut(t *testing.T) {
	t.Parallel()
	r := recorded(t, "sensor.a")
	r.fire(t, entityRegistryEv, `{"action":"remove","entity_id":"sensor.a"}`)
	entries, _ := r.lineageOf(t)
	cut := entries["sensor.a"].Removed
	r.setEntries([2]string{"sensor.b", "e-sensor.a"})
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"sensor.b","old_entity_id":"sensor.a","changes":{"entity_id":"sensor.a"}}`)
	start := cut.Add(-2 * time.Hour).Truncate(time.Second)
	r.answers(historyRows(map[string][][2]string{
		"sensor.b": {{"predecessor", epoch(cut.Add(-time.Hour))}, {"successor", epoch(cut.Add(time.Millisecond))}},
	}), `{}`)
	token := r.authorize(t, rules.ProfileLocal)
	if got := r.states(t, token, start, "sensor.b"); fmt.Sprint(got["sensor.b"]) != "[successor]" {
		t.Errorf("sensor.b: %v, want the predecessor's state cut", got["sensor.b"])
	}
}
