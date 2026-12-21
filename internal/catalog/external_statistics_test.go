// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
)

// commandCore answers each command with its own result and records the
// commands and their parameters in the order they were sent.
type commandCore struct {
	answers map[string]string
	sent    []string
}

func (c *commandCore) Call(_ context.Context, command string, params, out any) error {
	p, err := json.Marshal(params)
	if err != nil {
		return err
	}
	c.sent = append(c.sent, command+" "+string(p))
	answer, ok := c.answers[command]
	if !ok {
		return fmt.Errorf("unexpected command %s", command)
	}
	return json.Unmarshal([]byte(answer), out)
}

func (*commandCore) Do(context.Context, string, string, string, any, any) error {
	return errors.New("this stand-in speaks no REST")
}

func (*commandCore) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}

func runExternal(t *testing.T, name, args string, answers map[string]string) (string, *commandCore, error) {
	t.Helper()
	tool, ok := catalog.Lookup(name)
	if !ok {
		t.Fatalf("tool %s is not in the catalogue", name)
	}
	core := &commandCore{answers: answers}
	raw, err := tool.Handler(context.Background(), declared(t, name, core, false), json.RawMessage(args))
	return string(raw), core, err
}

const externalList = `[
  {"statistic_id":"sensor.energy","has_mean":false,"has_sum":true,"mean_type":0,"name":null,"source":"recorder"},
  {"statistic_id":"tibber:energy_home","display_unit_of_measurement":"kWh","statistics_unit_of_measurement":"kWh","has_mean":false,
   "has_sum":true,"mean_type":0,"name":"Home","source":"tibber","unit_class":"energy","secret":"x"},
  {"statistic_id":"opower:elec","has_mean":false,"has_sum":true,"mean_type":0,"name":"Elec","source":"tibber"},
  {"statistic_id":"bad__id:x","has_mean":false,"has_sum":true,"mean_type":0,"name":"Bad","source":"bad__id"}
]`

// The list holds only external statistics whose stored source is the part
// of their id before the colon, with exactly the fields Core lists. One
// whose source is another integration's is left out: a rule over that
// integration would decide a series its prefix names for another (ADR
// 0044). An entity's statistic is statistics_list's.
func TestAStatisticWhoseSourceIsNotItsDomainIsLeftOut(t *testing.T) {
	t.Parallel()
	out, _, err := runExternal(t, "external_statistics_list", `{}`, map[string]string{"recorder/list_statistic_ids": externalList})
	want := `{"statistics":[{"statistic_id":"tibber:energy_home","display_unit_of_measurement":"kWh","statistics_unit_of_measurement":"kWh",` +
		`"has_mean":false,"has_sum":true,"mean_type":0,"name":"Home","source":"tibber","unit_class":"energy"}]}`
	if err != nil || out != want {
		t.Errorf("external_statistics_list:\n got %s (%v)\nwant %s", out, err, want)
	}
	_, _, err = runExternal(t, "external_statistics_read",
		`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T10:00:00Z","period":"hour","statistic_ids":["opower:elec"]}`,
		map[string]string{"recorder/get_statistics_metadata": externalList, "recorder/statistics_during_period": `{}`})
	if err == nil || !strings.Contains(err.Error(), "holds no external statistic opower:elec") {
		t.Errorf("a statistic whose source is not its prefix was read: %v", err)
	}
}

// The read asks for the metadata of the named ids, then for their rows
// with every parameter; an id Core holds nothing of is refused, not
// answered as a series without rows.
func TestExternalStatisticsReadAsksForTheMetadataFirstAndRefusesAnUnknownID(t *testing.T) {
	t.Parallel()
	answers := map[string]string{
		"recorder/get_statistics_metadata":  externalList,
		"recorder/statistics_during_period": `{"tibber:energy_home":[{"start":1794470400000,"end":1794474000000,"sum":2.5}]}`,
	}
	out, core, err := runExternal(t, "external_statistics_read",
		`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T10:00:00Z","period":"hour","statistic_ids":["tibber:energy_home"]}`, answers)
	if err != nil {
		t.Fatal(err)
	}
	wantSent := []string{
		`recorder/get_statistics_metadata {"statistic_ids":["tibber:energy_home"]}`,
		`recorder/statistics_during_period {"end_time":"2026-11-12T10:00:00Z","period":"hour","start_time":"2026-11-12T08:00:00Z",` +
			`"statistic_ids":["tibber:energy_home"],"types":["change","last_reset","max","mean","min","state","sum"]}`,
	}
	if strings.Join(core.sent, "\n") != strings.Join(wantSent, "\n") {
		t.Errorf("sent:\n%s\nwant:\n%s", strings.Join(core.sent, "\n"), strings.Join(wantSent, "\n"))
	}
	want := `{"statistics":[{"statistic_id":"tibber:energy_home","rows":[{"start":"2026-11-12T08:00:00Z","end":"2026-11-12T09:00:00Z",` +
		`"mean":null,"min":null,"max":null,"sum":2.5,"state":null,"change":null,"last_reset":null}]}],"truncated":false}`
	if out != want {
		t.Errorf("read:\n got %s\nwant %s", out, want)
	}

	_, core, err = runExternal(t, "external_statistics_read",
		`{"start_time":"2026-11-12T08:00:00Z","period":"hour","statistic_ids":["tibber:energy_home","tibber:gone"]}`, answers)
	if err == nil || !strings.Contains(err.Error(), "holds no external statistic tibber:gone") {
		t.Errorf("an unknown id was not refused: %v", err)
	}
	if len(core.sent) != 1 {
		t.Errorf("rows were asked for after an unknown id: %v", core.sent)
	}
}

// An entity id, an id of another shape than Core's and rows of five
// minutes are refused before anything is sent.
func TestExternalStatisticsReadRefusesWhatIsNoExternalStatistic(t *testing.T) {
	t.Parallel()
	for _, args := range []string{
		`{"start_time":"2026-11-12T08:00:00Z","period":"hour","statistic_ids":["sensor.energy"]}`,
		`{"start_time":"2026-11-12T08:00:00Z","period":"hour","statistic_ids":["_tibber:x"]}`,
		`{"start_time":"2026-11-12T08:00:00Z","period":"hour","statistic_ids":["tibber:a__b"]}`,
		`{"start_time":"2026-11-12T08:00:00Z","period":"hour","statistic_ids":["tibber:a:b"]}`,
		`{"start_time":"2026-11-12T08:00:00Z","period":"5minute","statistic_ids":["tibber:energy_home"]}`,
	} {
		_, core, err := runExternal(t, "external_statistics_read", args, map[string]string{})
		if err == nil || len(core.sent) != 0 {
			t.Errorf("%s: err %v, sent %v; want refused before anything is sent", args, err, core.sent)
		}
	}
}
