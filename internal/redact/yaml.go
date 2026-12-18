// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package redact

import (
	"regexp"
	"strings"
)

// fileWords are key words whose values a file hides beside sensitiveKeys:
// a file holds what the owner typed, an alarm's code or a lock's pin among
// it (ADR 0020, decision 9). They are matched as whole words of a key, so
// that "code" hides alarm_code but not barcode_format, and "key" hides
// ssh_key but not monkey.
var fileWords = []string{
	"latitude", "longitude", "elevation", "code", "pin", "username", "auth", "key",
	"pass", "passphrase", "pwd", "psk",
}

// yamlKey is a line that starts a mapping entry, also inside a list item:
// its indentation, the key, plain or quoted, and the rest after the colon.
var yamlKey = regexp.MustCompile(`^(\s*(?:-\s+)*)("[^"]*"|'[^']*'|[^\s#'"\-?:,\[\]{}][^#:]*?)\s*:(?:\s+(.*))?$`)

// flowKey is a key and its value inside a flow mapping, {code: 1234}: a
// quoted value whole, or a plain one up to the next comma or bracket, so
// that a nested mapping is read in its turn.
var flowKey = regexp.MustCompile(`([{,]\s*)("[^"]*"|'[^']*'|[A-Za-z0-9_\-]+)(\s*:\s*)("(?:[^"\\]|\\.)*"?|'(?:[^']|'')*'?|[^,{}\[\]\s][^,{}\[\]]*)`)

// anyKey is a key anywhere in a line, for a flow collection that goes on
// to the next line.
var anyKey = regexp.MustCompile(`("[^"]*"|'[^']*'|[A-Za-z0-9_\-]+)\s*:`)

// secretRef is a value that names a secret and holds none.
var secretRef = regexp.MustCompile(`^!secret\s+[A-Za-z0-9_.\-]+\s*(?:#.*)?$`)

// envRef is a value that takes an environment variable: the name is kept,
// a default after it is hidden (annotatedyaml 1.0.2 loader.py:342-352).
var envRef = regexp.MustCompile(`^(!env_var\s+[A-Za-z0-9_]+)(\s+.*)?$`)

// hiding is what YAML is hiding beyond the line it is on.
type hiding struct {
	// block is the indentation of the sensitive key whose deeper lines
	// are hidden; -1 for none.
	block int
	// quote is the quote a value hidden on an earlier line left open,
	// and depth the brackets it left open; the lines go until they close,
	// whatever their indentation.
	quote byte
	depth int
}

// YAML returns the text of a YAML file, or of a template, with sensitive
// values replaced, and how many were. It reads lines, not a tree: a value
// under a sensitive key is replaced, and so is every line beneath that key
// that is indented deeper or is a comment, and every line a quoted or
// bracketed value of it runs on to. "!secret name" is kept, a reference
// and no value. A commented-out entry of a sensitive key loses its value.
// Every other line passes String. It is no proof that nothing sensitive is
// left: an owner's file can hold a credential under any key, in a URL or
// in free text.
func YAML(text string) (clean string, redactions int) {
	return YAMLHiding(text, nil)
}

// YAMLHiding is YAML that also hides the value and the block beneath
// every key secret holds: an entity id whose state may be a secret, under
// which a scene keeps what it captured. A nil secret hides nothing more.
func YAMLHiding(text string, secret func(key string) bool) (clean string, redactions int) {
	lines := strings.Split(text, "\n")
	count := 0
	h := hiding{block: -1}
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		hide := func() {
			if trimmed != "" {
				lines[i] = line[:indent] + Mark
				count++
			}
		}
		if h.quote != 0 || h.depth > 0 {
			hide()
			h.quote, h.depth = carry(trimmed, h.quote, h.depth)
			continue
		}
		if h.block >= 0 {
			// A list may sit at its key's own indentation in YAML, and a
			// comment at any.
			if trimmed == "" || indent > h.block || strings.HasPrefix(trimmed, "#") ||
				(indent == h.block && strings.HasPrefix(trimmed, "- ")) {
				hide()
				continue
			}
			h.block = -1
		}
		if strings.HasPrefix(trimmed, "#") {
			lines[i] = comment(line, &count)
			continue
		}
		m := yamlKey.FindStringSubmatchIndex(line)
		if len(m) < 8 || !hidden(unquote(line[m[4]:m[5]]), secret) {
			lines[i] = flowValues(line, &count)
			h.depth = openFlow(line)
			continue
		}
		h.block = m[4]
		if m[6] < 0 {
			continue
		}
		value := strings.TrimSpace(line[m[6]:m[7]])
		switch {
		case value == "" || strings.HasPrefix(value, "#") || secretRef.MatchString(value):
		case envRef.MatchString(value):
			sub := envRef.FindStringSubmatch(value)
			if strings.TrimSpace(sub[2]) != "" {
				lines[i] = line[:m[6]] + sub[1] + " " + Mark
				count++
			}
		default:
			lines[i] = line[:m[6]] + Mark
			count++
			h.quote, h.depth = carry(value, 0, 0)
		}
	}
	return strings.Join(lines, "\n"), count
}

// hidden says whether the value under key is hidden: a sensitive key, or
// one secret holds.
func hidden(key string, secret func(string) bool) bool {
	return fileSensitive(key) || secret != nil && secret(key)
}

// carry reads a hidden value's text and returns the quote and the bracket
// depth it leaves open for the next line. A value opened by a quote goes
// until the quote closes; one opened by a bracket until the brackets
// balance. The reading only needs to err towards hiding more.
func carry(s string, quote byte, depth int) (open byte, deep int) {
	if quote == 0 && depth == 0 {
		switch {
		case strings.HasPrefix(s, `"`), strings.HasPrefix(s, `'`):
			quote, s = s[0], s[1:]
		case strings.HasPrefix(s, "["), strings.HasPrefix(s, "{"):
		default:
			return 0, 0
		}
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote == '"' && c == '\\':
			i++
		case quote != 0 && c == quote:
			if quote == '\'' && i+1 < len(s) && s[i+1] == '\'' {
				i++
				continue
			}
			quote = 0
		case quote != 0:
		case c == '"' || c == '\'':
			quote = c
		case c == '[' || c == '{':
			depth++
		case c == ']' || c == '}':
			depth = max(0, depth-1)
		}
	}
	return quote, depth
}

// openFlow returns the depth of a flow collection a line leaves open where
// it names a sensitive key: the lines it runs on to may hold that key's
// value. Zero for every other line.
func openFlow(line string) int {
	start := strings.IndexAny(line, "[{")
	if start < 0 {
		return 0
	}
	_, depth := carry(line[start:], 0, 0)
	if depth == 0 {
		return 0
	}
	for _, m := range anyKey.FindAllStringSubmatch(line, -1) {
		if fileSensitive(unquote(m[1])) {
			return depth
		}
	}
	return 0
}

// comment hides the value of a commented-out entry of a sensitive key, and
// passes every other comment through String.
func comment(line string, count *int) string {
	hash := strings.Index(line, "#")
	inner := strings.TrimLeft(line[hash:], "# \t")
	if m := yamlKey.FindStringSubmatchIndex(inner); len(m) >= 8 && m[6] >= 0 && fileSensitive(unquote(inner[m[4]:m[5]])) {
		value := strings.TrimSpace(inner[m[6]:m[7]])
		if value != "" && !secretRef.MatchString(value) {
			*count++
			return line[:len(line)-len(inner)] + inner[:m[6]] + Mark
		}
	}
	out, n := String(line)
	*count += n
	return out
}

// flowValues hides a sensitive value inside a flow mapping and passes the
// line through String.
func flowValues(line string, count *int) string {
	line = flowKey.ReplaceAllStringFunc(line, func(s string) string {
		sub := flowKey.FindStringSubmatch(s)
		value := strings.TrimSpace(sub[4])
		if !fileSensitive(unquote(sub[2])) || secretRef.MatchString(value) {
			return s
		}
		*count++
		return sub[1] + sub[2] + sub[3] + Mark
	})
	out, n := String(line)
	*count += n
	return out
}

// fileSensitive says whether a key of a file names a sensitive value: a
// key of sensitiveKeys, or one with a word of fileWords.
func fileSensitive(key string) bool {
	if isSensitiveKey(key) {
		return true
	}
	words := strings.FieldsFunc(strings.ToLower(key), func(c rune) bool {
		return (c < 'a' || c > 'z') && (c < '0' || c > '9')
	})
	for _, w := range words {
		for _, f := range fileWords {
			if w == f {
				return true
			}
		}
	}
	return false
}

func unquote(key string) string {
	key = strings.TrimSpace(key)
	if len(key) >= 2 && (key[0] == '"' || key[0] == '\'') && key[len(key)-1] == key[0] {
		return key[1 : len(key)-1]
	}
	return key
}
