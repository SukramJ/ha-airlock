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

// split is a record of Core's log whose quoted value Docker split at 16 384
// bytes into two journal entries, as measured (notes/r0-diagnose-plan.md
// §5d): the first line exactly 16 384 bytes with its colour, the second
// the rest without a record head.
func split(t *testing.T, value string) string {
	t.Helper()
	first := "\x1b[33m2026-12-10 10:00:00.000 WARNING (MainThread) [m16.probe] note \""
	first += strings.Repeat("x", 16384-len(first))
	return first + "\n" + value + "\" after\x1b[0m\n"
}

func TestLogLinesJoinsWhatDockerSplit(t *testing.T) {
	t.Parallel()
	brokenFirst := strings.Replace(split(t, ""), "x\n", "\uFFFD\n", 1) // a character cut: 16 386 bytes
	for name, in := range map[string]string{
		"two entries":              split(t, "TAILSECRET"),
		"a character cut":          brokenFirst[:strings.IndexByte(brokenFirst, '\n')+1] + "\uFFFDTAILSECRET\" after\n",
		"three entries":            split(t, strings.Repeat("y", 16384)+"\nTAILSECRET"),
		"then a record that stays": split(t, "TAILSECRET") + "2026-12-10 10:00:01.000 INFO (MainThread) [homeassistant.core] kept\n",
	} {
		got, n := redact.LogLines(in, 2000)
		joined := strings.Join(got, "\n")
		if strings.Contains(joined, "SECRET") || n == 0 || !strings.HasSuffix(got[0], "[redacted] after") {
			t.Errorf("%s: %d redactions, %d lines: %.120q … %q", name, n, len(got), joined, got[len(got)-1])
		}
		if name == "then a record that stays" && (len(got) != 2 || !strings.HasSuffix(got[1], "[homeassistant.core] kept")) {
			t.Errorf("%s: the next record is not its own line: %q", name, got)
		}
	}
	// Control: lines shorter than Docker's split stay lines of their own.
	short := "a \"one\nTWO\" b"
	if got, _ := redact.LogLines(short, 2000); len(got) != 2 {
		t.Errorf("short lines joined: %q", got)
	}
}

func TestLogTailLeavesOutAnEntryThatMayContinueOneBeforeTheWindow(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		in   string
		want []string
	}{
		"the second half of a split first": {
			in:   "yyyTAILSECRET\" after\nkept one\nkept two\n",
			want: []string{"kept one", "kept two"},
		},
		"a split first, joined, both left out": {
			in:   strings.Repeat("z", 16384) + "\nTAILSECRET\" after\nkept\n",
			want: []string{"kept"},
		},
		"only one line": {in: "first\n", want: []string{}},
		"a strict record's head left out, its rest stays strict": {
			in:   "2026-12-09 11:46:39.223+01:00 ERROR (MainThread) [homeassistant.config] x\nValueError: bad hunter2\n",
			want: []string{"ValueError: [redacted]"},
		},
	} {
		got, _ := redact.LogTail(c.in, 2000)
		if strings.Join(got, "\n") != strings.Join(c.want, "\n") || len(got) != len(c.want) {
			t.Errorf("%s:\n got %q\nwant %q", name, got, c.want)
		}
	}
}

func TestLogLinesCleansFromAnUnclosedQuoteToTheEndOfItsLine(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"note \"OPENSECRET after": "note [redacted]",
		"cmd `OPENSECRET":         "cmd [redacted]",
		"got 'OPENSECRET":         "got [redacted]",
		"value=b'OPENSECRET":      "value=b[redacted]",
		// An apostrophe opens nothing, unless a closing quote follows.
		"can't connect":                 "can't connect",
		"users' devices":                "users' devices",
		"don't 'SECRET'":                "don't [redacted]",
		"x'SECRET' y":                   "x[redacted] y",
		"can't, users' x":               "can't, users' x",
		"can't open '/config/secret'":   "can't open [redacted]",
		"auth key'hunter2'x":            "auth key[redacted]x",
		"sshpass -p'hunter2'ssh":        "sshpass -p[redacted]ssh",
		"plan B's key is 'hunter2' now": "plan B's key is [redacted] now",
		"'light.kitchen' and \"OPEN":    "'light.kitchen' and [redacted]",
	} {
		if got, _ := redact.LogLines(in, 2000); len(got) != 1 || got[0] != want {
			t.Errorf("%q:\n got %q\nwant %q", in, got, want)
		}
	}
}
