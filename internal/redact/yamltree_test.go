// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package redact_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/redact"
)

// A text helper's first value is its password in password mode, and the
// file that holds it need not say which helper it is of.
func TestYAMLRedactionHidesWhatATextHelperStartsWith(t *testing.T) {
	t.Parallel()
	for _, in := range []string{
		"input_text:\n  vault:\n    mode: password\n    initial: V9V9\n    max: 20\n",
		"input_text:\n  vault:\n    initial: \"V9V9\"\n    mode: password\n    max: 20\n",
		"vault:\n  initial: >-\n    V9V9\n  max: 20\n",
		"input_text: {vault: {initial: V9V9, mode: password}}\nmax: 20\n",
		"# initial: V9V9\nmax: 20\n",
	} {
		out, _ := redact.YAML(in)
		if strings.Contains(out, "V9V9") || !strings.Contains(out, "max: 20") {
			t.Errorf("%q became:\n%s", in, out)
		}
	}
	const other = "automation:\n  - initial_state: true\n    alias: Initial run\n"
	if out, n := redact.YAML(other); out != other || n != 0 {
		t.Errorf("initial_state was taken for the first value of a text:\n%s", out)
	}
}

// Every notation YAML has for the value of a key: the value goes, the
// entries beside it and the layout stay.
func TestYAMLRedactionFindsAValueInEveryNotation(t *testing.T) {
	t.Parallel()
	const m = redact.Mark
	for _, c := range []struct{ in, want string }{
		// Nested in a flow collection; a key that starts a line takes the
		// rest of its value's lines with it.
		{"m: {token: {value: V9V9}, host: y}", "m: {token: " + m + ", host: y}"},
		{"m: {code: [V9V9, b], host: y}", "m: {code: " + m + ", host: y}"},
		{"m: [{a: b}, {pin: {x: [V9V9]}}, c]", "m: [{a: b}, {pin: " + m + "}, c]"},
		{"m: [code: V9V9, c]", "m: [code: " + m + ", c]"},
		{"m: {? code : V9V9, c: d}", "m: {? code : " + m + ", c: d}"},
		{"m: {code: !x,y V9V9, c: d}", "m: {code: " + m + ", c: d}"},
		{"m: {code: a \"b, pin: V9V9, c: d}", "m: {code: " + m + ", pin: " + m + ", c: d}"},
		{"m: {a: b, # }\n  code: [V8,\n  V9V9], c: d}\nn: 1", "m: {a: b, # }\n  code: " + m + "\n  " + m + "\nn: 1"},
		// JSON's style, over lines.
		{"{\n  \"code\":\"V9V9\",\n  \"host\":\"y\"\n}", "{\n  \"code\":" + m + ",\n  \"host\":\"y\"\n}"},
		{"{\"a\":{\n\"pin\":\n[\"V9V9\"\n]},\"host\":1}", "{\"a\":{\n\"pin\":\n" + m + "\n" + m + "},\"host\":1}"},
		// An anchor or a tag before a value that goes on in column 0.
		{"password: &p \"abc\nV9V9\"\nn: 1", "password: " + m + "\n" + m + "\nn: 1"},
		{"password: !!str 'abc\nV9V9'\nn: 1", "password: " + m + "\n" + m + "\nn: 1"},
		{"api_keys: &p !!seq [abc,\nV9V9]\nn: 1", "api_keys: " + m + "\n" + m + "\nn: 1"},
		// The value begins on a line of its own.
		{"password:\n  \"abc\nV9V9\"\nn: 1", "password:\n  " + m + "\n" + m + "\nn: 1"},
		{"auth:\n  user: [a,\nV9V9]\nn: 1", "auth:\n  " + m + "\n" + m + "\nn: 1"},
		// A dash alone, at the key's own indentation.
		{"api_keys:\n-\n  V9V9\nn: 1", "api_keys:\n" + m + "\n  " + m + "\nn: 1"},
		// An explicit key.
		{"? code\n: V9V9\nn: 1", "? code\n: " + m + "\nn: 1"},
		{"- ? code\n  :\n    - V9V9\n- n: 1", "- ? code\n  :\n    " + m + "\n- n: 1"},
		// A key written with an escape, an anchor or as an alias.
		{`"p\x69n": V9V9`, `"p\x69n": ` + m},
		{"- &k pin\n- *k : V9V9\n- n: 1", "- &k pin\n- *k : " + m + "\n- n: 1"},
		// A value kept under a harmless key and taken by a sensitive one.
		{"a: &p V9V9\npassword: *p\nn: 1", "a: " + m + "\npassword: " + m + "\nn: 1"},
		{"a: &p\n  b: V9V9\n  c: d\nauth: *p\nn: 1", "a: " + m + "\n  " + m + "\n  " + m + "\nauth: " + m + "\nn: 1"},
		{"a: &p\n- V9V9\n- b\ncode: [*p]\nn: 1", "a: " + m + "\n" + m + "\n" + m + "\ncode: " + m + "\nn: 1"},
		{"a:\n- b\n- &p V9V9\n- c\npin: *p", "a:\n- b\n- " + m + "\n- c\npin: " + m},
		{"a: {b: &p V9V9, c: [&q {x: V9V9}, d]}\npin: {x: *p, y: *q}", "a: {b: " + m + ", c: [" + m + ", d]}\npin: " + m},
		{"&p V9V9: b\npin: *p\nn: 1", m + ": b\npin: " + m + "\nn: 1"},
		{"a: &p |\n  V9V9\nb: c\npin: *p", "a: " + m + "\n  " + m + "\nb: c\npin: " + m},
		{"a: &p V9V9\nb: &q {c: *p}\nd: e\npin: *q", "a: " + m + "\nb: " + m + "\nd: e\npin: " + m},
		{"a: &p b\nc: *p\npin: V9V9", "a: &p b\nc: *p\npin: " + m},
		// The words of a key, whatever joins them.
		{"sshKey: V9V9\nuser-name: V9V9\napi-key: V9V9", "sshKey: " + m + "\nuser-name: " + m + "\napi-key: " + m},
		{"note: |\n  -----BEGIN PRIVATE KEY-----\n  V9V9\n  -----END PRIVATE KEY-----\nn: 1", "note: |\n  " + m + "\n  " + m + "\n  " + m + "\nn: 1"},
		// A reference holds no value.
		{"m: {code: !secret a_b, c: d}", "m: {code: !secret a_b, c: d}"},
		{"? code\n: !secret a_b", "? code\n: !secret a_b"},
	} {
		if out, _ := redact.YAML(c.in); out != c.want {
			t.Errorf("%q became\n%s\nwant\n%s", c.in, out, c.want)
		}
	}
}

// What looks like the start of a collection or a quote inside a text does
// not hide the key after it from the reading, nor anything without one.
func TestYAMLRedactionReadsPastTextThatLooksLikeNotation(t *testing.T) {
	t.Parallel()
	for _, before := range []string{
		"a: it's {here",
		"a: text\n  \"goes on\n  [here",
		"a: >-\n  {% if \"x %}\n\n  it's [",
		"a: |2\n    'x\n  {",
		"- a: b # it's {\n- c",
		"%YAML 1.1\n---",
		"a: {b: \"}\", c: '}'''}",
		"a: \"\\\"{\"",
		"a: http://x/#it's",
		"a: *b",
		"a: &x\n  b: c\n  d: e\n  - f",
	} {
		in := before + "\nm: {token: {value: V9V9}}\nn: 1"
		want := before + "\nm: {token: " + redact.Mark + "}\nn: 1"
		if out, _ := redact.YAML(in); out != want {
			t.Errorf("%q became\n%s", in, out)
		}
	}
}

// FuzzYAMLRedactionHidesEveryValueUnderASensitiveKey writes a known tree in
// notations the input picks and requires that no value beneath a sensitive
// key is left, and that the lines stay.
func FuzzYAMLRedactionHidesEveryValueUnderASensitiveKey(f *testing.F) {
	for i := range 400 {
		seed := make([]byte, 160)
		x := uint32(i)*2654435761 + 1
		for j := range seed {
			x ^= x << 13
			x ^= x >> 17
			x ^= x << 5
			seed[j] = byte(x >> 11)
		}
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, picks []byte) {
		w := yamlWriter{picks: picks}
		text := w.document()
		out, _ := redact.YAML(text)
		if strings.Contains(out, "HIDE") {
			t.Fatalf("a value under a sensitive key is left:\n%s\n--- of ---\n%s", out, text)
		}
		if strings.Count(out, "\n") != strings.Count(text, "\n") {
			t.Fatalf("the lines changed:\n%s\n--- of ---\n%s", out, text)
		}
	})
}

// yamlWriter writes a tree as YAML. Every choice is the next byte of picks,
// 0 when they are used up, so a tree ends.
type yamlWriter struct {
	picks []byte
	n     int
}

func (w *yamlWriter) pick(n int) int {
	if len(w.picks) == 0 {
		return 0
	}
	p := int(w.picks[0]) % n
	w.picks = w.picks[1:]
	return p
}

func (w *yamlWriter) document() string {
	var b strings.Builder
	b.WriteString([]string{"", "---\n", "# it's a {comment\n"}[w.pick(3)])
	for range 1 + w.pick(4) {
		w.entry(&b, 0, 0, false)
	}
	return b.String()
}

// key returns a key and whether what stands beneath it is hidden.
func (w *yamlWriter) key(hide bool) (key string, sensitive bool) {
	w.n++
	if w.pick(3) == 0 {
		name := []string{"code", "password", "pin", "api_key", "initial", "wifi_psk"}[w.pick(6)]
		// The number keeps a mapping's keys apart; it is no part of
		// "initial", which is matched whole.
		if name != "initial" {
			name = fmt.Sprintf("%s_%d", name, w.n)
		}
		return w.style(name), true
	}
	return w.style(fmt.Sprintf("name_%d", w.n)), hide
}

func (w *yamlWriter) style(key string) string {
	switch w.pick(5) {
	case 1:
		return `"` + key + `"`
	case 2:
		return "'" + key + "'"
	case 3:
		return fmt.Sprintf("&k%d %s", w.n, key)
	default:
		return key
	}
}

func (w *yamlWriter) word(hide bool) string {
	w.n++
	if hide {
		return fmt.Sprintf("HIDE%d", w.n)
	}
	return fmt.Sprintf("show%d", w.n)
}

func (w *yamlWriter) property() string {
	w.n++
	return []string{"", "", "", fmt.Sprintf("&a%d ", w.n), "!tag ", fmt.Sprintf("!tag &a%d ", w.n)}[w.pick(6)]
}

// entry writes one entry of a block mapping at indent; the indent is
// written already where begun.
func (w *yamlWriter) entry(b *strings.Builder, indent, depth int, hide bool) {
	pad := strings.Repeat(" ", indent)
	key, hidden := w.key(hide)
	if w.pick(6) == 1 {
		b.WriteString(pad + "? " + key + "\n" + pad + ":")
	} else {
		b.WriteString(pad + key + ":")
	}
	w.node(b, indent, depth, hidden)
}

// node writes a value behind its key or dash, and ends its line.
func (w *yamlWriter) node(b *strings.Builder, indent, depth int, hide bool) {
	pad := strings.Repeat(" ", indent)
	kinds := 9
	if depth >= 4 {
		kinds = 7
	}
	property := w.property()
	switch w.pick(kinds) {
	case 0:
		b.WriteString(" " + property + w.word(hide) + []string{"", " # it's [a comment", " " + w.word(hide)}[w.pick(3)] + "\n")
	case 1:
		// A quoted scalar may go on in column 0.
		quote := []string{`"`, "'"}[w.pick(2)]
		b.WriteString(" " + property + quote + w.word(hide) + " {: # " + "\n" + w.word(hide) + quote + "\n")
	case 2:
		b.WriteString(" " + property + "\n" + pad + "  " + `"` + w.word(hide) + "\n" + w.word(hide) + `\""` + "\n")
	case 3:
		b.WriteString(" " + property + []string{"|", ">-", "|2"}[w.pick(3)] + "\n" + pad + "  " + w.word(hide) + "\n\n" + pad + "  '{[\" " + w.word(hide) + "\n")
	case 4:
		b.WriteString(" " + property + w.word(hide) + "\n" + pad + "  '[ " + w.word(hide) + "\n")
	case 5, 6:
		b.WriteString(" " + property)
		w.flow(b, depth+1, hide)
		b.WriteString("\n")
	case 7:
		b.WriteString(" " + property + "\n")
		deeper := indent + 1 + w.pick(3)
		for range 1 + w.pick(3) {
			w.entry(b, deeper, depth+1, hide)
		}
	case 8:
		b.WriteString(" " + property + "\n")
		deeper := indent + w.pick(3)
		for range 1 + w.pick(3) {
			b.WriteString(strings.Repeat(" ", deeper) + "-")
			w.item(b, deeper, depth+1, hide)
		}
	}
}

// item writes what stands behind a dash.
func (w *yamlWriter) item(b *strings.Builder, indent, depth int, hide bool) {
	switch w.pick(3) {
	case 0:
		w.node(b, indent, depth, hide)
	case 1:
		b.WriteString("\n" + strings.Repeat(" ", indent+2) + w.word(hide) + "\n")
	case 2:
		var inner strings.Builder
		for range 1 + w.pick(2) {
			w.entry(&inner, indent+2, depth+1, hide)
		}
		b.WriteString(" " + inner.String()[indent+2:])
	}
}

// flow writes a flow collection or a scalar in one.
func (w *yamlWriter) flow(b *strings.Builder, depth int, hide bool) {
	gap := func() string { return []string{"", " ", "\n ", " # it's, a } comment\n  "}[w.pick(4)] }
	kind := w.pick(5)
	if depth > 5 && kind > 2 {
		kind = 0
	}
	switch kind {
	case 0:
		b.WriteString(w.word(hide))
	case 1:
		b.WriteString(`"` + w.word(hide) + `, }\" ` + w.word(hide) + `"`)
	case 2:
		b.WriteString("'" + w.word(hide) + ", ]'' " + w.word(hide) + "'")
	case 3:
		b.WriteString("[" + gap())
		for range w.pick(4) {
			w.flow(b, depth+1, hide)
			b.WriteString(gap() + "," + gap())
		}
		b.WriteString("]")
	case 4:
		b.WriteString("{" + gap())
		for range w.pick(4) {
			key, hidden := w.key(hide)
			b.WriteString(key + ":")
			if !strings.HasSuffix(key, `"`) {
				b.WriteString(" ")
			}
			b.WriteString(gap())
			w.flow(b, depth+1, hidden)
			b.WriteString(gap() + "," + gap())
		}
		b.WriteString("}")
	}
}
