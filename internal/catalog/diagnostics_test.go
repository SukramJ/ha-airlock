// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
)

// recordingCore records the one command it is sent and answers it with a
// canned result.
type recordingCore struct {
	result   string
	commands []string
	params   []string
}

func (r *recordingCore) Call(_ context.Context, command string, params, out any) error {
	r.commands = append(r.commands, command)
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	r.params = append(r.params, string(raw))
	return json.Unmarshal([]byte(r.result), out)
}

func runTool(t *testing.T, name, args, result string) (out string, core *recordingCore, err error) {
	t.Helper()
	tool, ok := catalog.Lookup(name)
	if !ok {
		t.Fatalf("tool %s is not in the catalogue", name)
	}
	core = &recordingCore{result: result}
	raw, err := tool.Handler(context.Background(), declared(t, name, core, false), json.RawMessage(args))
	return string(raw), core, err
}

// Each tool sends exactly one command, the one it declares, with exactly
// the parameters its arguments describe.
func TestDiagnosticToolsSendTheCommandTheyDeclare(t *testing.T) {
	t.Parallel()
	cases := []struct {
		tool, args, command, params string
	}{
		{"repairs_list_issues", ``, "repairs/list_issues", `null`},
		{"repairs_list_issues", `{}`, "repairs/list_issues", `null`},
		{"config_entries_list", `{}`, "config_entries/get", `null`},
		{"config_entries_list", `{"domain":"mqtt"}`, "config_entries/get", `{"domain":"mqtt"}`},
		{"trace_list", `{"domain":"automation"}`, "trace/list", `{"domain":"automation"}`},
		{"trace_list", `{"domain":"script","item_id":"morning_routine"}`, "trace/list", `{"domain":"script","item_id":"morning_routine"}`},
		{"trace_get", `{"domain":"script","item_id":"morning_routine","run_id":"0123456789abcdef0123456789abcdef"}`, "trace/get", `{"domain":"script","item_id":"morning_routine","run_id":"0123456789abcdef0123456789abcdef"}`},
		{"diagnostics_list", `{}`, "diagnostics/list", `null`},
		{"logbook_events", `{"start_time":"2026-11-12T08:00:00+01:00","end_time":"2026-11-13T08:00:00+01:00"}`, "logbook/get_events", `{"end_time":"2026-11-13T08:00:00+01:00","start_time":"2026-11-12T08:00:00+01:00"}`},
		{
			"logbook_events", `{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-19T08:00:00Z","entity_ids":["light.kitchen"]}`,
			"logbook/get_events", `{"end_time":"2026-11-19T08:00:00Z","entity_ids":["light.kitchen"],"start_time":"2026-11-12T08:00:00Z"}`,
		},
	}
	for _, tc := range cases {
		result := `{"issues":[]}`
		switch tc.tool {
		case "logbook_events", "trace_list", "diagnostics_list", "config_entries_list":
			result = `[]`
		case "trace_get":
			result = `{}`
		}
		_, core, err := runTool(t, tc.tool, tc.args, result)
		if err != nil {
			t.Errorf("%s %s: %v", tc.tool, tc.args, err)
			continue
		}
		if len(core.commands) != 1 || core.commands[0] != tc.command || core.params[0] != tc.params {
			t.Errorf("%s %s: sent %v with %v, want %s with %s", tc.tool, tc.args, core.commands, core.params, tc.command, tc.params)
		}
		tool, _ := catalog.Lookup(tc.tool)
		if len(tool.Endpoints) != 1 || tool.Endpoints[0] != catalog.Command(tc.command) {
			t.Errorf("%s declares %v but sends %s", tc.tool, tool.Endpoints, tc.command)
		}
	}
}

func TestDiagnosticToolsRefuseArgumentsOutsideTheirShape(t *testing.T) {
	t.Parallel()
	cases := map[string][]string{
		"repairs_list_issues": {`{"issue_id":"x"}`, `[]`},
		"config_entries_list": {`{"domain":"MQTT"}`, `{"domain":"mqtt; drop"}`, `{"domain":""}`, `{"domain":5}`, `{"type_filter":["hub"]}`},
		"trace_list": {
			`{}`, `{"domain":"scene"}`, `{"domain":"automation","item_id":"a/b"}`, `{"domain":"automation","item_id":""}`,
			`{"domain":"automation","run_id":"1"}`,
		},
		"logbook_events": {
			`{}`, `{"start_time":"yesterday"}`, `{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T07:00:00Z"}`,
			`{"start_time":"2026-11-12T08:00:00Z","end_time":"soon"}`,
			// Longer than a day without entity ids, than a week with them,
			// and up to now.
			`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-13T08:00:01Z"}`,
			`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-19T08:00:01Z","entity_ids":["light.kitchen"]}`,
			`{"start_time":"2020-01-01T00:00:00Z"}`,
			`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T09:00:00Z","entity_ids":["Light.Kitchen"]}`,
			`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T09:00:00Z","entity_ids":["kitchen"]}`,
			`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T09:00:00Z","limit":0}`, `{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T09:00:00Z","limit":501}`,
			`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T09:00:00Z","device_ids":["abc"]}`,
			`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T09:00:00Z","entity_ids":[` + strings.TrimSuffix(strings.Repeat(`"light.a",`, 21), ",") + `]}`,
		},
	}
	for tool, argsList := range cases {
		for _, args := range argsList {
			_, core, err := runTool(t, tool, args, `[]`)
			if err == nil {
				t.Errorf("%s accepted %s", tool, args)
			}
			if len(core.commands) != 0 {
				t.Errorf("%s reached Home Assistant with %s", tool, args)
			}
		}
	}
}

// A repair issue keeps the fields Core sends, and its placeholders lose
// what they quote: an automation's validation error names the value
// (components/automation/entity.py:224-236 @7cabde12812). The control is
// the stand-in's answer, which holds the value and a field ha-airlock does
// not know.
func TestRepairIssuesKeepTheirFieldsAndLoseWhatTheyQuote(t *testing.T) {
	t.Parallel()
	const result = `{"issues":[{"breaks_in_ha_version":null,"created":"2026-12-09T10:00:00+00:00",` +
		`"dismissed_version":null,"ignored":false,"domain":"automation","is_fixable":false,` +
		`"issue_domain":null,"issue_id":"automation.x_validation","learn_more_url":null,"severity":"error",` +
		`"translation_key":"validation_failed_schema","translation_placeholders":{"entity_id":"automation.x",` +
		`"error":"expected str for dictionary value @ data['api_pin']. Got 'hunter2'","name":"X","odd":{"k":"hunter3"}},` +
		`"unknown_field":"hunter4"}]}`
	out, _, err := runTool(t, "repairs_list_issues", `{}`, result)
	if err != nil {
		t.Fatalf("handler: %v", err)
	}
	const want = `{"issues":[{"breaks_in_ha_version":null,"created":"2026-12-09T10:00:00+00:00",` +
		`"dismissed_version":null,"ignored":false,"domain":"automation","is_fixable":false,` +
		`"issue_domain":null,"issue_id":"automation.x_validation","learn_more_url":null,"severity":"error",` +
		`"translation_key":"validation_failed_schema","translation_placeholders":{"entity_id":"automation.x",` +
		`"error":"expected str for dictionary value @ data[redacted], got [redacted]","name":"X","odd":"[redacted]"}}],` +
		`"redactions":4}`
	if out != want {
		t.Fatalf("result =\n%s\nwant\n%s", out, want)
	}
}

// An issue's id and key are kept as an integration names them, a word of
// lower-case letters, digits, dots, dashes and underscores. Any other text
// is replaced: Core's sql integration writes the rendered query into the id
// (components/sql/util.py:149, :169 @cdb49efc161), others a path. Of the
// link only the site stays.
func TestARepairIssueKeepsItsIDAndKeyInAFixedShapeOnly(t *testing.T) {
	t.Parallel()
	issue := func(id, key, url string) string {
		return `{"issue_id":"` + id + `","domain":"sql","translation_key":` + key + `,"learn_more_url":` + url + `}`
	}
	out, _, err := runTool(t, "repairs_list_issues", `{}`, `{"issues":[`+strings.Join([]string{
		issue("entity_id_query_does_full_table_scan_SELECT * FROM s WHERE k = 'x9'", `"entity_id_query_does_full_table_scan"`, `"https://www.home-assistant.io/integrations/sql/?x=y9"`),
		issue("/config/www_z9", `"SELECT w9"`, `null`),
		issue("sensor.power-1_unit", `null`, `"https://www.home-assistant.io"`),
	}, ",")+`]}`)
	if err != nil {
		t.Fatal(err)
	}
	for _, quoted := range []string{"x9", "y9", "z9", "w9", "/integrations"} {
		if strings.Contains(out, quoted) {
			t.Errorf("%s is left: %s", quoted, out)
		}
	}
	for _, kept := range []string{`"translation_key":"entity_id_query_does_full_table_scan"`, `"learn_more_url":"https://www.home-assistant.io"`, `"issue_id":"sensor.power-1_unit"`, `"translation_key":null`, `"redactions":4`} {
		if !strings.Contains(out, kept) {
			t.Errorf("%s is not there: %s", kept, out)
		}
	}
}

func TestLogbookEventsLimitsWhatItReturnsAndSaysSo(t *testing.T) {
	t.Parallel()
	many := "[" + strings.TrimSuffix(strings.Repeat(`{"name":"x"},`, 150), ",") + "]"
	cases := []struct {
		args      string
		want      int
		truncated bool
	}{
		// The gate cuts to the limit after its floor (Shape.Limit); the
		// tool returns every entry and leaves the flag unset.
		{`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T09:00:00Z"}`, 150, false},
		{`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T09:00:00Z","limit":10}`, 150, false},
		{`{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T09:00:00Z","limit":500}`, 150, false},
	}
	for _, tc := range cases {
		out, _, err := runTool(t, "logbook_events", tc.args, many)
		if err != nil {
			t.Fatalf("%s: %v", tc.args, err)
		}
		var got struct {
			Events    []json.RawMessage `json:"events"`
			Truncated bool              `json:"truncated"`
		}
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("%s: %v", tc.args, err)
		}
		if len(got.Events) != tc.want || got.Truncated != tc.truncated {
			t.Errorf("%s: %d events, truncated %t; want %d, %t", tc.args, len(got.Events), got.Truncated, tc.want, tc.truncated)
		}
	}
}

// Do refuses: this stand-in speaks no REST.
func (*recordingCore) Do(context.Context, string, string, string, any, any) error {
	return errors.New("this stand-in speaks no REST")
}

func (*recordingCore) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}
