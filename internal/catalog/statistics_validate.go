// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// statisticsValidate lists what Home Assistant finds wrong with the
// statistics of entities: the check the statistics page of the developer
// tools runs (ADR 0045).
func statisticsValidate() Tool {
	return Tool{
		Name:  "statistics_validate",
		Title: "Validate long-term statistics",
		Description: "Returns what Home Assistant finds wrong with the long-term statistics of sensors, per statistic " +
			"id: a sensor no longer or not recorded, without a state, without a state class, whose unit changed, or " +
			"whose mean type changed, with the units involved. Only sensors are checked; only issues are listed. A statistic " +
			"of an entity the registry no longer holds is left out, so a removed sensor's issue is not listed.",
		Tier:  R0,
		Class: rules.Read, Subjects: Subjects{Source: SourceListed, Of: rules.TargetEntity},
		Result: Shape{Items: "statistics", ID: "statistic_id", Registered: true},
		// recorder/update_statistics_issues, which writes repair issues, is
		// never declared.
		Endpoints: []Endpoint{Command("recorder/validate_statistics")},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {},
  "additionalProperties": false
}`),
		Handler: runStatisticsValidate,
	}
}

// The issue types Core's validation reports. Only the sensor platform
// validates (components/sensor/recorder.py:1070), with these six:
// :1109-1135 and the three named at :102-104, set at :952-1020
// @357c709e39a. Another type is not passed on: its data is not known.
var validationTypes = []string{
	"entity_no_longer_recorded", "entity_not_recorded", "no_state",
	"state_class_removed", "units_changed", "mean_type_changed",
}

// validationIssue is one issue as it is passed on: its type and the seven
// fields Core's types carry, where the issue holds them, each decoded to
// the type Core writes. The entity's unit is its raw attribute and can be
// any JSON value (components/sensor/recorder.py:945, :967-969
// @357c709e39a); one that is no string is left out.
type validationIssue struct {
	Type              string  `json:"type"`
	StateUnit         *string `json:"state_unit,omitempty"`
	StateUnitClass    *string `json:"state_unit_class,omitempty"`
	MetadataUnit      *string `json:"metadata_unit,omitempty"`
	MetadataUnitClass *string `json:"metadata_unit_class,omitempty"`
	SupportedUnit     *string `json:"supported_unit,omitempty"`
	MetadataMeanType  *int    `json:"metadata_mean_type,omitempty"`
	StateMeanType     *int    `json:"state_mean_type,omitempty"`
}

// validatedStatistic is one statistic and its issues. The id is the key
// Core answers under, never the statistic id an issue's data names: the
// rules decide the key.
type validatedStatistic struct {
	StatisticID string            `json:"statistic_id"`
	Issues      []validationIssue `json:"issues"`
}

func runStatisticsValidate(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
	if err := decodeArgs(args, &struct{}{}); err != nil {
		return nil, err
	}
	// wire-decoded JSON before type-dispatch: a unit may be any value.
	var answer map[string][]struct {
		Type string                     `json:"type"`
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := core.Call(ctx, "recorder/validate_statistics", nil, &answer); err != nil {
		return nil, fmt.Errorf("recorder/validate_statistics: %w", err)
	}
	list := []validatedStatistic{}
	for id, issues := range answer {
		// Core validates the statistics of sensors only; an external
		// statistic, whose id holds a colon, is about no entity.
		if strings.Contains(id, ":") || !entityIDShape.MatchString(id) {
			continue
		}
		item := validatedStatistic{StatisticID: id, Issues: []validationIssue{}}
		for _, raw := range issues {
			if !slices.Contains(validationTypes, raw.Type) {
				continue
			}
			item.Issues = append(item.Issues, validationIssue{
				Type:              raw.Type,
				StateUnit:         stringField(raw.Data, "state_unit"),
				StateUnitClass:    stringField(raw.Data, "state_unit_class"),
				MetadataUnit:      stringField(raw.Data, "metadata_unit"),
				MetadataUnitClass: stringField(raw.Data, "metadata_unit_class"),
				SupportedUnit:     stringField(raw.Data, "supported_unit"),
				MetadataMeanType:  intField(raw.Data, "metadata_mean_type"),
				StateMeanType:     intField(raw.Data, "state_mean_type"),
			})
		}
		if len(item.Issues) > 0 {
			list = append(list, item)
		}
	}
	slices.SortFunc(list, func(a, b validatedStatistic) int { return strings.Compare(a.StatisticID, b.StatisticID) })
	out, err := json.Marshal(struct {
		Statistics []validatedStatistic `json:"statistics"`
	}{Statistics: list})
	if err != nil {
		return nil, fmt.Errorf("encode result: %w", err)
	}
	return out, nil
}

// stringField is a field of an issue's data where it is a string, else
// nil: null, as Core writes a unit that is none, and every other value.
func stringField(data map[string]json.RawMessage, key string) *string {
	var s string
	if raw, ok := data[key]; !ok || string(raw) == "null" || json.Unmarshal(raw, &s) != nil {
		return nil
	}
	return &s
}

// intField is a field of an issue's data where it is an integer, else nil.
func intField(data map[string]json.RawMessage, key string) *int {
	var n int
	if raw, ok := data[key]; !ok || string(raw) == "null" || json.Unmarshal(raw, &n) != nil {
		return nil
	}
	return &n
}
