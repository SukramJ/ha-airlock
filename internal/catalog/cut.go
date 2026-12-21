// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// The cutters of the two reads of the recorder (ADR 0036). Core keeps a
// removed entity's rows under its id and answers with them for the entity
// that holds the id next (components/recorder/entity_registry.py:20-56
// @4bd327bcfb7); the gate gives each id the time from which its rows are
// the holder's own, and these functions keep only those.

// cutHistory keeps of each cut id's states those whose last update lies
// after both the cut and the start of the period sent. The second bound
// drops the start state: Core reads it with its times as zero and gives it
// the start of the period as its time (recorder/history/__init__.py:115-118,
// recorder/models/state.py:157-160 @4bd327bcfb7), so whether it is the
// predecessor's cannot be told; a state of the period itself lies after
// the start (recorder/history/__init__.py:207). A state without a time is
// dropped as well. The tool then reads the rows before the start, which
// carry their own times, and this cut keeps of those, too, only what lies
// after the cut (history.go, lookBack).
func cutHistory(answer, sent json.RawMessage, cuts map[string]time.Time) (json.RawMessage, error) {
	if len(cuts) == 0 {
		return answer, nil
	}
	var request struct {
		StartTime string `json:"start_time"`
	}
	if err := json.Unmarshal(sent, &request); err != nil {
		return nil, fmt.Errorf("cut the history: read the request: %w", err)
	}
	start, err := time.Parse(time.RFC3339, request.StartTime)
	if err != nil {
		return nil, errors.New("cut the history: the request holds no start time")
	}
	var byID map[string][]json.RawMessage
	if err := json.Unmarshal(answer, &byID); err != nil {
		return nil, fmt.Errorf("cut the history: %w", err)
	}
	for id, states := range byID {
		cut, ok := cuts[id]
		if !ok || cut.IsZero() {
			continue
		}
		after := seconds(latest(cut, start))
		kept := []json.RawMessage{}
		for _, s := range states {
			var at struct {
				LastUpdated *float64 `json:"lu"`
			}
			if json.Unmarshal(s, &at) == nil && at.LastUpdated != nil && *at.LastUpdated > after {
				kept = append(kept, s)
			}
		}
		byID[id] = kept
	}
	return json.Marshal(byID)
}

// cutStatistics keeps of each cut id's rows those whose period starts at
// or after the cut: Core moves the start of a day, a week or a month back
// to the period's boundary (recorder/statistics.py:2167-2195
// @4bd327bcfb7), and a longer row is reduced from the shorter rows of its
// period (:1257-1289). A five-minute row also takes the last state before
// its period (sensor/recorder.py:598-604): where the removal's own state
// row lands in a later period than the cut, the first row kept can carry
// the predecessor's last value in its mean, min and max (ADR 0036, a
// limit stated). Of the rows kept, sum is left out in every one: a sensor's
// sum goes on from the predecessor's last, through every reset
// (sensor/recorder.py:778-785,850-856). change is left out in the first,
// which Core takes against the sum before the period (statistics.py:
// 2094-2109); in the later rows the predecessor's part cancels out. A last
// reset before the cut is the predecessor's (sensor/recorder.py:779,790)
// and left out. mean, min, max and state are the period's own.
func cutStatistics(answer, _ json.RawMessage, cuts map[string]time.Time) (json.RawMessage, error) {
	if len(cuts) == 0 {
		return answer, nil
	}
	var byID map[string][]map[string]json.RawMessage
	if err := json.Unmarshal(answer, &byID); err != nil {
		return nil, fmt.Errorf("cut the statistics: %w", err)
	}
	null := json.RawMessage("null")
	for id, rows := range byID {
		cut, ok := cuts[id]
		if !ok || cut.IsZero() {
			continue
		}
		from := 1000 * seconds(cut)
		kept := []map[string]json.RawMessage{}
		first, earliest := -1, 0.0
		for _, r := range rows {
			start, ok := numberOf(r["start"])
			if !ok || start < from {
				continue
			}
			r["sum"] = null
			if reset, ok := numberOf(r["last_reset"]); ok && reset < from {
				r["last_reset"] = null
			}
			// The first is the earliest, whatever order Core answers in.
			if first < 0 || start < earliest {
				first, earliest = len(kept), start
			}
			kept = append(kept, r)
		}
		if first >= 0 {
			kept[first]["change"] = null
		}
		byID[id] = kept
	}
	return json.Marshal(byID)
}

// cutSummary refuses a summary of a cut id whose period starts before the
// cut, naming the time to start from: an aggregate cannot be cut after the
// fact, and Core builds it from the rows of the whole period. Where the
// period starts at or after the cut, change is left out: Core takes it
// against the sum before the start (statistics.py:1972-2004 @357c709e39a),
// which can be the predecessor's, as the first row's change is in
// cutStatistics. max, mean and min are the period's own: Core reads every
// part of the period from rows that start at or after its start
// (statistics.py:1503-1505, :1910-1955), with the limit cutStatistics
// states for a five-minute row's mean, min and max.
func cutSummary(answer, sent json.RawMessage, cuts map[string]time.Time) (json.RawMessage, error) {
	if len(cuts) == 0 {
		return answer, nil
	}
	var request summaryRequest
	if err := json.Unmarshal(sent, &request); err != nil {
		return nil, fmt.Errorf("cut the summary: read the request: %w", err)
	}
	cut, ok := cuts[request.StatisticID]
	if !ok || cut.IsZero() {
		return answer, nil
	}
	start, err := time.Parse(time.RFC3339, request.FixedPeriod.StartTime)
	if err != nil {
		return nil, errors.New("cut the summary: the request holds no start time")
	}
	if start.Before(cut) {
		// The time named is the first whole second at or after the cut: a
		// start of RFC 3339 without a fraction, as the tool takes it, that
		// is named back is then let through.
		from := cut.Truncate(time.Second)
		if from.Before(cut) {
			from = from.Add(time.Second)
		}
		return nil, fmt.Errorf("the statistic of %s is its entity's own only from %s on; start_time must be that time or later",
			request.StatisticID, from.UTC().Format(time.RFC3339))
	}
	var values map[string]json.RawMessage
	if err := json.Unmarshal(answer, &values); err != nil {
		return nil, fmt.Errorf("cut the summary: %w", err)
	}
	if _, ok := values["change"]; ok {
		values["change"] = json.RawMessage("null")
	}
	return json.Marshal(values)
}

// seconds is t as Core gives a time: seconds since the epoch.
func seconds(t time.Time) float64 {
	return float64(t.Unix()) + float64(t.Nanosecond())/1e9
}

// latest is the later of two times.
func latest(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// numberOf reads a JSON number; false for anything else, null among it.
func numberOf(raw json.RawMessage) (float64, bool) {
	var n *float64
	if raw == nil || json.Unmarshal(raw, &n) != nil || n == nil {
		return 0, false
	}
	return *n, true
}
