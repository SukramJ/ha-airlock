// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package redact

import (
	"regexp"
	"strings"
	"unicode"
)

// Core's log records quote what the owner configured. Measured on Core
// 2026.12.0: an invalid entry of a YAML integration is logged at ERROR by
// the logger homeassistant.config as "… for dictionary value
// 'sensor->0->state_class', got 'hunter2-in-log'", and a value taken from
// secrets.yaml by !secret is printed the same way, unmarked, although Core
// means to replace a secret's value (config.py:493-494 @7cabde12812); the
// record names secrets.yaml and its line. Read at the same pin, more forms
// quote:
//
//   - Core's schema error (config.py:336-345, :496-503);
//   - Core's validation error, ". Got <repr>" (helpers/validation_errors.py:299),
//     which an automation logs with its name, and a blueprint's with all its
//     inputs (components/automation/config.py:141-153);
//   - the command of command_line and shell_command
//     (components/command_line/utils.py:245-273,
//     components/shell_command/services.py:128-130), and a template's source
//     (helpers/template/__init__.py:830-836);
//   - the resource an integration was configured with, a URL with its key in
//     the path or the query, and the response
//     (components/rest/data.py:182, :188-190, :217-222);
//   - the exception's message, which Python prints as a traceback's last
//     line; system_log stores the traceback whole
//     (components/system_log/__init__.py:183-185).
//
// So a line is rebuilt where its form is known (CheckConfig's forms, a
// traceback's frames, the forms of the loggers below), and otherwise
// cleaned: a mapping or a list, a quoted text other than an entity id, a
// "got" tail, a URL's user, path and query, and what String finds are
// replaced. A logger that speaks about the owner's files or prints what the
// owner wrote keeps CheckConfig's rule: a line of no known form is replaced
// whole. Free text from every integration cannot be proven clean; this
// removes the forms known to quote, and claims no more.
var (
	// strictLoggers log the owner's files, commands or templates:
	// config.py's _LOGGER, helpers/check_config.py, bootstrap.py,
	// command_line's and shell_command's package loggers and the template
	// helper's module logger.
	strictLoggers = map[string]bool{
		"homeassistant.config":                   true,
		"homeassistant.helpers.check_config":     true,
		"homeassistant.bootstrap":                true,
		"homeassistant.components.command_line":  true,
		"homeassistant.components.shell_command": true,
		"homeassistant.helpers.template":         true,
	}
	// strictPrefixes are loggers of libraries that load the owner's YAML;
	// annotatedyaml's source is not read here, so all of it is strict.
	strictPrefixes = []string{"annotatedyaml"}
	// loggerForms are the lines of a strict logger whose words are kept:
	// the first group, a mark for what follows, and the second group.
	loggerForms = map[string][]*regexp.Regexp{
		"homeassistant.components.command_line": {
			regexp.MustCompile(`^(Command failed \(with return code -?\d+\)|Timeout for command|Error trying to exec command): .*()$`),
		},
		"homeassistant.components.shell_command": {
			regexp.MustCompile(`^(Error running command): .*(, return code: -?\d+)$`),
			regexp.MustCompile(`^(Error rendering command template)()$`),
		},
		"homeassistant.helpers.template": {
			regexp.MustCompile(`^(Template variable (?:warning|error)): .*()$`),
		},
	}
	// collection is a Python repr of a mapping or a list, as far as its
	// last closing bracket on the line.
	collection = regexp.MustCompile(`\{.*\}|\[.*\]`)
	// stringPrefixes are the prefixes of a Python string literal, which
	// open a quote although a letter stands before it (b'…').
	// Lower case only: Python's repr writes them so, and "plan B's" is
	// English.
	stringPrefixes = map[string]bool{"b": true, "r": true, "u": true, "f": true, "br": true, "rb": true, "fr": true, "rf": true}
	// entityID is kept inside quotes: it names, and a rule decides it.
	entityID = regexp.MustCompile(`^[a-z_][a-z0-9_]*\.[a-z0-9_]+$`)
	// gotTail is the repr after ", got " (config.py:502) or ". Got "
	// (helpers/validation_errors.py:299).
	gotTail = regexp.MustCompile(`(?i)[,.] got .*$`)
	// logURL is a URL: its scheme, user information (which may hold an @
	// or a slash of a password), host and port, and the rest.
	logURL = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://)([^\s'"<>]*@)?([^\s/?#@'"<>:]+(?::\d+)?)([/?#][^\s<>]*)?`)
	// bareAddress is an IPv4 address with a path and no scheme.
	bareAddress = regexp.MustCompile(`\b(\d{1,3}(?:\.\d{1,3}){3}(?::\d+)?)(/[^\s<>]*)`)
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
	strict := strictLoggers[logger]
	for _, p := range strictPrefixes {
		strict = strict || strings.HasPrefix(logger, p)
	}
	return logText(logger, s, strict)
}

// StrictText is LogText for a text of no logger that can state a value
// without quoting it: a line of a known form is rebuilt as LogText
// rebuilds it, any other line is replaced whole, an exception's type kept.
func StrictText(s string) (clean string, redactions int) {
	return logText("", s, true)
}

// logText is LogText with the strictness given.
func logText(logger, s string, strict bool) (clean string, redactions int) {
	lines := strings.Split(s, "\n")
	inFrame := false
	for i, line := range lines {
		kept, n := logLine(line, logger, strict, inFrame)
		lines[i] = kept
		redactions += n
		inFrame = traceFrame.MatchString(line) || (inFrame && strings.HasPrefix(line, "    "))
	}
	return strings.Join(lines, "\n"), redactions
}

// logLine cleans one line; inFrame says the line follows a traceback's
// frame, where Python prints the frame's code.
func logLine(line, logger string, strict, inFrame bool) (clean string, redactions int) {
	switch {
	case traceHeader.MatchString(line), traceFrame.MatchString(line), traceCarets.MatchString(line):
		return line, 0
	case inFrame && strings.HasPrefix(line, "    "):
		// The code of a frame is Python source, a custom integration's
		// included, which can hold a key: cleaned as free text.
		return freeText(line)
	}
	if kept, replaced, known := rebuild(line); known {
		if !replaced {
			// A form that passes whole (an import error, a missing
			// file) can still carry free text after its words.
			return freeText(kept)
		}
		clean, n := String(kept)
		return clean, n + 1
	}
	for _, form := range loggerForms[logger] {
		if m := form.FindStringSubmatch(line); m != nil {
			if m[0] == m[1] {
				return line, 0
			}
			return m[1] + ": " + Mark + m[2], 1
		}
	}
	if strict {
		if m := exceptionLine.FindStringSubmatch(line); m != nil {
			return m[1] + ": " + Mark, 1
		}
		return Mark, 1
	}
	return freeText(line)
}

// freeText cleans a line of no known form: a mapping or a list, a quoted
// text other than an entity id, a URL's user, path and query, an address's
// path, a position and a "got" tail are replaced, and String runs over the rest.
func freeText(line string) (clean string, redactions int) {
	count := 0
	line = collection.ReplaceAllStringFunc(line, func(string) string {
		count++
		return Mark
	})
	line = quotes(line, &count)
	line = logURL.ReplaceAllStringFunc(line, func(m string) string {
		p := logURL.FindStringSubmatch(m)
		scheme, user, host, rest := p[1], p[2], p[3], p[4]
		path, after, changed := cutPath(rest)
		if user != "" {
			changed = true
		}
		if changed {
			count++
		}
		return scheme + host + path + after
	})
	line = bareAddress.ReplaceAllStringFunc(line, func(m string) string {
		p := bareAddress.FindStringSubmatch(m)
		path, after, changed := cutPath(p[2])
		if path == "/"+Mark && !changed {
			return m
		}
		if changed {
			count++
		}
		return p[1] + path + after
	})
	if gotTail.MatchString(line) {
		line = gotTail.ReplaceAllString(line, ", got "+Mark)
		count++
	}
	// Before String, which reads a pair more strictly.
	line, n := positions(line, listed)
	count += n
	clean, n = String(line)
	return clean, count + n
}

// quotes replaces a text in single, double or back quotes, other than an
// entity id, and counts it. A quote that is not closed on its line opens a
// value that goes on past it, cut by Docker (redact.LogLines joins what it
// can) or by the window, or written over several lines: from it to the end
// of the line is replaced. An apostrophe inside or after a word (can't,
// users') opens nothing, unless the next single quote follows with no
// space between (key'…'x, -p'…'): an apostrophe's text runs on to the
// next word. A Python string's prefix as its repr writes it (b'…') opens
// a quote.
func quotes(line string, count *int) string {
	var b strings.Builder
	for i := 0; i < len(line); {
		q := line[i]
		if q != '\'' && q != '"' && q != '`' {
			b.WriteByte(q)
			i++
			continue
		}
		end := strings.IndexByte(line[i+1:], q)
		if q == '\'' && !opensQuote(line[:i]) && (end < 0 || strings.ContainsFunc(line[i+1:i+1+end], unicode.IsSpace)) {
			// An apostrophe (don't 'x'), not a quote.
			b.WriteByte(q)
			i++
			continue
		}
		if end > 0 && escaped(line[i+1:i+1+end]) {
			// Python's repr of a text with both kinds of quotes, or a
			// folder that ends in a backslash: the last quote of its kind
			// lies behind what either holds.
			end = strings.LastIndexByte(line[i+1:], q)
		}
		if end >= 0 {
			inner := line[i+1 : i+1+end]
			if entityID.MatchString(inner) {
				b.WriteString(line[i : i+2+end])
			} else {
				b.WriteString(Mark)
				*count++
			}
			i += end + 2
			continue
		}
		b.WriteString(Mark)
		*count++
		break
	}
	return b.String()
}

// escaped says whether an odd number of backslashes ends s.
func escaped(s string) bool { return (len(s)-len(strings.TrimRight(s, `\`)))%2 == 1 }

// opensQuote says whether a single quote after before opens a quote: no
// word stands before it, or a Python string's prefix does.
func opensQuote(before string) bool {
	word := before[len(strings.TrimRightFunc(before, inWord)):]
	return word == "" || stringPrefixes[word]
}

// inWord says whether r belongs to a word.
func inWord(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// cutPath replaces a URL's path and query, keeping a bare slash and the
// punctuation that ends a sentence after it; changed reports a
// replacement.
func cutPath(rest string) (path, after string, changed bool) {
	trimmed := strings.TrimRight(rest, ".,;:)]}'\"")
	after = rest[len(trimmed):]
	if trimmed == "" || trimmed == "/" || trimmed == "/"+Mark {
		return trimmed, after, false
	}
	return "/" + Mark, after, true
}
