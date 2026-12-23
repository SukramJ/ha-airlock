// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// The bounds of a read of the recorder (ADR 0022, decisions 4 and 5): an
// answer of Core is one WebSocket frame, and a week of a chatty sensor
// holds a hundred thousand states, so the tools ask for little and cut
// what is still too much.
const (
	recordedMaxIDs   = 20
	recordedMaxItems = 2000
	historyMaxWindow = 7 * 24 * time.Hour
)

// lookBacks are how far before the start a history read looks for an id's
// state at the start where Core's answer holds none (ADR 0042): a day,
// then, for the ids still without, the tool's own longest period. Each
// look-back reads the whole span up to the start, so that no row falls
// between two of them.
var lookBacks = []time.Duration{24 * time.Hour, historyMaxWindow}

// statisticsWindow bounds the window of a statistics read by its period,
// so that one id holds about 2000 rows at most; a week and a month are
// bounded by the rows Core keeps of them, zero. ok is false for a period
// that is none of the five.
func statisticsWindow(period string) (window time.Duration, text string, ok bool) {
	switch period {
	case "5minute":
		return 7 * 24 * time.Hour, "7 days", true
	case "hour":
		return 2000 * time.Hour, "2000 hours", true
	case "day":
		return 2000 * 24 * time.Hour, "2000 days", true
	case "week", "month":
		return 0, "", true
	}
	return 0, "", false
}

// historyRead reads the states named entities had over a period of time.
func historyRead() Tool {
	return Tool{
		Name:  "history_read",
		Title: "Read entity history",
		Description: "Returns the states up to 20 named entities had over a period of at most 7 days, oldest first, " +
			"with the time of each change. At most 2000 states in all; where there are more, the oldest are left " +
			"out and truncated is true. The first state is the one at the start of the period, with the start as its " +
			"time; where Home Assistant holds none, it is the last state of the 7 days before the start that the " +
			"filters keep, with its own time. Where an earlier entity held the same id and was removed, only the " +
			"states after ha-airlock saw it change are returned; a client of the remote profile reads only from " +
			"when ha-airlock first saw the entity, and every client reads a text only from when ha-airlock first " +
			"saw it in text mode.",
		Tier:  R0,
		Class: rules.Read,
		Subjects: Subjects{
			Source: SourceNamed, Of: rules.TargetEntity, Recorded: true,
			Named: func(args json.RawMessage) ([]string, error) {
				h, err := parseHistory(args, time.Now())
				if err != nil {
					return nil, err
				}
				return h.ids, nil
			},
		},
		Endpoints: []Endpoint{Command("history/history_during_period").withCut(cutHistoryKind)},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "start_time": {"type": "string", "format": "date-time", "description": "Start of the period, RFC 3339, for example 2026-11-12T08:00:00Z."},
    "end_time": {"type": "string", "format": "date-time", "description": "End of the period, at most 7 days after start_time. Now if left out."},
    "entity_ids": {"type": "array", "minItems": 1, "maxItems": 20, "items": {"type": "string", "pattern": "^[a-z0-9_]{1,64}\\.[a-z0-9_]{1,128}$"}, "description": "The entities, for example [\"sensor.outdoor_temperature\"]."},
    "include_attributes": {"type": "boolean", "description": "Whether each state carries its attributes. Default false."},
    "significant_changes_only": {"type": "boolean", "description": "Whether only changes of the state are returned, not changes of attributes alone. Default true."}
  },
  "required": ["start_time", "entity_ids"],
  "additionalProperties": false
}`),
		Handler: runHistoryRead,
	}
}

// history is a checked history_read call.
type history struct {
	ids        []string
	start      time.Time
	params     map[string]any // a JSON object of mixed values: what any is for here
	attributes bool
}

func parseHistory(args json.RawMessage, now time.Time) (history, error) {
	in := struct {
		StartTime              string   `json:"start_time"`
		EndTime                *string  `json:"end_time"`
		EntityIDs              []string `json:"entity_ids"`
		IncludeAttributes      bool     `json:"include_attributes"`
		SignificantChangesOnly *bool    `json:"significant_changes_only"`
	}{}
	if err := decodeArgs(args, &in); err != nil {
		return history{}, err
	}
	start, end, err := period(in.StartTime, in.EndTime, now)
	if err != nil {
		return history{}, err
	}
	if end.Sub(start) > historyMaxWindow {
		return history{}, errors.New("the period from start_time to end_time must be at most 7 days")
	}
	if err := recordedIDs("entity_ids", in.EntityIDs, func(id string) error {
		if !entityIDShape.MatchString(id) {
			return errors.New("entity_ids must be entity ids such as sensor.outdoor_temperature")
		}
		return nil
	}); err != nil {
		return history{}, err
	}
	significant := true
	if in.SignificantChangesOnly != nil {
		significant = *in.SignificantChangesOnly
	}
	// Every parameter is sent, so that a default of Core that changes
	// cannot change what the tool reads.
	// The start as it is sent: RFC 3339 without a fraction of a second,
	// which is the time Core gives its state at the start (lookBack).
	return history{
		ids: in.EntityIDs, start: start.Truncate(time.Second),
		params: map[string]any{
			"start_time":               start.Format(time.RFC3339),
			"end_time":                 end.Format(time.RFC3339),
			"entity_ids":               in.EntityIDs,
			"include_start_time_state": true,
			"significant_changes_only": significant,
			// Core's minimal response keeps an entity's attributes on its
			// first state only and drops the states whose state did not
			// change (measured on Core 2026.12.0, notes/r0-diagnose-plan.md
			// §5a, M3d): asked for attributes, the tool asks for every row.
			"minimal_response": !in.IncludeAttributes,
			"no_attributes":    !in.IncludeAttributes,
		},
		attributes: in.IncludeAttributes,
	}, nil
}

// period checks the period of a read of the recorder: a start, and an end
// after it that is now when left out.
func period(startTime string, endTime *string, now time.Time) (start, end time.Time, err error) {
	start, err = time.Parse(time.RFC3339, startTime)
	if err != nil {
		return start, end, errors.New("start_time must be a time such as 2026-11-12T08:00:00Z")
	}
	end = now
	if endTime != nil {
		if end, err = time.Parse(time.RFC3339, *endTime); err != nil {
			return start, end, errors.New("end_time must be a time such as 2026-11-12T09:00:00Z")
		}
	}
	if !end.After(start) {
		return start, end, errors.New("end_time must be a time after start_time")
	}
	return start, end, nil
}

// recordedIDs checks the ids a read of the recorder names: between one
// and recordedMaxIDs, each once, each passing check.
func recordedIDs(arg string, ids []string, check func(string) error) error {
	if len(ids) < 1 || len(ids) > recordedMaxIDs {
		return fmt.Errorf("%s must name between 1 and %d ids", arg, recordedMaxIDs)
	}
	for i, id := range ids {
		if err := check(id); err != nil {
			return err
		}
		if slices.Contains(ids[:i], id) {
			return fmt.Errorf("%s names %s twice", arg, id)
		}
	}
	return nil
}

// recordedState is one state as Core's minimal, compressed history answer
// holds it: the state, its attributes and the times in seconds since the
// epoch, the time of the last change left out where it is the time of the
// last update.
type recordedState struct {
	State       *string         `json:"s"`
	Attributes  json.RawMessage `json:"a"`
	LastChanged *float64        `json:"lc"`
	LastUpdated float64         `json:"lu"`
}

// historyState is one state as the tool returns it.
type historyState struct {
	State       *string         `json:"state"`
	Attributes  json.RawMessage `json:"attributes,omitempty"`
	LastChanged string          `json:"last_changed,omitempty"`
	LastUpdated string          `json:"last_updated"`
}

type historyEntity struct {
	EntityID string         `json:"entity_id"`
	States   []historyState `json:"states"`
}

func runHistoryRead(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
	h, err := parseHistory(args, time.Now())
	if err != nil {
		return nil, err
	}
	var answer map[string][]recordedState
	if err := core.Call(ctx, "history/history_during_period", h.params, &answer); err != nil {
		return nil, fmt.Errorf("history/history_during_period: %w", err)
	}

	if answer == nil {
		answer = map[string][]recordedState{}
	}
	if err := lookBack(ctx, core, h, answer); err != nil {
		return nil, err
	}

	// Only the ids asked for, in their order: a key of Core's answer that
	// was not asked for is about an entity no rule decided.
	asked := make([][]recordedState, len(h.ids))
	times := make([][]float64, len(h.ids))
	for i, id := range h.ids {
		asked[i] = answer[id]
		for _, s := range asked[i] {
			times[i] = append(times[i], s.LastUpdated)
		}
	}
	keep, truncated := newest(times)

	entities := make([]historyEntity, len(h.ids))
	for i, id := range h.ids {
		entities[i] = historyEntity{EntityID: id, States: []historyState{}}
		for j, s := range asked[i] {
			if !keep[i][j] {
				continue
			}
			out := historyState{State: s.State, LastUpdated: epochSeconds(s.LastUpdated)}
			if h.attributes {
				out.Attributes = s.Attributes
			}
			if s.LastChanged != nil {
				out.LastChanged = epochSeconds(*s.LastChanged)
			}
			entities[i].States = append(entities[i].States, out)
		}
	}
	out, err := json.Marshal(struct {
		Entities  []historyEntity `json:"entities"`
		Truncated bool            `json:"truncated"`
	}{Entities: entities, Truncated: truncated})
	if err != nil {
		return nil, fmt.Errorf("encode result: %w", err)
	}
	return out, nil
}

// lookBack gives each id whose answer holds no state at the start the last
// state it had before, with its real times, looked for as lookBacks say.
//
// Core's state at the start is the last row before it, given the start
// as its time (components/recorder/history/__init__.py:116, :733-828,
// :882-900, models/state.py:157-158 @357c709e39a); the rows of a period lie strictly
// after its start and before its end (history/__init__.py:207-210). An id
// whose answer holds no state at the start either has no row before it
// or was cut: the gate drops a cut id's start state, whose real time no
// answer carries (cut.go). A read without the state at the start
// returns the rows before the start with their own times
// (history/__init__.py:215-216), and the gate cuts that answer as it cut
// the first: what lies before the cut never reaches the tool. The
// caller's filters are kept, so the state found is the last one the
// caller asked for, where Core's state at the start is the last row of
// any kind. Without the state at the start, Core answers nothing where no
// named entity's state changed after the period's start
// (components/history/websocket_api.py:152-165, helpers.py:10-23): a row
// of attributes alone in the look-back is then not found.
func lookBack(ctx context.Context, core Core, h history, answer map[string][]recordedState) error {
	at := seconds(h.start)
	var without []string
	for _, id := range h.ids {
		if !slices.ContainsFunc(answer[id], func(s recordedState) bool { return s.LastUpdated == at }) {
			without = append(without, id)
		}
	}
	for _, back := range lookBacks {
		if len(without) == 0 {
			return nil
		}
		params := maps.Clone(h.params)
		params["start_time"] = h.start.Add(-back).Format(time.RFC3339)
		params["end_time"] = h.start.Format(time.RFC3339)
		params["entity_ids"] = without
		params["include_start_time_state"] = false
		var earlier map[string][]recordedState
		if err := core.Call(ctx, "history/history_during_period", params, &earlier); err != nil {
			return fmt.Errorf("history/history_during_period, the state at the start: %w", err)
		}
		var still []string
		for _, id := range without {
			last, found := recordedState{}, false
			for _, s := range earlier[id] {
				// The latest, whatever order Core answers in; a row at or
				// after the start is not one before it.
				if s.LastUpdated < at && (!found || s.LastUpdated > last.LastUpdated) {
					last, found = s, true
				}
			}
			if !found {
				still = append(still, id)
				continue
			}
			answer[id] = append([]recordedState{last}, answer[id]...)
		}
		without = still
	}
	return nil
}

// newest marks which of the items, given by their time per id, are kept:
// the recordedMaxItems newest across all ids. It reports whether any was
// left out.
func newest(times [][]float64) (keep [][]bool, truncated bool) {
	type ref struct {
		id, item int
		at       float64
	}
	var all []ref
	keep = make([][]bool, len(times))
	for i, ts := range times {
		keep[i] = make([]bool, len(ts))
		for j, at := range ts {
			keep[i][j] = true
			all = append(all, ref{id: i, item: j, at: at})
		}
	}
	if len(all) <= recordedMaxItems {
		return keep, false
	}
	slices.SortStableFunc(all, func(a, b ref) int {
		switch {
		case a.at < b.at:
			return -1
		case a.at > b.at:
			return 1
		}
		return 0
	})
	for _, r := range all[:len(all)-recordedMaxItems] {
		keep[r.id][r.item] = false
	}
	return keep, true
}

// epochSeconds writes a time in seconds since the epoch, as Core's
// history gives it to the microsecond, as RFC 3339 in UTC.
func epochSeconds(s float64) string {
	return time.UnixMicro(int64(math.Round(s * 1e6))).UTC().Format(time.RFC3339Nano)
}

// epochMillis writes a time in milliseconds since the epoch, as Core's
// statistics give it, as RFC 3339 in UTC.
func epochMillis(ms float64) string {
	return time.UnixMicro(int64(math.Round(ms * 1e3))).UTC().Format(time.RFC3339Nano)
}

// statisticsList lists what the recorder keeps statistics of.
func statisticsList() Tool {
	return Tool{
		Name:  "statistics_list",
		Title: "List long-term statistics",
		Description: "Returns the entities Home Assistant keeps long-term statistics of: the statistic id, its " +
			"name, its units, its unit class and whether it has a mean or a sum. Optionally only those of one type.",
		Tier:  R0,
		Class: rules.Read, Subjects: Subjects{Source: SourceListed, Of: rules.TargetEntity},
		Result:    Shape{Items: "statistics", ID: "statistic_id", Registered: true},
		Endpoints: []Endpoint{Command("recorder/list_statistic_ids")},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "statistic_type": {"type": "string", "enum": ["mean", "sum"], "description": "Only statistics that have a mean, or a sum. All if left out."}
  },
  "additionalProperties": false
}`),
		Handler: runStatisticsList,
	}
}

// statisticID is one item of Core's list of statistic ids, with exactly
// the fields it is passed on with.
type statisticID struct {
	StatisticID                 string  `json:"statistic_id"`
	DisplayUnitOfMeasurement    *string `json:"display_unit_of_measurement"`
	StatisticsUnitOfMeasurement *string `json:"statistics_unit_of_measurement"`
	HasMean                     bool    `json:"has_mean"`
	HasSum                      bool    `json:"has_sum"`
	MeanType                    *int    `json:"mean_type"`
	Name                        *string `json:"name"`
	Source                      string  `json:"source"`
	UnitClass                   *string `json:"unit_class"`
}

func runStatisticsList(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
	in := struct {
		StatisticType *string `json:"statistic_type"`
	}{}
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	var params map[string]string
	if in.StatisticType != nil {
		if *in.StatisticType != "mean" && *in.StatisticType != "sum" {
			return nil, errors.New("statistic_type must be mean or sum")
		}
		params = map[string]string{"statistic_type": *in.StatisticType}
	}
	var answer []statisticID
	if err := core.Call(ctx, "recorder/list_statistic_ids", params, &answer); err != nil {
		return nil, fmt.Errorf("recorder/list_statistic_ids: %w", err)
	}
	// An external statistic, whose id holds a colon, is about no entity:
	// no rule can select it, so it is not listed.
	list := []statisticID{}
	for _, s := range answer {
		if strings.Contains(s.StatisticID, ":") || !entityIDShape.MatchString(s.StatisticID) {
			continue
		}
		list = append(list, s)
	}
	out, err := json.Marshal(struct {
		Statistics []statisticID `json:"statistics"`
	}{Statistics: list})
	if err != nil {
		return nil, fmt.Errorf("encode result: %w", err)
	}
	return out, nil
}

// statisticsRead reads the long-term statistics of named entities.
func statisticsRead() Tool {
	return Tool{
		Name:  "statistics_read",
		Title: "Read long-term statistics",
		Description: "Returns the long-term statistics of up to 20 named entities over a period, a row per " +
			"5 minutes, hour, day, week or month: mean, min, max, sum, state, change and last reset. The period " +
			"is at most 7 days of 5-minute rows, 2000 hours or 2000 days. At most 2000 rows in all; where there " +
			"are more, the oldest are left out and truncated is true. Where an earlier entity held the same id and " +
			"was removed, only the rows that start after ha-airlock saw it change are returned, with no sum and no " +
			"change in the first; a client of the remote profile reads only from when ha-airlock first saw the " +
			"entity, the same way.",
		Tier:  R0,
		Class: rules.Read,
		Subjects: Subjects{
			Source: SourceNamed, Of: rules.TargetEntity, Recorded: true,
			Named: func(args json.RawMessage) ([]string, error) {
				s, err := parseStatistics(args, time.Now())
				if err != nil {
					return nil, err
				}
				return s.ids, nil
			},
		},
		Endpoints: []Endpoint{Command("recorder/statistics_during_period").withCut(cutStatisticsKind)},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "statistic_ids": {"type": "array", "minItems": 1, "maxItems": 20, "items": {"type": "string", "pattern": "^[a-z0-9_]{1,64}\\.[a-z0-9_]{1,128}$"}, "description": "The entities, for example [\"sensor.energy_total\"]. An external statistic, whose id holds a colon, is not read."},
    "period": {"type": "string", "enum": ["5minute", "hour", "day", "week", "month"], "description": "The length of one row."},
    "start_time": {"type": "string", "format": "date-time", "description": "Start of the period, RFC 3339, for example 2026-11-12T08:00:00Z."},
    "end_time": {"type": "string", "format": "date-time", "description": "End of the period. Now if left out."}
  },
  "required": ["statistic_ids", "period", "start_time"],
  "additionalProperties": false
}`),
		Handler: runStatisticsRead,
	}
}

// statistics is a checked statistics_read call.
type statistics struct {
	ids    []string
	params map[string]any // a JSON object of mixed values: what any is for here
}

func parseStatistics(args json.RawMessage, now time.Time) (statistics, error) {
	return parseStatisticsOf(args, now, false)
}

// parseStatisticsOf checks a read of entities' statistics, or of external
// statistics where external is set: their ids are <source>:<name>, and
// rows of 5 minutes are not asked for, since Core imports an external
// statistic by the hour (components/recorder/statistics.py:2849-2853
// @357c709e39a).
func parseStatisticsOf(args json.RawMessage, now time.Time, external bool) (statistics, error) {
	in := struct {
		StatisticIDs []string `json:"statistic_ids"`
		Period       string   `json:"period"`
		StartTime    string   `json:"start_time"`
		EndTime      *string  `json:"end_time"`
	}{}
	if err := decodeArgs(args, &in); err != nil {
		return statistics{}, err
	}
	if err := recordedIDs("statistic_ids", in.StatisticIDs, func(id string) error {
		if external {
			if !rules.ValidStatisticID(id) {
				return errors.New("statistic_ids must be ids of external statistics such as tibber:energy_consumption_home")
			}
			return nil
		}
		if strings.Contains(id, ":") {
			return fmt.Errorf("statistic_ids: %s is an external statistic, which is not read", id)
		}
		if !entityIDShape.MatchString(id) {
			return errors.New("statistic_ids must be entity ids such as sensor.energy_total")
		}
		return nil
	}); err != nil {
		return statistics{}, err
	}
	window, text, ok := statisticsWindow(in.Period)
	if external && (in.Period == "5minute" || !ok) {
		return statistics{}, errors.New("period must be hour, day, week or month: an external statistic is kept by the hour")
	}
	if !ok {
		return statistics{}, errors.New("period must be 5minute, hour, day, week or month")
	}
	start, end, err := period(in.StartTime, in.EndTime, now)
	if err != nil {
		return statistics{}, err
	}
	if window > 0 && end.Sub(start) > window {
		return statistics{}, fmt.Errorf("the period from start_time to end_time must be at most %s for rows of %s", text, in.Period)
	}
	return statistics{
		ids: in.StatisticIDs,
		params: map[string]any{
			"start_time":    start.Format(time.RFC3339),
			"end_time":      end.Format(time.RFC3339),
			"statistic_ids": in.StatisticIDs,
			"period":        in.Period,
			// Every field of a row, named, so that what Core sends is what
			// the tool asked for.
			"types": []string{"change", "last_reset", "max", "mean", "min", "state", "sum"},
		},
	}, nil
}

// statisticsRow is one row as Core gives it, its times in milliseconds
// since the epoch.
type statisticsRow struct {
	Start     float64  `json:"start"`
	End       float64  `json:"end"`
	Mean      *float64 `json:"mean"`
	Min       *float64 `json:"min"`
	Max       *float64 `json:"max"`
	Sum       *float64 `json:"sum"`
	State     *float64 `json:"state"`
	Change    *float64 `json:"change"`
	LastReset *float64 `json:"last_reset"`
}

// statisticsOutRow is one row as the tool returns it.
type statisticsOutRow struct {
	Start     string   `json:"start"`
	End       string   `json:"end"`
	Mean      *float64 `json:"mean"`
	Min       *float64 `json:"min"`
	Max       *float64 `json:"max"`
	Sum       *float64 `json:"sum"`
	State     *float64 `json:"state"`
	Change    *float64 `json:"change"`
	LastReset *string  `json:"last_reset"`
}

type statisticsOut struct {
	StatisticID string             `json:"statistic_id"`
	Rows        []statisticsOutRow `json:"rows"`
}

func runStatisticsRead(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
	s, err := parseStatistics(args, time.Now())
	if err != nil {
		return nil, err
	}
	return readStatistics(ctx, core, s)
}

// readStatistics reads the rows of a checked call and returns them, the
// newest kept where there are more than the bound.
func readStatistics(ctx context.Context, core Core, s statistics) (json.RawMessage, error) {
	var answer map[string][]statisticsRow
	if err := core.Call(ctx, "recorder/statistics_during_period", s.params, &answer); err != nil {
		return nil, fmt.Errorf("recorder/statistics_during_period: %w", err)
	}
	asked := make([][]statisticsRow, len(s.ids))
	times := make([][]float64, len(s.ids))
	for i, id := range s.ids {
		asked[i] = answer[id]
		for _, r := range asked[i] {
			times[i] = append(times[i], r.Start)
		}
	}
	keep, truncated := newest(times)

	list := make([]statisticsOut, len(s.ids))
	for i, id := range s.ids {
		list[i] = statisticsOut{StatisticID: id, Rows: []statisticsOutRow{}}
		for j, r := range asked[i] {
			if !keep[i][j] {
				continue
			}
			row := statisticsOutRow{
				Start: epochMillis(r.Start), End: epochMillis(r.End),
				Mean: r.Mean, Min: r.Min, Max: r.Max, Sum: r.Sum, State: r.State, Change: r.Change,
			}
			if r.LastReset != nil {
				reset := epochMillis(*r.LastReset)
				row.LastReset = &reset
			}
			list[i].Rows = append(list[i].Rows, row)
		}
	}
	out, err := json.Marshal(struct {
		Statistics []statisticsOut `json:"statistics"`
		Truncated  bool            `json:"truncated"`
	}{Statistics: list, Truncated: truncated})
	if err != nil {
		return nil, fmt.Errorf("encode result: %w", err)
	}
	return out, nil
}
