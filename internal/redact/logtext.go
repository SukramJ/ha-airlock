// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package redact

import (
	"regexp"
	"strings"
)

// Core's log records quote what the owner configured. Measured on Core
// 2026.12.0: an invalid entry of a YAML integration is logged at ERROR by
// the logger homeassistant.config as "… for dictionary value
// 'sensor->0->state_class', got 'hunter2-in-log'", and a value taken from
// secrets.yaml by !secret is printed the same way, unmarked (the record
// names secrets.yaml and its line). The message is Core's schema error
// (config.py:336-345, :496-503 @7cabde12812), so the system log carries what
// the check of the configuration does, and more: integrations log the
// resources they were configured with, a URL with its key in the path or
// the query (components/rest/data.py:182, :188-190, :217-221), and a
// traceback ends in the exception's own message
// (components/system_log/__init__.py:183-185).
//
// So a line is rebuilt where its form is known (CheckConfig's forms, the
// frames of a traceback), and otherwise cleaned: a ", got" tail is
// replaced, a URL keeps its scheme and host only, and String removes what
// is shaped like a credential. A logger that speaks about the owner's
// files keeps CheckConfig's rule: a line of no known form is replaced
// whole. Free text from every integration cannot be proven clean; this
// removes the forms that are known to quote, and claims no more.
var (
	// configLoggers log about the owner's configuration files
	// (config.py's _LOGGER, helpers/check_config.py, bootstrap.py).
	configLoggers = map[string]bool{
		"homeassistant.config":               true,
		"homeassistant.helpers.check_config": true,
		"homeassistant.bootstrap":            true,
	}
	// gotTail is the repr Core and integrations append after ", got ".
	gotTail = regexp.MustCompile(`, got .*$`)
	// logURL is a URL: its scheme, user information, host and the rest.
	logURL = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://)([^\s/?#@'"<>]*@)?([^\s/?#@'"<>]+)([^\s'"<>]*)`)
	// Python's traceback lines (traceback.format_exception): the header,
	// the separators of chained exceptions, a frame, and the carets under
	// the code of a frame.
	traceHeader = regexp.MustCompile(`^(?:Traceback \(most recent call last\):|The above exception was the direct cause of the following exception:|During handling of the above exception, another exception occurred:)$`)
	traceFrame  = regexp.MustCompile(`^\s*File "[^"\n]*", line \d+, in \S+$`)
	traceCarets = regexp.MustCompile(`^\s+[\^~]+$`)
	// exceptionLine is an exception's type and its message.
	exceptionLine = regexp.MustCompile(`^((?:[A-Za-z_]\w*\.)*[A-Z]\w*(?:Error|Exception|Invalid|Exit|Warning|Timeout|Interrupt)): (.*)$`)
)

// LogText returns a log record's message or traceback, from the logger
// named, with every part that can quote a configured value replaced, and
// how many parts were.
func LogText(logger, s string) (clean string, redactions int) {
	strict := configLoggers[logger]
	lines := strings.Split(s, "\n")
	inFrame := false
	for i, line := range lines {
		kept, n := logLine(line, strict, inFrame)
		lines[i] = kept
		redactions += n
		inFrame = traceFrame.MatchString(line) || (inFrame && strings.HasPrefix(line, "    "))
	}
	return strings.Join(lines, "\n"), redactions
}

// logLine cleans one line; inFrame says the line follows a traceback's
// frame, where Python prints the frame's code.
func logLine(line string, strict, inFrame bool) (clean string, redactions int) {
	switch {
	case traceHeader.MatchString(line), traceFrame.MatchString(line), traceCarets.MatchString(line):
		return line, 0
	case inFrame && strings.HasPrefix(line, "    "):
		// The code of a frame is the integration's source, not the
		// owner's configuration; String still runs over it.
		return String(line)
	}
	if kept, replaced, known := rebuild(line); known {
		clean, n := String(kept)
		if replaced {
			n++
		}
		return clean, n
	}
	if m := exceptionLine.FindStringSubmatch(line); m != nil {
		if strict {
			return m[1] + ": " + Mark, 1
		}
		rest, n := freeText(m[2])
		return m[1] + ": " + rest, n
	}
	if strict {
		return Mark, 1
	}
	return freeText(line)
}

// freeText cleans a line of no known form: a URL keeps its scheme and
// host, a ", got" tail is replaced, and String runs over the rest.
func freeText(line string) (clean string, redactions int) {
	count := 0
	line = logURL.ReplaceAllStringFunc(line, func(m string) string {
		p := logURL.FindStringSubmatch(m)
		scheme, user, host, rest := p[1], p[2], p[3], p[4]
		// Punctuation that ends a sentence is not part of the URL.
		trimmed := strings.TrimRight(rest, ".,;:)]}")
		after := rest[len(trimmed):]
		changed := user != ""
		if trimmed != "" && trimmed != "/" {
			trimmed = "/" + Mark
			changed = true
		}
		if changed {
			count++
		}
		return scheme + host + trimmed + after
	})
	if gotTail.MatchString(line) {
		line = gotTail.ReplaceAllString(line, ", got "+Mark)
		count++
	}
	clean, n := String(line)
	return clean, count + n
}
