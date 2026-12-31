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
			"Core's validation error ends in . Got and the repr",
			"homeassistant.components.automation",
			"Automation with alias 'N' could not be validated and has been disabled: expected str for dictionary value @ data['api_pin']. Got 'hunter2'",
			"Automation with alias [redacted] could not be validated and has been disabled: expected str for dictionary value @ data[redacted], got [redacted]",
			4,
		},
		{
			"a blueprint's inputs, a mapping",
			"homeassistant.components.automation",
			"Blueprint 'motion' generated invalid automation with inputs {'pin': 'hunter2', 'light': 'light.hall'}: bad",
			"Blueprint [redacted] generated invalid automation with inputs [redacted]: bad",
			2,
		},
		{
			"an exception's message quotes its value",
			"homeassistant.components.foo",
			"ValueError: invalid literal for int() with base 10: 'hunter2'",
			"ValueError: invalid literal for int() with base 10: [redacted]",
			1,
		},
		{
			"an entity id in quotes is kept",
			"homeassistant.components.foo",
			"Referenced entity 'light.hall' is missing",
			"Referenced entity 'light.hall' is missing",
			0,
		},
		{
			"command_line logs its command",
			"homeassistant.components.command_line",
			"Command failed (with return code 7): curl -s -u admin:hunter2 http://192.0.2.4/status",
			"Command failed (with return code 7): [redacted]",
			1,
		},
		{
			"command_line, a line of no known form",
			"homeassistant.components.command_line",
			"sshpass -p hunter2 ssh host",
			"[redacted]",
			1,
		},
		{
			"shell_command logs its command",
			"homeassistant.components.shell_command",
			"Error running command: `sshpass -p hunter2 ssh host`, return code: 5",
			"Error running command: [redacted], return code: 5",
			1,
		},
		{
			"a template's source",
			"homeassistant.helpers.template",
			"Template variable warning: 'dict object' has no attribute 'x' when rendering '{{ 'hunter2' }}'",
			"Template variable warning: [redacted]",
			1,
		},
		{
			"annotatedyaml speaks about the owner's files",
			"annotatedyaml.loader",
			"Secret hunter2 not defined",
			"[redacted]",
			1,
		},
		{
			"a known form under another logger is cleaned like free text",
			"homeassistant.components.foo",
			"Integration error: foo - https://api.example.com/v1/KEYhunter2/x",
			"Integration error: foo - https://api.example.com/[redacted]",
			1,
		},
		{
			"a password holding @",
			"homeassistant.components.mqtt",
			"cannot connect to mqtt://user:p@sshunter2@broker:1883",
			"cannot connect to mqtt://broker:1883",
			1,
		},
		{
			"a password holding a slash",
			"homeassistant.components.generic",
			"cannot open rtsp://user:hun/terhunter2@cam/stream",
			"cannot open rtsp://cam/[redacted]",
			1,
		},
		{
			"an address without a scheme",
			"homeassistant.components.foo",
			"no answer from 192.0.2.4:8080/api/hunter2key",
			"no answer from 192.0.2.4:8080/[redacted]",
			1,
		},
		{
			"a planted path without a genuine one",
			"homeassistant.config",
			"Invalid config for 'http' at configuration.yaml, line 2: bad value 'x for dictionary value 'hunter2', got ', got 'y'",
			"Invalid config for 'http' at configuration.yaml, line 2: [redacted]",
			1,
		},
		{
			"a package's error keeps where it stands",
			"homeassistant.config",
			"Setup of package 'p' at packages/p.yaml, line 3 failed: hunter2",
			"Setup of package 'p' at packages/p.yaml, line 3 failed: [redacted]",
			1,
		},
		{
			"a quoted text that holds its own quote, escaped",
			"custom",
			`refused 'a"b\'c hunter2' and 'x' at 5`,
			`refused [redacted] at 5`,
			1,
		},
		{
			"a quoted folder that ends in a backslash",
			"custom",
			`no folder 'C:\' for 'hunter2'`,
			`no folder [redacted]`,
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
