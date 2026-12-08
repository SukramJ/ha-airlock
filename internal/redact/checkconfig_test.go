// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package redact_test

import (
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/redact"
)

// Every form of Core's messages keeps where the error stands and loses what
// it quotes; a line of no known form is replaced whole.
func TestCheckConfigKeepsWhereAnErrorStandsAndNothingItQuotes(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, in, want string }{
		{
			"schema error, measured on Core 2026.12.0",
			"Invalid config for 'http' at configuration.yaml, line 26: value must be one of ['intermediate', 'modern'] for dictionary value 'http->ssl_profile', got 'hunter2-in-error'",
			"Invalid config for 'http' at configuration.yaml, line 26: the value at 'http->ssl_profile' is invalid: [redacted]",
		},
		{
			"a mapping with a sibling password",
			"Invalid config for 'mqtt' at configuration.yaml, line 3: expected int for dictionary value 'mqtt->broker', got {'broker': 'x', 'password': 'hunter2'}",
			"Invalid config for 'mqtt' at configuration.yaml, line 3: the value at 'mqtt->broker' is invalid: [redacted]",
		},
		{
			"a repr that repeats the marker takes no part in the path",
			"Invalid config for 'http' at configuration.yaml, line 2: bad for dictionary value 'http->x', got \"for dictionary value 'hunter2', got \"",
			"Invalid config for 'http' at configuration.yaml, line 2: [redacted]",
		},
		{
			"a validator that echoes a value shaped like the marker",
			"Invalid config for 'http' at configuration.yaml, line 2: invalid url for dictionary value 'hunter2', got  for dictionary value 'http->base_url', got 'x'",
			"Invalid config for 'http' at configuration.yaml, line 2: [redacted]",
		},
		{
			"a platform, without a file",
			"Invalid config for 'sensor' from integration 'template': invalid template (TemplateSyntaxError: hunter2) for dictionary value 'sensor->value_template', got '{{ hunter2'",
			"Invalid config for 'sensor' from integration 'template': the value at 'sensor->value_template' is invalid: [redacted]",
		},
		{
			"an unknown key names keys only",
			"Invalid config for 'http' at configuration.yaml, line 4: 'ssl_profil' is an invalid option for 'http' (did you mean 'ssl_profile'?), check: http->ssl_profil",
			"Invalid config for 'http' at configuration.yaml, line 4: 'ssl_profil' is an invalid option for 'http' (did you mean 'ssl_profile'?), check: http->ssl_profil",
		},
		{
			"a missing key names a key",
			"Invalid config for 'influxdb' at configuration.yaml, line 9: required key 'host' not provided",
			"Invalid config for 'influxdb' at configuration.yaml, line 9: required key 'host' not provided",
		},
		{
			"a custom validator's free text",
			"Invalid config for 'template' at configuration.yaml, line 5: the password hunter2 is not allowed",
			"Invalid config for 'template' at configuration.yaml, line 5: [redacted]",
		},
		{
			"a YAML load error",
			"Error loading /config/configuration.yaml: Secret hunter2 not defined",
			"Error loading /config/configuration.yaml: [redacted]",
		},
		{
			"where a YAML error stands",
			`  in "/config/configuration.yaml", line 12, column 3`,
			`  in "/config/configuration.yaml", line 12, column 3`,
		},
		{
			"a package's error",
			"Setup of package 'lights' failed: Invalid config for 'light': got 'hunter2'",
			"Setup of package 'lights' failed: [redacted]",
		},
		{
			"an integration that does not load",
			"Integration error: shelly - Requirements for shelly not found: ['aioshelly==1.0'].",
			"Integration error: shelly - Requirements for shelly not found: ['aioshelly==1.0'].",
		},
		{"a missing file", "File configuration.yaml not found.", "File configuration.yaml not found."},
		{"a line of no known form", "something new: hunter2", "[redacted]"},
		{"the validator's own error", "Unexpected error calling config validator: hunter2", "[redacted]"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, n := redact.CheckConfig(c.in)
			if got != c.want {
				t.Errorf("got  %q\nwant %q", got, c.want)
			}
			if (n > 0) != (c.in != c.want) {
				t.Errorf("%d redactions for %q", n, c.in)
			}
			if strings.Contains(got, "hunter2") {
				t.Errorf("a quoted value is left: %q", got)
			}
		})
	}
}

// Core joins its messages with newlines: each is rebuilt on its own.
func TestCheckConfigRebuildsEachMessage(t *testing.T) {
	t.Parallel()
	in := "Invalid config for 'http' at configuration.yaml, line 26: x for dictionary value 'http->a', got 'p1'\n" +
		"Invalid config for 'http' at configuration.yaml, line 27: y for dictionary value 'http->b', got 'p2'"
	got, n := redact.CheckConfig(in)
	want := "Invalid config for 'http' at configuration.yaml, line 26: the value at 'http->a' is invalid: [redacted]\n" +
		"Invalid config for 'http' at configuration.yaml, line 27: the value at 'http->b' is invalid: [redacted]"
	if got != want || n != 2 {
		t.Errorf("got %q (%d), want %q", got, n, want)
	}
}
