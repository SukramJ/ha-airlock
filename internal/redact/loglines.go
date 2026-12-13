// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package redact

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// A raw log, as Core's Supervisor view serves it (ADR 0022, decision 7),
// is the output of a container or the host's journal, one record a line or
// more. Core and the Supervisor write a record as
// "<time> <LEVEL> (<thread>) [<logger>] <message>"
// (homeassistant/util/logging.py:24 @7cabde12812,
// supervisor/bootstrap.py:324 @0097bc7), in colour (measured on Core
// 2026.12.1, notes/r0-diagnose-plan.md §5a M5); a traceback follows its
// record on lines of its own. The host's journal and an App print what
// they like.
var (
	// terminalSequence is a control sequence of a terminal (CSI: ESC [
	// parameters, intermediates, a final byte), as Core's and the
	// Supervisor's colour codes are.
	terminalSequence = regexp.MustCompile(`\x1b\[[\x30-\x3f]*[\x20-\x2f]*[\x40-\x7e]`)
	// recordHeader is a record's first line in Core's and the Supervisor's
	// format: what precedes the logger, the logger, and the message.
	// A thread's name may hold parentheses ("Thread-3 (poll)"), a level
	// a number ("Level 5").
	recordHeader = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}(?:[.,]\d{1,6})?(?:[+-]\d{2}:?\d{2}|Z)? [A-Za-z0-9 ]{1,16} \([^\[\]\n]{0,96}\) )\[([\w.-]{1,128})\] (.*)$`)
)

// LogLines returns a raw log's lines, each cleaned as LogText cleans a
// record's message, and how many parts were replaced. Terminal sequences
// and other control characters are removed first (as Core does for its
// own raw log, components/system_log/stream.py:47 @7cabde12812), invalid
// UTF-8 is replaced. A record in Core's and the Supervisor's format keeps
// its time, level, thread and logger, and its message and the lines that
// follow it until the next record are cleaned together under its logger,
// so a strict logger's traceback stays strict. Every other line is free
// text, but in a log that holds records: the lines before its first
// record end one whose logger the window left out, a strict logger's
// traceback perhaps, and are cleaned strictly. A line longer than most bytes is cut there, after it is cleaned:
// a cut before could leave the first half of a quoted value that no rule
// then sees as quoted. For the same reason a line Docker split is joined
// again first (see dockerSplit).
func LogLines(text string, most int) (lines []string, redactions int) {
	return logLines(entries(text), most, false)
}

// LogTail is LogLines for the newest lines of a longer log: its first
// entry may continue one that lies before the window, the second half of a
// quoted value whose opening quote is not there. The first line is left
// out, and with it what is joined to it. Where that line is a record's
// head, the lines that follow it until the next record are cleaned
// strictly, as the rest of a record whose logger the window left out.
func LogTail(text string, most int) (lines []string, redactions int) {
	raw := entries(text)
	if len(raw) == 0 {
		return []string{}, 0
	}
	head := recordHeader.MatchString(withoutControls(terminalSequence.ReplaceAllString(raw[0], "")))
	return logLines(raw[1:], most, head)
}

// dockerSplit is the length at which Docker cuts a container's line into
// partial entries of the journal; the Supervisor serves each entry as a
// line of its own and does not join them
// (supervisor/utils/systemd_journal.py:43-48, :98-132 @0097bc7). Measured
// (notes/r0-diagnose-plan.md §5d): a record of 20 KiB reaches Core's view
// as a line of exactly 16 384 bytes, its colour counted, and the rest; a
// character cut there arrives as U+FFFD, and the first line grows to
// 16 386 bytes. So a line of at least this many bytes, as read, is joined
// with the next.
const dockerSplit = 16 << 10

// entries splits a raw log into its lines, each line Docker split joined
// with what follows it, invalid UTF-8 replaced.
func entries(text string) []string {
	text = strings.TrimSuffix(strings.ToValidUTF8(text, "�"), "\n")
	if text == "" {
		return nil
	}
	var raw []string
	joining := false
	for line := range strings.SplitSeq(text, "\n") {
		if joining {
			raw[len(raw)-1] += line
		} else {
			raw = append(raw, line)
		}
		joining = len(line) >= dockerSplit
	}
	return raw
}

// logLines cleans the lines of a raw log, as LogLines says; inRecords
// says the log holds records where the lines left do not show it.
func logLines(raw []string, most int, inRecords bool) (lines []string, redactions int) {
	if len(raw) == 0 {
		return []string{}, 0
	}
	for i, line := range raw {
		raw[i] = withoutControls(terminalSequence.ReplaceAllString(line, ""))
	}
	inRecords = inRecords || slices.ContainsFunc(raw, recordHeader.MatchString)
	lines = make([]string, 0, len(raw))
	for start := 0; start < len(raw); {
		end := start + 1
		for end < len(raw) && !recordHeader.MatchString(raw[end]) {
			end++
		}
		head, logger, first := "", "", raw[start]
		if m := recordHeader.FindStringSubmatch(raw[start]); m != nil {
			head, logger, first = m[1]+"["+m[2]+"] ", m[2], m[3]
		}
		body := append([]string{first}, raw[start+1:end]...)
		var clean string
		var n int
		if head == "" && inRecords {
			clean, n = logText(logger, strings.Join(body, "\n"), true)
		} else {
			clean, n = LogText(logger, strings.Join(body, "\n"))
		}
		redactions += n
		for i, line := range strings.Split(clean, "\n") {
			if i == 0 {
				line = head + line
			}
			lines = append(lines, cutAt(line, most))
		}
		start = end
	}
	return lines, redactions
}

// withoutControls drops the control characters a terminal acts on, the
// tab kept.
func withoutControls(line string) string {
	return strings.Map(func(r rune) rune {
		if (r < 0x20 && r != '\t') || r == 0x7f || (r >= 0x80 && r < 0xa0) {
			return -1
		}
		return r
	}, line)
}

// cutAt cuts s to at most most bytes, on a character's boundary.
func cutAt(s string, most int) string {
	if len(s) <= most {
		return s
	}
	cut := most
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}
