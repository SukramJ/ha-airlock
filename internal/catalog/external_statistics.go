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

	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// externalStatisticsList lists the external statistics: series an
// integration writes into the recorder under <source>:<name>, about no
// entity (ADR 0044). The rules decide each by all or by the integration
// that is its source.
func externalStatisticsList() Tool {
	return Tool{
		Name:  "external_statistics_list",
		Title: "List external statistics",
		Description: "Returns the long-term statistics an integration imported into Home Assistant that belong to no " +
			"entity, such as a utility's consumption or an energy price: the statistic id (source:name), its name, its " +
			"units, its unit class and whether it has a mean or a sum. Optionally only those of one type. The owner's " +
			"rules decide what this list holds, by the integration that is a statistic's source. statistics_list lists " +
			"the statistics of entities.",
		Tier:  R0,
		Class: rules.Read, Subjects: Subjects{Source: SourceListed, Of: rules.TargetStatistic},
		Result:    Shape{Items: "statistics", ID: "statistic_id"},
		Endpoints: []Endpoint{Command("recorder/list_statistic_ids")},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "statistic_type": {"type": "string", "enum": ["mean", "sum"], "description": "Only statistics that have a mean, or a sum. All if left out."}
  },
  "additionalProperties": false
}`),
		Handler: runExternalStatisticsList,
	}
}

// external says whether an item of Core's list is an external statistic
// whose source is the part of its id before the colon. Core refuses to
// write any other (components/recorder/statistics.py:2908-2914
// @357c709e39a); one written around that check is not listed, since a
// rule over its source would then decide another integration's series.
func external(s statisticID) bool {
	if !resolve.ValidStatisticID(s.StatisticID) {
		return false
	}
	source, _, _ := strings.Cut(s.StatisticID, ":")
	return s.Source == source
}

func runExternalStatisticsList(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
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
	list := []statisticID{}
	for _, s := range answer {
		if external(s) {
			list = append(list, s)
		}
	}
	out, err := json.Marshal(struct {
		Statistics []statisticID `json:"statistics"`
	}{Statistics: list})
	if err != nil {
		return nil, fmt.Errorf("encode result: %w", err)
	}
	return out, nil
}

// externalStatisticsRead reads the rows of named external statistics.
func externalStatisticsRead() Tool {
	return Tool{
		Name:  "external_statistics_read",
		Title: "Read external statistics",
		Description: "Returns the rows of up to 20 named external statistics, as external_statistics_list names them, " +
			"over a period, a row per hour, day, week or month: mean, min, max, sum, state, change and last reset. The " +
			"period is at most 2000 hours or 2000 days. At most 2000 rows in all; where there are more, the oldest are " +
			"left out and truncated is true. An id Home Assistant holds no external statistic of is refused. " +
			"statistics_read reads the statistics of entities.",
		Tier:  R0,
		Class: rules.Read,
		Subjects: Subjects{
			Source: SourceNamed, Of: rules.TargetStatistic,
			Named: func(args json.RawMessage) ([]string, error) {
				s, err := parseStatisticsOf(args, time.Now(), true)
				if err != nil {
					return nil, err
				}
				return s.ids, nil
			},
		},
		Endpoints: []Endpoint{
			Command("recorder/get_statistics_metadata"),
			Command("recorder/statistics_during_period"),
		},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "statistic_ids": {"type": "array", "minItems": 1, "maxItems": 20, "items": {"type": "string", "maxLength": 255, "pattern": "^[a-z0-9_]{1,32}:[a-z0-9_]{1,254}$"}, "description": "The external statistics, for example [\"tibber:energy_consumption_home\"]."},
    "period": {"type": "string", "enum": ["hour", "day", "week", "month"], "description": "The length of one row."},
    "start_time": {"type": "string", "format": "date-time", "description": "Start of the period, RFC 3339, for example 2026-11-12T08:00:00Z."},
    "end_time": {"type": "string", "format": "date-time", "description": "End of the period. Now if left out."}
  },
  "required": ["statistic_ids", "period", "start_time"],
  "additionalProperties": false
}`),
		Handler: runExternalStatisticsRead,
	}
}

// runExternalStatisticsRead asks for the named statistics' metadata first:
// Core answers rows of an id it holds nothing of as no rows, which would
// read as a series without data, and an id whose stored source is not its
// own prefix is not the series a rule over that source decided.
func runExternalStatisticsRead(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
	s, err := parseStatisticsOf(args, time.Now(), true)
	if err != nil {
		return nil, err
	}
	var meta []statisticID
	if err := core.Call(ctx, "recorder/get_statistics_metadata", map[string]any{"statistic_ids": s.ids}, &meta); err != nil {
		return nil, fmt.Errorf("recorder/get_statistics_metadata: %w", err)
	}
	held := map[string]bool{}
	for _, m := range meta {
		if external(m) {
			held[m.StatisticID] = true
		}
	}
	for _, id := range s.ids {
		if !held[id] {
			return nil, fmt.Errorf("statistic_ids: Home Assistant holds no external statistic %s", id)
		}
	}
	return readStatistics(ctx, core, s)
}
