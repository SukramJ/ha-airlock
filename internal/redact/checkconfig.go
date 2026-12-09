// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package redact

import (
	"regexp"
	"strings"
)

// The messages of Core's check of the configuration quote what the owner
// wrote, in more places than one marker finds (measured on Core 2026.12.0:
// "… for dictionary value 'http->ssl_profile', got 'hunter2-in-error'"):
//
//   - a schema error ends in ", got " and the repr of the value at the
//     path, a whole mapping with its siblings when the path names one
//     (config.py:496-504 @7cabde12812), and its validator's text before
//     the path quotes the value too (helpers/config_validation.py:226,
//     :234, :258 @7cabde12812);
//   - a custom validator's text is free (config.py:555);
//   - a YAML error names a secret or an environment variable's raw value
//     (helpers/check_config.py:164; annotatedyaml's loader, not read at
//     the pin);
//   - a package's error carries its validator's text
//     (helpers/check_config.py:108).
//
// So a line is not cleaned by what it holds but rebuilt from what the
// server recognises: the domain, the file, the line, the path of keys and
// the forms that carry names only. Everything after those is replaced,
// and a line of no known form is replaced whole. The diagnosis keeps where
// the error is; the file itself is read through config_file_read, which
// redacts by key.
//
// Left open: Core joins messages with newlines, and a validator that echoes
// a value raw (helpers/config_validation.py:234, :258) carries the value's
// own newlines. A line of such a value that is written in the shape of a
// known message passes as one. It needs a value that holds a newline and
// Core's message syntax, and leaks that value alone.
var (
	// schemaPrefix is "Invalid config for '<domain>'", optionally
	// " from integration '<integration>'" and " at <file>, line <n>"
	// (config.py:459-472, :540-554 @7cabde12812).
	schemaPrefix = regexp.MustCompile(`^(Invalid config for '[a-z0-9_]+'(?: from integration '[a-z0-9_]+')?(?: at [^,\n]+, line [0-9]+)?): (.*)$`)
	// unknownKey and missingKey name keys, never values
	// (config.py:474-486 @7cabde12812).
	unknownKey = regexp.MustCompile(`^'[^'\n]*' is an invalid option for '[a-z0-9_.]+'(?: \(did you mean (?:'[^'\n]*'(?: or )?)+\?\))?, check: [^ \n]*`)
	missingKey = regexp.MustCompile(`^required key '[^'\n]*' not provided`)
	// valuePath is the path of keys of a mapping's value, before ", got "
	// (config.py:473, :491-492, :502). It is kept only where it stands
	// once: the validator's text before it and the repr after it can echo
	// the owner's value, which can hold the same words.
	valuePath = regexp.MustCompile(`for dictionary value '([^'\n]*)', got `)
	// yamlLoad keeps the file of a load error (check_config.py:164).
	yamlLoad = regexp.MustCompile(`^(Error loading [^ :\n]+): `)
	// yamlMark is where a YAML error stands, as PyYAML prints it: a file,
	// a line, a column.
	yamlMark = regexp.MustCompile(`^\s+in "[^"\n]*", line \d+, column \d+$`)
	// packageError keeps the package's name
	// (check_config.py:108), and where it stands when Core knows it
	// (config.py:578-584 @7cabde12812).
	packageError = regexp.MustCompile(`^(Setup of package '[^'\n]*'(?: at [^,\n]+, line [0-9]+)? failed): `)
	// importErrors are about loading an integration's code, not about
	// what the owner wrote (check_config.py:145, :147, :203, :216, :291,
	// :299 @7cabde12812): they pass, through String.
	importErrors = regexp.MustCompile(`^(?:Integration error: [a-z0-9_]+ - |Component error: [a-z0-9_]+ - |Platform error '[a-z0-9_]+' from integration '[a-z0-9_]+' - |Error importing config platform [a-z0-9_]+: )`)
	// notFound are the two messages of a missing file
	// (check_config.py:154, :162).
	notFound = regexp.MustCompile(`^(?:File configuration\.yaml not found\.|File not found: [^ \n]+)$`)
)

// CheckConfig returns the errors or warnings of Core's check of the
// configuration with every part that can quote a value replaced, and how
// many parts were. Lines are Core's messages joined by newlines
// (helpers/check_config.py:60-82 @7cabde12812).
func CheckConfig(s string) (clean string, redactions int) {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		kept, replaced := checkLine(line)
		clean, n := String(kept)
		lines[i] = clean
		redactions += n
		if replaced {
			redactions++
		}
	}
	return strings.Join(lines, "\n"), redactions
}

// checkLine rebuilds one line from the parts the server recognises; replaced
// reports whether anything of it was left out. A line of no known form is
// replaced whole.
func checkLine(line string) (kept string, replaced bool) {
	if kept, replaced, known := rebuild(line); known {
		return kept, replaced
	}
	return Mark, true
}

// rebuild rebuilds a line of a form Core's configuration messages take;
// known reports whether the line has one of them.
func rebuild(line string) (kept string, replaced, known bool) {
	switch {
	case strings.TrimSpace(line) == "", notFound.MatchString(line), yamlMark.MatchString(line):
		return line, false, true
	case importErrors.MatchString(line):
		return line, false, true
	}
	if m := schemaPrefix.FindStringSubmatch(line); m != nil {
		prefix, rest := m[1], m[2]
		if k := unknownKey.FindString(rest); k != "" {
			return prefix + ": " + k, k != rest, true
		}
		if k := missingKey.FindString(rest); k != "" {
			return prefix + ": " + k, k != rest, true
		}
		// The path is kept only where it and the repr's opening stand
		// once: a repr that holds the marker without a genuine one
		// would otherwise name its own text as the path.
		if paths := valuePath.FindAllStringSubmatch(rest, -1); len(paths) == 1 && strings.Count(rest, "', got ") == 1 {
			return prefix + ": the value at '" + paths[0][1] + "' is invalid: " + Mark, true, true
		}
		return prefix + ": " + Mark, true, true
	}
	if m := yamlLoad.FindStringSubmatch(line); m != nil {
		return m[1] + ": " + Mark, true, true
	}
	if m := packageError.FindStringSubmatch(line); m != nil {
		return m[1] + ": " + Mark, true, true
	}
	return "", false, false
}
