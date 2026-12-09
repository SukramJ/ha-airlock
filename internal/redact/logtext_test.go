// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package redact_test

import (
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/redact"
)

// A log record keeps where an error stands and what kind it is, and loses
// what the owner configured: Core's schema errors are rebuilt as the check
// of the configuration's are, a ", got" tail and a URL's userinfo, path and
// query are replaced, and a line of a logger that speaks about the owner's
// files and is of no known form is replaced whole. A harmless line passes.
func TestLogTextKeepsWhereAnErrorStandsAndNothingItQuotes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, logger, in, want string
		redactions             int
	}{
		{
			"schema error, measured on Core 2026.12.0",
			"homeassistant.config",
			"Invalid config for 'template' at m1-template.yaml, line 4: expected SensorStateClass or one of 'measurement', 'measurement_angle', 'total', 'total_increasing' for dictionary value 'sensor->0->state_class', got 'hunter2-in-log'",
			"Invalid config for 'template' at m1-template.yaml, line 4: the value at 'sensor->0->state_class' is invalid: [redacted]",
			1,
		},
		{
			"a value from secrets.yaml, measured: Core prints it without its mark",
			"homeassistant.config",
			"Invalid config for 'template' at secrets.yaml, line 7: expected SensorStateClass for dictionary value 'sensor->0->state_class', got 'hunter2-from-secret'",
			"Invalid config for 'template' at secrets.yaml, line 7: the value at 'sensor->0->state_class' is invalid: [redacted]",
			1,
		},
		{
			"a validator's free text under the configuration's logger",
			"homeassistant.config",
			"Config validation failed: hunter2 is not a host",
			"[redacted]",
			1,
		},
		{
			"a schema error under another logger is rebuilt too",
			"homeassistant.components.mqtt",
			"Invalid config for 'mqtt' at configuration.yaml, line 3: expected int for dictionary value 'mqtt->port', got 'hunter2'",
			"Invalid config for 'mqtt' at configuration.yaml, line 3: the value at 'mqtt->port' is invalid: [redacted]",
			1,
		},
		{
			"a got tail of another form",
			"homeassistant.components.template",
			"Expected a number for the state of sensor.x, got hunter2",
			"Expected a number for the state of sensor.x, got [redacted]",
			1,
		},
		{
			"a URL keeps its scheme and host",
			"homeassistant.components.rest.data",
			"Error fetching data: https://api.example.com/v1/hunter2key/data?appid=hunter2 failed",
			"Error fetching data: https://api.example.com/[redacted] failed",
			1,
		},
		{
			"a URL's user and password",
			"homeassistant.components.mqtt",
			"cannot connect to mqtt://user:hunter2@broker:1883",
			"cannot connect to mqtt://broker:1883",
			1,
		},
		{
			"a URL with no path passes, punctuation after it too",
			"homeassistant.components.rest.data",
			"Timeout while fetching data: http://192.0.2.4:8080/.",
			"Timeout while fetching data: http://192.0.2.4:8080/.",
			0,
		},
		{
			"a credential pair falls as before",
			"homeassistant.components.foo",
			"login refused for token=hunter2abcd",
			"login refused for [redacted]",
			1,
		},
		{
			"a harmless line passes",
			"homeassistant.components.device_tracker.legacy",
			"The legacy device tracker platform demo.device_tracker is being set up; legacy device trackers are deprecated",
			"The legacy device tracker platform demo.device_tracker is being set up; legacy device trackers are deprecated",
			0,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, n := redact.LogText(c.logger, c.in)
			if got != c.want || n != c.redactions {
				t.Fatalf("LogText(%q):\n got %q (%d)\nwant %q (%d)", c.in, got, n, c.want, c.redactions)
			}
			if strings.Contains(got, "hunter2") {
				t.Fatalf("a quoted value left: %q", got)
			}
		})
	}
}

// A traceback keeps its frames and the exception's type; the exception's
// message is a line like any other, under the configuration's logger
// replaced whole.
func TestLogTextKeepsATracebacksFramesAndLosesItsMessage(t *testing.T) {
	t.Parallel()
	tb := "Traceback (most recent call last):\n" +
		"  File \"/usr/src/homeassistant/homeassistant/config.py\", line 803, in async_process_component_config\n" +
		"    return await config_validator.async_validate_config(hass, config)\n" +
		"           ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^\n" +
		"\n" +
		"The above exception was the direct cause of the following exception:\n" +
		"\n" +
		"homeassistant.exceptions.HomeAssistantError: cannot use 'hunter2' as host"
	got, n := redact.LogText("homeassistant.config", tb)
	want := strings.Join(append(strings.Split(tb, "\n")[:7], "homeassistant.exceptions.HomeAssistantError: [redacted]"), "\n")
	if got != want || n != 1 {
		t.Fatalf("got %q (%d)\nwant %q", got, n, want)
	}
	got, _ = redact.LogText("homeassistant.components.rest", "ValueError: bad response, got 'hunter2'")
	if got != "ValueError: bad response, got [redacted]" {
		t.Fatalf("another logger: %q", got)
	}
}
