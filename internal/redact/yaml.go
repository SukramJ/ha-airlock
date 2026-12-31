// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package redact

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
)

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
// values replaced, and how many were. It reads the text twice and hides
// what either reading finds. By its lines, whatever they are part of: a
// value under a sensitive key is replaced, and so is every line beneath
// that key that is indented deeper or is a comment, and every line a quoted
// or bracketed value of it runs on to; a commented-out entry of a sensitive
// key loses its value. And by YAML's tokens (treeValues), which find the
// value in the notations a line does not show. "!secret name" is kept, a
// reference and no value. What is left passes String. It is no proof that
// nothing sensitive is left: an owner's file can hold a credential under
// any key, in a URL or in free text.
func YAML(text string) (clean string, redactions int) {
	return YAMLHiding(text, nil)
}

// YAMLHiding is YAML that also hides the value and the block beneath
// every key secret holds: an entity id whose state may be a secret, under
// which a scene keeps what it captured. A nil secret hides nothing more.
func YAMLHiding(text string, secret func(key string) bool) (clean string, redactions int) {
	lines := strings.Split(text, "\n")
	hide := lineValues(lines, secret)
	values := merged(slices.Concat(treeValues(text, secret), pemValues(text)))
	count, start := 0, 0
	for i, line := range lines {
		end := start + len(line)
		for len(values) > 0 && values[0].from < end {
			v := span{max(values[0].from, start) - start, min(values[0].to, end) - start}
			part := line[v.from:v.to]
			v.from += len(part) - len(strings.TrimLeft(part, " \t\r"))
			v.to -= len(part) - len(strings.TrimRight(part, " \t\r"))
			if v.from < v.to {
				hide[i] = append(hide[i], v)
			}
			if values[0].to > end {
				break
			}
			values = values[1:]
		}
		start = end + 1
		var n int
		lines[i], n = replace(line, hide[i])
		count += n
	}
	return strings.Join(lines, "\n"), count
}

// merged returns the stretches in ascending order, those that overlap as
// one.
func merged(values []span) []span {
	slices.SortFunc(values, func(a, b span) int { return cmp.Compare(a.from, b.from) })
	out := values[:0]
	for _, v := range values {
		if n := len(out); n > 0 && v.from < out[n-1].to {
			out[n-1].to = max(out[n-1].to, v.to)
			continue
		}
		out = append(out, v)
	}
	return out
}

// pemValues returns the private keys that stand in the text over several
// lines, one whose end is missing as far as the text goes.
func pemValues(text string) []span {
	var out []span
	for at := 0; ; {
		open := pemHead.FindStringIndex(text[at:])
		if open == nil {
			return out
		}
		v := span{at + open[0], len(text)}
		if whole := patterns[0].FindStringIndex(text[v.from:]); whole != nil {
			v.to = v.from + whole[1]
		}
		out = append(out, v)
		at = v.to
	}
}

// replace returns line with a mark in place of every stretch of hide, those
// that meet as one, and the rest passed through String.
func replace(line string, hide []span) (clean string, redactions int) {
	slices.SortFunc(hide, func(a, b span) int { return cmp.Compare(a.from, b.from) })
	var b strings.Builder
	at := 0
	rest := func(to int) {
		out, n := String(line[at:to])
		b.WriteString(out)
		redactions += n
	}
	for i := 0; i < len(hide); {
		from, to := hide[i].from, hide[i].to
		for i++; i < len(hide) && hide[i].from <= to; i++ {
			to = max(to, hide[i].to)
		}
		rest(from)
		b.WriteString(Mark)
		redactions++
		at = to
	}
	rest(len(line))
	return b.String(), redactions
}

// lineValues returns the stretches of each line to hide, by what the lines
// show.
func lineValues(lines []string, secret func(key string) bool) [][]span {
	out := make([][]span, len(lines))
	h := hiding{block: -1}
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		hide := func() {
			if trimmed != "" {
				out[i] = []span{{indent, len(line)}}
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
				(indent == h.block && (trimmed == "-" || strings.HasPrefix(trimmed, "- "))) {
				hide()
				continue
			}
			h.block = -1
		}
		if strings.HasPrefix(trimmed, "#") {
			out[i] = commentValue(line)
			continue
		}
		m := yamlKey.FindStringSubmatchIndex(line)
		if len(m) < 8 || !hidden(unquote(line[m[4]:m[5]]), secret) {
			out[i] = flowValues(line)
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
			sub := envRef.FindStringSubmatchIndex(line[m[6]:])
			if len(sub) > 4 && sub[4] >= 0 && strings.TrimSpace(line[m[6]+sub[4]:]) != "" {
				out[i] = []span{{m[6] + sub[4] + 1, len(line)}}
			}
		default:
			out[i] = []span{{m[6], len(line)}}
			h.quote, h.depth = carry(value, 0, 0)
		}
	}
	return out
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

// commentValue returns the value of a commented-out entry of a sensitive
// key.
func commentValue(line string) []span {
	hash := strings.Index(line, "#")
	inner := strings.TrimLeft(line[hash:], "# \t")
	if m := yamlKey.FindStringSubmatchIndex(inner); len(m) >= 8 && m[6] >= 0 && fileSensitive(unquote(inner[m[4]:m[5]])) {
		value := strings.TrimSpace(inner[m[6]:m[7]])
		if value != "" && !secretRef.MatchString(value) {
			return []span{{len(line) - len(inner) + m[6], len(line)}}
		}
	}
	return nil
}

// flowValues returns the sensitive values a line shows inside a flow
// mapping.
func flowValues(line string) []span {
	var out []span
	for _, m := range flowKey.FindAllStringSubmatchIndex(line, -1) {
		value := strings.TrimSpace(line[m[8]:m[9]])
		if fileSensitive(unquote(line[m[4]:m[5]])) && !secretRef.MatchString(value) {
			out = append(out, span{m[8], m[9]})
		}
	}
	return out
}

func unquote(key string) string {
	key = strings.TrimSpace(key)
	if len(key) >= 2 && (key[0] == '"' || key[0] == '\'') && key[len(key)-1] == key[0] {
		return key[1 : len(key)-1]
	}
	return key
}
