// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package redact_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/SukramJ/ha-airlock/internal/redact"
)

func TestLogLinesCleansARawLogUnderEachRecordsLogger(t *testing.T) {
	t.Parallel()
	head := "2026-12-09 11:46:39.223+01:00 ERROR (MainThread) "
	for name, c := range map[string]struct {
		in   string
		want []string
	}{
		"colour removed, a harmless line kept": {
			in:   "\x1b[32m" + head + "[supervisor.store.git] Update done\x1b[0m\n",
			want: []string{head + "[supervisor.store.git] Update done"},
		},
		"a strict logger's traceback stays strict": {
			in: head + "[homeassistant.config] Something new\nTraceback (most recent call last):\n" +
				"  File \"/usr/src/x.py\", line 3, in f\nValueError: hunter2\n" +
				head + "[homeassistant.core] ValueError: kept",
			want: []string{
				head + "[homeassistant.config] [redacted]", "Traceback (most recent call last):",
				"  File \"/usr/src/x.py\", line 3, in f", "ValueError: [redacted]",
				head + "[homeassistant.core] ValueError: kept",
			},
		},
		"a line of no known form is free text": {
			in: "HassDev7 containerd[454]: msg=\"token abc\" url=http://user:pw@10.0.0.2/x?k=1",
			// A bracketed number counts as a list: the rule is LogText's.
			want: []string{"HassDev7 containerd[redacted]: msg=[redacted] url=http://10.0.0.2/[redacted]]"},
		},
		"control characters removed": {
			in:   "a\rb\x07c\td\x1b]0;title\x07",
			want: []string{"abc\td]0;title"},
		},
		"the rest of a record the window left out is strict": {
			in:   "  mqtt_pw: hunter2\nValueError: hunter2 is not valid\n" + head + "[homeassistant.core] kept",
			want: []string{"[redacted]", "ValueError: [redacted]", head + "[homeassistant.core] kept"},
		},
		"without records, a line is free text": {
			in:   "ValueError: kept",
			want: []string{"ValueError: kept"},
		},
		"a thread named with parentheses": {
			in:   "2026-12-09 11:46:39.223+01:00 ERROR (Thread-3 (poll)) [homeassistant.config] value hunter2 refused",
			want: []string{"2026-12-09 11:46:39.223+01:00 ERROR (Thread-3 (poll)) [homeassistant.config] [redacted]"},
		},
		"empty": {in: "", want: []string{}},
	} {
		got, _ := redact.LogLines(c.in, 2000)
		if strings.Join(got, "\n") != strings.Join(c.want, "\n") || len(got) != len(c.want) {
			t.Errorf("%s:\n got %q\nwant %q", name, got, c.want)
		}
	}
}

func TestLogLinesCutsALongLineAfterCleaningOnACharacter(t *testing.T) {
	t.Parallel()
	in := strings.Repeat("ä", 1500) + " 'hunter2'"
	got, _ := redact.LogLines(in, 2001)
	short, _ := redact.LogLines(strings.Repeat("a", 10)+" 'hunter2'", 12)
	if strings.Contains(short[0], "hunter") || len(short[0]) != 12 {
		t.Errorf("cut before cleaning: %q", short)
	}
	if got[0] != strings.Repeat("ä", 1000) || !utf8.ValidString(got[0]) {
		t.Errorf("not cut on a character's boundary: %d bytes", len(got[0]))
	}
}
