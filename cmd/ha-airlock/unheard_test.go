// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// setModified makes the stand-in's entity registry hold the sensors, each
// under the registry entry "e-" and its id, with the modified_at given,
// as Core sends it: seconds since the epoch
// (helpers/entity_registry.py:417 @357c709e39a).
func (r *running) setModified(modified map[string]string, ids ...string) {
	list, entries, states := make([]string, 0, len(ids)), make([]string, 0, len(ids)), make([]string, 0, len(ids))
	for _, id := range ids {
		entry := strings.Replace(historyEntry(id, ""), `{"entity_id"`,
			`{"id":"e-`+id+`","modified_at":`+modified[id]+`,"entity_id"`, 1)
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

// modifiedRecorded is recorded with every sensor's entry at modified_at
// 100.5.
func modifiedRecorded(t *testing.T, ids ...string) *running {
	t.Helper()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.setModified(sameModified("100.5", ids...), ids...)
	r.setRules(t, readEverything, readEverythingRemote)
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"`+ids[0]+`","changes":{}}`)
	return r
}

func sameModified(at string, ids ...string) map[string]string {
	out := make(map[string]string, len(ids))
	for _, id := range ids {
		out[id] = at
	}
	return out
}

// restarted stops r and starts a server on its data directory and its
// stand-in, as a stop and a start of the App do.
func (r *running) restarted(t *testing.T) *running {
	t.Helper()
	r.stop()
	next := launch(t, launchSpec{home: r.home, dataDir: r.dataDir, options: `{"public_url":"` + publicURL + `"}`})
	next.waitWatch(t, "watching", func(w watchState) bool { return w.State == "watching" })
	return next
}

// reconnected drops the listening connection, keeps it refused until
// change has run, and waits for the pass that follows its return.
func (r *running) reconnected(t *testing.T, change func()) {
	t.Helper()
	r.home.Mu.Lock()
	r.home.CoreFail = map[string]string{"subscribe_events": "unauthorized"}
	r.home.Mu.Unlock()
	r.home.Events.Drop()
	r.waitWatch(t, "behind", func(w watchState) bool { return w.State == "behind" })
	change()
	r.home.Mu.Lock()
	r.home.CoreFail = nil
	r.home.Mu.Unlock()
	r.waitWatch(t, "watching again", func(w watchState) bool { return w.State == "watching" })
}

// unheardRecords is the results of the audit log's records of ids cut for
// an unheard change.
func (r *running) unheardRecords(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, e := range r.auditEvents(t, "entity_lineage") {
		if s := string(e["result"]); strings.Contains(s, "no event was heard") {
			out = append(out, s)
		}
	}
	return out
}

// ADR 0036, step 6: an entity removed and created again while the App was
// stopped gets its entry back with a new modified_at
// (helpers/entity_registry.py:290,1689-1703,1778-1810 @357c709e39a). The
// next server's first pass cuts it there, for both profiles (the owner's
// decision D3): neither reads the predecessor's states, its statistics
// rows or their sums. The control, an entry whose modified_at stayed, is read whole.
func TestServedRestoreUnderTheSameEntryWhileStoppedIsCut(t *testing.T) {
	t.Parallel()
	first := modifiedRecorded(t, "sensor.a", "sensor.b")
	seen, _ := first.lineageOf(t)
	observed := seen["sensor.a"].FirstObserved
	stopped := time.Now()
	first.setModified(map[string]string{"sensor.a": "200.25", "sensor.b": "100.5"}, "sensor.a", "sensor.b")
	r := first.restarted(t)

	entries, _ := r.lineageOf(t)
	cut := entries["sensor.a"].Unheard
	if cut.IsZero() || !entries["sensor.a"].Removed.IsZero() || !entries["sensor.b"].Unheard.IsZero() {
		t.Fatalf("lineage after the restart: %+v", entries)
	}
	start := observed.Add(-2 * time.Hour).Truncate(time.Second)
	r.answers(historyRows(map[string][][2]string{
		"sensor.a": {{"early", epoch(observed.Add(-time.Hour))}, {"stopped", epoch(stopped)}, {"after", epoch(cut.Add(time.Millisecond))}},
		"sensor.b": {{"early", epoch(observed.Add(-time.Hour))}, {"stopped", epoch(stopped)}, {"after", epoch(cut.Add(time.Millisecond))}},
	}), `{"sensor.a":[`+
		`{"start":`+epochMs(cut.Add(-time.Hour))+`,"end":`+epochMs(cut)+`,"mean":1,"sum":50,"change":1},`+
		`{"start":`+epochMs(cut.Add(time.Hour))+`,"end":`+epochMs(cut.Add(2*time.Hour))+`,"mean":2,"sum":60,"change":10}]}`)

	for _, c := range []struct {
		profile    string
		a, control string
	}{
		{rules.ProfileLocal, "[after]", "[early stopped after]"},
		{rules.ProfileRemote, "[after]", "[stopped after]"},
	} {
		token := r.authorize(t, c.profile)
		got := r.states(t, token, start, "sensor.a", "sensor.b")
		if fmt.Sprint(got["sensor.a"]) != c.a {
			t.Errorf("%s: sensor.a %v, want %s: the predecessor's states cut", c.profile, got["sensor.a"], c.a)
		}
		if fmt.Sprint(got["sensor.b"]) != c.control {
			t.Errorf("%s: the control %v, want %s", c.profile, got["sensor.b"], c.control)
		}
		stats := r.statisticsRows(t, token, start, "sensor.a").Statistics
		if len(stats) != 1 {
			t.Errorf("%s: statistics %+v, want sensor.a's", c.profile, stats)
		}
		for _, s := range stats {
			if len(s.Rows) != 1 || *s.Rows[0].Mean != 2 || s.Rows[0].Sum != nil || s.Rows[0].Change != nil {
				t.Errorf("%s: statistics %+v, want the row after the cut, no sum, no change", c.profile, s.Rows)
			}
		}
	}
}

// The same with the server running and its listening connection lost: the
// first pass of every subscription compares, not only a start's.
func TestServedRestoreWhileTheEventConnectionWasDownIsCut(t *testing.T) {
	t.Parallel()
	r := modifiedRecorded(t, "sensor.a", "sensor.b")
	lost := time.Now()
	r.reconnected(t, func() {
		r.setModified(map[string]string{"sensor.a": "200.25", "sensor.b": "100.5"}, "sensor.a", "sensor.b")
	})
	entries, _ := r.lineageOf(t)
	cut := entries["sensor.a"].Unheard
	if cut.IsZero() || !entries["sensor.b"].Unheard.IsZero() {
		t.Fatalf("lineage after the reconnect: %+v", entries)
	}
	r.answers(historyRows(map[string][][2]string{
		"sensor.a": {{"lost", epoch(lost)}, {"after", epoch(cut.Add(time.Millisecond))}},
		"sensor.b": {{"lost", epoch(lost)}, {"after", epoch(cut.Add(time.Millisecond))}},
	}), `{}`)
	token := r.authorize(t, rules.ProfileLocal)
	got := r.states(t, token, lost.Add(-time.Hour).Truncate(time.Second), "sensor.a", "sensor.b")
	if fmt.Sprint(got["sensor.a"]) != "[after]" || fmt.Sprint(got["sensor.b"]) != "[lost after]" {
		t.Errorf("after the reconnect: %v, want sensor.a cut and the control whole", got)
	}
}

// A socket that died unnoticed hears nothing, and the server goes on
// reading the registry (internal/hacore/listen.go:80-88): a pass that
// runs for another id's event cuts an entry changed with no event naming
// it, though the subscription seems to hold. The control, the id the
// event named, is not cut.
func TestServedChangeNoEventNamedIsCutThoughTheServerListens(t *testing.T) {
	t.Parallel()
	r := modifiedRecorded(t, "sensor.a", "sensor.b")
	r.setModified(map[string]string{"sensor.a": "200.25", "sensor.b": "300"}, "sensor.a", "sensor.b")
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"sensor.b","changes":{"name":null}}`)
	entries, _ := r.lineageOf(t)
	if entries["sensor.a"].Unheard.IsZero() || !entries["sensor.b"].Unheard.IsZero() {
		t.Fatalf("lineage: %+v, want sensor.a cut and sensor.b not", entries)
	}
}

// An entry edited while the server listens fires an event the server
// hears: the new modified_at is taken over, nothing is cut, and the next
// gap compares with it. The control of the mark: it is cleared after the
// first pass of a subscription.
func TestServedEntryEditedWhileListeningKeepsItsHistory(t *testing.T) {
	t.Parallel()
	r := modifiedRecorded(t, "sensor.a")
	r.setModified(map[string]string{"sensor.a": "300"}, "sensor.a")
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"sensor.a","changes":{"name":null}}`)
	entries, _ := r.lineageOf(t)
	if !entries["sensor.a"].Unheard.IsZero() || entries["sensor.a"].EntryModified != "300" {
		t.Fatalf("an edit heard: %+v", entries["sensor.a"])
	}
	r.answers(historyRows(map[string][][2]string{"sensor.a": {{"edited", epoch(time.Now())}}}), `{}`)
	token := r.authorize(t, rules.ProfileLocal)
	if got := r.states(t, token, time.Now().Add(-time.Hour).Truncate(time.Second), "sensor.a"); fmt.Sprint(got["sensor.a"]) != "[edited]" {
		t.Errorf("sensor.a: %v, want it whole", got["sensor.a"])
	}
	if got := r.unheardRecords(t); len(got) != 0 {
		t.Errorf("recorded %v", got)
	}
}

// A lost connection and a restart with nothing changed cut nothing and
// record nothing: the comparison is of Core's own value against the one
// it sent before, unchanged across both (M0 of the plan measured a Core
// restart leaving every one of 2624 entries' modified_at the same).
func TestServedReconnectWithUnchangedEntriesCutsNothing(t *testing.T) {
	t.Parallel()
	r := modifiedRecorded(t, "sensor.a", "sensor.b")
	r.reconnected(t, func() {})
	r = r.restarted(t)
	entries, _ := r.lineageOf(t)
	for _, id := range []string{"sensor.a", "sensor.b"} {
		if !entries[id].Unheard.IsZero() || entries[id].EntryModified != "100.5" {
			t.Errorf("%s: %+v, want no cut", id, entries[id])
		}
	}
	if got := r.unheardRecords(t); len(got) != 0 {
		t.Errorf("recorded %v", got)
	}
}

// The owner learns that ids were cut for an unheard change, how many,
// never which (ADR 0036, decision 4): one entity_lineage record per pass
// that cut, its count, and no entity id in it.
func TestServedUnheardChangesAreCountedNeverNamed(t *testing.T) {
	t.Parallel()
	first := modifiedRecorded(t, "sensor.a", "sensor.b", "sensor.c")
	first.setModified(map[string]string{"sensor.a": "201", "sensor.b": "202", "sensor.c": "100.5"}, "sensor.a", "sensor.b", "sensor.c")
	r := first.restarted(t)
	got := r.unheardRecords(t)
	if len(got) != 1 || !strings.Contains(got[0], "2 entity ids are cut") {
		t.Fatalf("recorded %v, want one record of 2", got)
	}
	if strings.Contains(got[0], "sensor.") {
		t.Errorf("the record names an id: %s", got[0])
	}
}
