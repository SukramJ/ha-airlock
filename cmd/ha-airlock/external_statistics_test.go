// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// externalStatistics is Core's list of statistic ids: an entity's, and two
// external statistics of two sources.
const externalStatistics = `[
  {"statistic_id":"sensor.a","has_mean":true,"has_sum":false,"mean_type":1,"name":null,"source":"recorder"},
  {"statistic_id":"tibber:energy_home","has_mean":false,"has_sum":true,"mean_type":0,"name":"Home","source":"tibber"},
  {"statistic_id":"opower:elec","has_mean":false,"has_sum":true,"mean_type":0,"name":"Elec","source":"opower"}
]`

const (
	readTibber = `{"id":"read-tibber","name":"Tibber","enabled":true,"clients":{},"subject":{"integrations":["tibber"]},` +
		`"except":{},"classes":["read"],"effect":"allow"}`
	denyTibber = `{"id":"deny-tibber","name":"No Tibber","enabled":true,"clients":{},"subject":{"integrations":["tibber"]},` +
		`"except":{},"classes":["read"],"effect":"deny"}`
	readTibberHome = `{"id":"read-tibber-home","name":"Tibber home","enabled":true,"clients":{},"subject":{"statistics":["tibber:energy_home"]},` +
		`"except":{},"classes":["read"],"effect":"allow"}`
	readTibberRemote = `{"id":"read-tibber-remote","name":"Tibber remote","enabled":true,"clients":{"profile":"remote"},` +
		`"subject":{"integrations":["tibber"]},"except":{},"classes":["read"],"effect":"allow"}`
)

// G: an external statistic is listed only where a rule selects it (ADR
// 0044). On the server as main builds it, under a rule over the
// integration tibber, external_statistics_list holds tibber's series and
// not opower's; under a rule over all it holds both, and never the
// entity's statistic, which is statistics_list's. Under a rule set that
// opens nothing to read, the list is refused.
func TestServedExternalStatisticsListHoldsOnlyWhatARuleSelects(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		set     []string
		listed  []string
		refused bool
	}{
		"a rule over the source": {set: []string{readTibber}, listed: []string{"tibber:energy_home"}},
		"a rule over its id":     {set: []string{readTibberHome}, listed: []string{"tibber:energy_home"}},
		"a rule over all":        {set: []string{readEverything}, listed: []string{"tibber:energy_home", "opower:elec"}},
		"a deny over the source": {set: []string{readEverything, denyTibber}, listed: []string{"opower:elec"}},
		"no rule":                {set: []string{denyPrivateReads}, refused: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.home.Mu.Lock()
			r.home.CoreResults["recorder/list_statistic_ids"] = externalStatistics
			r.home.Mu.Unlock()
			r.setRules(t, c.set...)
			accessToken := r.authorize(t, rules.ProfileLocal)

			text, isError := r.callToolWith(t, accessToken, "external_statistics_list", map[string]any{})
			if c.refused {
				if !isError || r.sentCommand("recorder/list_statistic_ids") != 0 {
					t.Fatalf("isError %t, want refused with nothing sent: %s", isError, text)
				}
				return
			}
			if isError {
				t.Fatalf("refused: %s", text)
			}
			for _, id := range []string{"sensor.a", "tibber:energy_home", "opower:elec"} {
				want := false
				for _, l := range c.listed {
					want = want || l == id
				}
				if got := strings.Contains(text, `"`+id+`"`); got != want {
					t.Errorf("%s listed %t, want %t: %s", id, got, want, text)
				}
			}
		})
	}
}

// G: an external statistic is read only where a rule selects it by all or
// by its source, the strictest effect winning (ADR 0044). A refusal by the
// rules sends Home Assistant nothing; an id Core holds nothing of is
// refused after the rules allowed it.
func TestServedExternalStatisticIsReadOnlyByARuleOverItsSourceOrAll(t *testing.T) {
	t.Parallel()
	start := time.Now().Add(-2 * time.Hour).UTC().Format(time.RFC3339)
	for name, c := range map[string]struct {
		set      []string
		ids      []string
		decision string
	}{
		"its source":                       {set: []string{readTibber}, ids: []string{"tibber:energy_home"}, decision: "allow"},
		"its id":                           {set: []string{readTibberHome}, ids: []string{"tibber:energy_home"}, decision: "allow"},
		"another id":                       {set: []string{readTibberHome}, ids: []string{"opower:elec"}, decision: "deny"},
		"all":                              {set: []string{readEverything}, ids: []string{"tibber:energy_home", "opower:elec"}, decision: "allow"},
		"another source":                   {set: []string{readTibber}, ids: []string{"tibber:energy_home", "opower:elec"}, decision: "deny"},
		"a deny over the source beats all": {set: []string{readEverything, denyTibber}, ids: []string{"tibber:energy_home"}, decision: "deny"},
		"an id Core does not hold":         {set: []string{readTibber}, ids: []string{"tibber:gone"}, decision: "allow"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.home.Mu.Lock()
			r.home.CoreResults["recorder/get_statistics_metadata"] = externalStatistics
			r.home.CoreResults["recorder/statistics_during_period"] = `{}`
			r.home.Mu.Unlock()
			r.setRules(t, c.set...)
			accessToken := r.authorize(t, rules.ProfileLocal)

			text, isError := r.callToolWith(t, accessToken, "external_statistics_read",
				map[string]any{"start_time": start, "period": "hour", "statistic_ids": c.ids})
			decision, _, _ := r.lastRecord(t, "external_statistics_read")
			rows := r.sentCommand("recorder/statistics_during_period")
			switch {
			case c.decision == "deny":
				if !isError || decision != "deny" || r.sentCommand("recorder/get_statistics_metadata") != 0 || rows != 0 {
					t.Fatalf("isError %t, decision %q, want refused by the rules with nothing sent: %s", isError, decision, text)
				}
			case strings.HasSuffix(c.ids[0], ":gone"):
				if !isError || decision != "allow" || rows != 0 || !strings.Contains(text, "holds no external statistic tibber:gone") {
					t.Fatalf("isError %t, decision %q, rows %d, want refused as unknown after the rules: %s", isError, decision, rows, text)
				}
			default:
				if isError || decision != "allow" || rows != 1 {
					t.Fatalf("isError %t, decision %q, rows %d, want it run: %s", isError, decision, rows, text)
				}
			}
		})
	}
}

// G: a client of the remote profile reads an external statistic only
// where a rule naming it selects one, as it reads an entity's (ADR 0044,
// D3, the owner's choice; ADR 0023, decision 7). Under rules for the local
// profile alone it lists none and reads none; under a rule for the remote
// profile over the source it reads that source's series.
func TestServedExternalStatisticIsClosedToARemoteClientNoRuleNames(t *testing.T) {
	t.Parallel()
	start := time.Now().Add(-2 * time.Hour).UTC().Format(time.RFC3339)
	for name, c := range map[string]struct {
		set    []string
		opened bool
	}{
		"rules for the local profile": {set: []string{readEverything}},
		"a rule naming the profile":   {set: []string{readEverything, readTibberRemote}, opened: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.home.Mu.Lock()
			r.home.CoreResults["recorder/list_statistic_ids"] = externalStatistics
			r.home.CoreResults["recorder/get_statistics_metadata"] = externalStatistics
			r.home.CoreResults["recorder/statistics_during_period"] = `{}`
			r.home.Mu.Unlock()
			r.setRules(t, c.set...)
			accessToken := r.authorize(t, rules.ProfileRemote)

			list, listRefused := r.callToolWith(t, accessToken, "external_statistics_list", map[string]any{})
			text, isError := r.callToolWith(t, accessToken, "external_statistics_read",
				map[string]any{"start_time": start, "period": "hour", "statistic_ids": []string{"tibber:energy_home"}})
			rows := r.sentCommand("recorder/statistics_during_period")
			if !c.opened {
				if !listRefused || !isError || rows != 0 {
					t.Fatalf("list refused %t (%s), read refused %t, rows %d; want both refused: %s", listRefused, list, isError, rows, text)
				}
				return
			}
			if listRefused || !strings.Contains(list, `"tibber:energy_home"`) || strings.Contains(list, `"opower:elec"`) {
				t.Errorf("list for the remote client: refused %t, %s; want tibber's alone", listRefused, list)
			}
			if isError || rows != 1 {
				t.Fatalf("read refused %t, rows %d, want it run: %s", isError, rows, text)
			}
		})
	}
}
