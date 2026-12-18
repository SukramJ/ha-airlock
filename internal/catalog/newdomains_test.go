// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/phrase"
)

// valueCase is one value given to a tool: whether the tool takes it, and
// where it does, the service data it sends and the English sentence.
type valueCase struct {
	value, sent, said string
	takes             bool
}

// checkValues runs each case through the tool's handler and its
// statement: a value taken is sent and said as the case says, one refused
// sends nothing and states nothing.
func checkValues(t *testing.T, name, entity, field string, facts catalog.Facts, cases []valueCase) {
	t.Helper()
	tool, _ := catalog.Lookup(name)
	for _, c := range cases {
		args := `{"entity_id":"` + entity + `","` + field + `":` + c.value + `}`
		_, core, err := runTool(t, name, args, `null`)
		action, actErr := tool.Act(json.RawMessage(args), facts)
		if !c.takes {
			if err == nil || len(core.commands) != 0 || actErr == nil {
				t.Errorf("%s %s: handler %v, sent %v, stated %q (%v); want refused", name, c.value, err, core.params, action.Sentence.In(phrase.English), actErr)
			}
			continue
		}
		if err != nil || len(core.params) != 1 || !strings.HasSuffix(core.params[0], `"service_data":{`+c.sent+`}}`) {
			t.Errorf("%s %s: sent %v, %v; want %s", name, c.value, core.params, err, c.sent)
		}
		if said := action.Sentence.In(phrase.English); actErr != nil || said != c.said {
			t.Errorf("%s %s: said %q, %v; want %q", name, c.value, said, actErr, c.said)
		}
	}
}

// A text is of the option's closed shape, shown in quotation marks, or
// empty, which is said as clearing it: never a quotation mark, a line
// break, a space at either end or anything but a string (ADR 0033, N2).
func TestATextIsOfTheClosedShapeOrEmpty(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"text_set_value", "input_text_set_value"} {
		domain := strings.TrimSuffix(name, "_set_value")
		checkValues(t, name, domain+".t", "value", celsius, []valueCase{
			{`"Hello, world"`, `"value":"Hello, world"`, "Set " + domain + ".t to “Hello, world”", true},
			{`""`, `"value":""`, "Clear " + domain + ".t", true},
			{`" padded"`, ``, ``, false},
			{`"say \"hi\""`, ``, ``, false},
			{`"two\nlines"`, ``, ``, false},
			{`"` + strings.Repeat("a", 256) + `"`, ``, ``, false},
			{`7`, ``, ``, false},
			{`null`, ``, ``, false},
		})
	}
}

// A moment is a date, a time or both in the one form each takes in the
// helper's state, a real date and time, sent under the key of its form
// to a helper that holds exactly that (ADR 0033, N4).
func TestAMomentIsOneOfThreeFormsAndARealDate(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		kind  catalog.DatetimeFact
		cases []valueCase
	}{
		{catalog.DatetimeFact{HasDate: true}, []valueCase{
			{`"2026-12-20"`, `"date":"2026-12-20"`, "Set input_datetime.t to 2026-12-20", true},
			{`"2028-02-29"`, `"date":"2028-02-29"`, "Set input_datetime.t to 2028-02-29", true},
			{`"2026-02-29"`, ``, ``, false},
			{`"2026-12-20 08:30:00"`, ``, ``, false},
			{`"08:30:00"`, ``, ``, false},
			{`"2026-1-2"`, ``, ``, false},
		}},
		{catalog.DatetimeFact{HasTime: true}, []valueCase{
			{`"08:30:00"`, `"time":"08:30:00"`, "Set input_datetime.t to 08:30:00", true},
			{`"8:30"`, ``, ``, false},
			{`"24:00:00"`, ``, ``, false},
			{`"08:30:00+01:00"`, ``, ``, false},
			{`"2026-12-20"`, ``, ``, false},
		}},
		{catalog.DatetimeFact{HasDate: true, HasTime: true}, []valueCase{
			{`"2026-12-20 08:30:00"`, `"datetime":"2026-12-20 08:30:00"`, "Set input_datetime.t to 2026-12-20 08:30:00", true},
			{`"2026-12-20T08:30:00"`, ``, ``, false},
			{`"2026-12-20"`, ``, ``, false},
			{`1766000000`, ``, ``, false},
		}},
	} {
		facts := celsius
		kind := c.kind
		facts.Datetime = &kind
		for _, v := range c.cases {
			if !v.takes {
				// The handler takes every real form; the helper's kind is
				// the statement's: what it refuses is never said.
				tool, _ := catalog.Lookup("input_datetime_set_datetime")
				if _, err := tool.Act(json.RawMessage(`{"entity_id":"input_datetime.t","value":`+v.value+`}`), facts); err == nil {
					t.Errorf("%+v %s: stated", c.kind, v.value)
				}
				continue
			}
			checkValues(t, "input_datetime_set_datetime", "input_datetime.t", "value", facts, []valueCase{v})
		}
	}
	// A helper whose kind was not read is stated nothing.
	tool, _ := catalog.Lookup("input_datetime_set_datetime")
	facts := celsius
	facts.Datetime = nil
	if _, err := tool.Act(json.RawMessage(`{"entity_id":"input_datetime.t","value":"2026-12-20"}`), facts); err == nil {
		t.Error("a moment was stated without the helper's kind")
	}
}

// A duration is hours, minutes and seconds as a timer's state writes
// them: never zero, which Core reads as none, and never signed, which
// would end the timer at once (ADR 0033, N5).
func TestADurationIsNeverZeroOrSigned(t *testing.T) {
	t.Parallel()
	checkValues(t, "timer_start", "timer.t", "duration", celsius, []valueCase{
		{`"0:05:00"`, `"duration":"0:05:00"`, "Start timer.t for 0:05:00 (h:mm:ss)", true},
		{`"12:00:01"`, `"duration":"12:00:01"`, "Start timer.t for 12:00:01 (h:mm:ss)", true},
		{`"0:00:00"`, ``, ``, false},
		{`"00:00:00"`, ``, ``, false},
		{`"-0:05:00"`, ``, ``, false},
		{`"0:60:00"`, ``, ``, false},
		{`"5:00"`, ``, ``, false},
		{`300`, ``, ``, false},
		{`{"minutes":5}`, ``, ``, false},
	})
}

// A counter takes plain digits with an optional sign: Core coerces its
// value to an integer, so a fraction would be shown as one value and set
// as another (ADR 0033, N6).
func TestACounterTakesDigitsOnly(t *testing.T) {
	t.Parallel()
	checkValues(t, "counter_set_value", "counter.t", "value", celsius, []valueCase{
		{`7`, `"value":7`, "Set counter.t to 7", true},
		{`-3`, `"value":-3`, "Set counter.t to -3", true},
		{`0`, `"value":0`, "Set counter.t to 0", true},
		{`7.5`, ``, ``, false},
		{`7.0`, ``, ``, false},
		{`1e3`, ``, ``, false},
		{`007`, ``, ``, false},
		{`"7"`, ``, ``, false},
		{`1234567890`, ``, ``, false},
	})
}

// Without a duration a timer is started with no data, as Core resumes a
// paused one and runs an idle one for its configured duration; the
// sentence names no duration (ADR 0033, N5).
func TestTimerStartWithoutADurationSendsNoData(t *testing.T) {
	t.Parallel()
	args := `{"entity_id":"timer.tea"}`
	_, core, err := runTool(t, "timer_start", args, `null`)
	want := `{"domain":"timer","service":"start","target":{"entity_id":["timer.tea"]}}`
	if err != nil || len(core.params) != 1 || core.params[0] != want {
		t.Errorf("sent %v, %v; want %s", core.params, err, want)
	}
	tool, _ := catalog.Lookup("timer_start")
	action, err := tool.Act(json.RawMessage(args), celsius)
	if err != nil || action.Sentence.In(phrase.English) != "Start timer.tea" || action.Sentence.In(phrase.German) != "timer.tea starten" {
		t.Errorf("said %q / %q, %v", action.Sentence.In(phrase.English), action.Sentence.In(phrase.German), err)
	}
	// Only the duration is optional: a field of another tool is not.
	if _, err := catalog.Lookup("counter_set_value"); !err {
		t.Fatal("counter_set_value is not in the catalogue")
	}
	if _, core, err := runTool(t, "counter_set_value", `{"entity_id":"counter.t"}`, `null`); err == nil || len(core.commands) != 0 {
		t.Errorf("a counter without a value: %v, sent %v", err, core.params)
	}
}

// A text in password mode is never set: its value would stand in the
// approval and the audit log. A text whose mode was not read is stated
// nothing (ADR 0033, O2).
func TestAPasswordTextIsNeverStated(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"text_set_value", "input_text_set_value"} {
		tool, _ := catalog.Lookup(name)
		for mode, takes := range map[string]bool{"text": true, "password": false, "": false} {
			facts := celsius
			facts.TextMode = mode
			_, err := tool.Act(json.RawMessage(`{"entity_id":"`+strings.TrimSuffix(name, "_set_value")+`.t","value":"1234"}`), facts)
			if (err == nil) != takes {
				t.Errorf("%s in mode %q: %v, want taken %t", name, mode, err, takes)
			}
		}
	}
}
