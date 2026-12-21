// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// The summary of one statistic over a period: Core's own aggregate of the
// hourly and five-minute rows, its maximum, mean, minimum and change
// (components/recorder/websocket_api.py:181-217, statistics.py:1860-2010
// @357c709e39a), as the statistic card of the dashboard asks for it
// (frontend src/data/recorder.ts:258-294 @63aba4e08ea). ADR 0045.

// statisticsSummary summarises one entity's statistic.
func statisticsSummary() Tool {
	return Tool{
		Name:  "statistics_summary",
		Title: "Summarise a long-term statistic",
		Description: "Returns the maximum, mean, minimum and change of one entity's long-term statistic over a period, " +
			"as Home Assistant computes them from its hourly and 5-minute rows, in the unit the entity states now. A value the statistic does not keep " +
			"is null. Where an earlier entity held the same id and was removed, a period that starts before ha-airlock " +
			"saw it change is refused, naming the time to start from, and change is null; a client of the remote " +
			"profile reads only from when ha-airlock first saw the entity, the same way. statistics_read returns rows.",
		Tier:  R0,
		Class: rules.Read,
		Subjects: Subjects{
			Source: SourceNamed, Of: rules.TargetEntity, Recorded: true,
			Named: func(args json.RawMessage) ([]string, error) {
				s, err := parseSummary(args, time.Now(), false)
				if err != nil {
					return nil, err
				}
				return []string{s.id}, nil
			},
		},
		Endpoints: []Endpoint{Command("recorder/statistic_during_period").withCut(cutSummaryKind)},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "statistic_id": {"type": "string", "pattern": "^[a-z0-9_]{1,64}\\.[a-z0-9_]{1,128}$", "description": "The entity, for example sensor.energy_total. An external statistic, whose id holds a colon, is summarised by external_statistics_summary."},
    "start_time": {"type": "string", "format": "date-time", "description": "Start of the period, RFC 3339, for example 2026-11-12T08:00:00Z."},
    "end_time": {"type": "string", "format": "date-time", "description": "End of the period. Now if left out."}
  },
  "required": ["statistic_id", "start_time"],
  "additionalProperties": false
}`),
		Handler: runStatisticsSummary,
	}
}

// externalStatisticsSummary summarises one external statistic.
func externalStatisticsSummary() Tool {
	return Tool{
		Name:  "external_statistics_summary",
		Title: "Summarise an external statistic",
		Description: "Returns the maximum, mean, minimum and change of one external statistic, as " +
			"external_statistics_list names it, over a period, as Home Assistant computes them from its rows. A value " +
			"the statistic does not keep is null. An id Home Assistant holds no external statistic of is refused. " +
			"statistics_summary summarises the statistic of an entity.",
		Tier:  R0,
		Class: rules.Read,
		Subjects: Subjects{
			Source: SourceNamed, Of: rules.TargetStatistic,
			Named: func(args json.RawMessage) ([]string, error) {
				s, err := parseSummary(args, time.Now(), true)
				if err != nil {
					return nil, err
				}
				return []string{s.id}, nil
			},
		},
		Endpoints: []Endpoint{
			Command("recorder/get_statistics_metadata"),
			Command("recorder/statistic_during_period"),
		},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "statistic_id": {"type": "string", "maxLength": 255, "pattern": "^[a-z0-9_]{1,32}:[a-z0-9_]{1,254}$", "description": "The external statistic, for example tibber:energy_consumption_home."},
    "start_time": {"type": "string", "format": "date-time", "description": "Start of the period, RFC 3339, for example 2026-11-12T08:00:00Z."},
    "end_time": {"type": "string", "format": "date-time", "description": "End of the period. Now if left out."}
  },
  "required": ["statistic_id", "start_time"],
  "additionalProperties": false
}`),
		Handler: runExternalStatisticsSummary,
	}
}

// summary is a checked summary call.
type summary struct {
	id         string
	start, end time.Time
}

// parseSummary checks a summary of an entity's statistic, or of an
// external statistic where external is set.
func parseSummary(args json.RawMessage, now time.Time, external bool) (summary, error) {
	in := struct {
		StatisticID string  `json:"statistic_id"`
		StartTime   string  `json:"start_time"`
		EndTime     *string `json:"end_time"`
	}{}
	if err := decodeArgs(args, &in); err != nil {
		return summary{}, err
	}
	switch {
	case external && !rules.ValidStatisticID(in.StatisticID):
		return summary{}, errors.New("statistic_id must be the id of an external statistic such as tibber:energy_consumption_home")
	case !external && strings.Contains(in.StatisticID, ":"):
		return summary{}, fmt.Errorf("statistic_id: %s is an external statistic, summarised by external_statistics_summary", in.StatisticID)
	case !external && !entityIDShape.MatchString(in.StatisticID):
		return summary{}, errors.New("statistic_id must be an entity id such as sensor.energy_total")
	}
	start, end, err := period(in.StartTime, in.EndTime, now)
	if err != nil {
		return summary{}, err
	}
	return summary{id: in.StatisticID, start: start, end: end}, nil
}

// summaryRequest is the request sent: a fixed period with both times and
// every type named, so that what Core answers is what the tool asked for.
// No units are sent: Core answers in the unit the entity states now
// (components/recorder/statistics.py:2006-2019 @357c709e39a).
type summaryRequest struct {
	StatisticID string        `json:"statistic_id"`
	FixedPeriod summaryPeriod `json:"fixed_period"`
	Types       []string      `json:"types"`
}

type summaryPeriod struct {
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

// summaryValues is Core's answer, each value its own key; an empty object
// where Core holds nothing of the id (statistics.py:1877-1885).
type summaryValues struct {
	Max    *float64 `json:"max"`
	Mean   *float64 `json:"mean"`
	Min    *float64 `json:"min"`
	Change *float64 `json:"change"`
}

type summaryOut struct {
	StatisticID string   `json:"statistic_id"`
	StartTime   string   `json:"start_time"`
	EndTime     string   `json:"end_time"`
	Max         *float64 `json:"max"`
	Mean        *float64 `json:"mean"`
	Min         *float64 `json:"min"`
	Change      *float64 `json:"change"`
}

func runStatisticsSummary(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
	s, err := parseSummary(args, time.Now(), false)
	if err != nil {
		return nil, err
	}
	return readSummary(ctx, core, s)
}

// runExternalStatisticsSummary asks for the statistic's metadata first, as
// external_statistics_read does: Core answers an id it holds nothing of
// with an empty object, which would read as a statistic without values.
func runExternalStatisticsSummary(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
	s, err := parseSummary(args, time.Now(), true)
	if err != nil {
		return nil, err
	}
	var meta []statisticID
	if err := core.Call(ctx, "recorder/get_statistics_metadata", map[string]any{"statistic_ids": []string{s.id}}, &meta); err != nil {
		return nil, fmt.Errorf("recorder/get_statistics_metadata: %w", err)
	}
	held := false
	for _, m := range meta {
		held = held || (m.StatisticID == s.id && external(m))
	}
	if !held {
		return nil, fmt.Errorf("statistic_id: Home Assistant holds no external statistic %s", s.id)
	}
	return readSummary(ctx, core, s)
}

func readSummary(ctx context.Context, core Core, s summary) (json.RawMessage, error) {
	request := summaryRequest{
		StatisticID: s.id,
		FixedPeriod: summaryPeriod{StartTime: s.start.Format(time.RFC3339), EndTime: s.end.Format(time.RFC3339)},
		Types:       []string{"change", "max", "mean", "min"},
	}
	var answer summaryValues
	if err := core.Call(ctx, "recorder/statistic_during_period", request, &answer); err != nil {
		return nil, fmt.Errorf("recorder/statistic_during_period: %w", err)
	}
	out, err := json.Marshal(summaryOut{
		StatisticID: s.id,
		StartTime:   request.FixedPeriod.StartTime,
		EndTime:     request.FixedPeriod.EndTime,
		Max:         answer.Max,
		Mean:        answer.Mean,
		Min:         answer.Min,
		Change:      answer.Change,
	})
	if err != nil {
		return nil, fmt.Errorf("encode result: %w", err)
	}
	return out, nil
}
