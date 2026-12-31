// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package redact

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// maxKeyText is how long a key may be to be looked at; a longer one counts
// as sensitive. YAML allows an implicit key 1024 characters.
const maxKeyText = 1024

// treeValues returns the stretches of a YAML text that are the value of a
// sensitive key, in ascending order and apart from one another. It reads
// the text by YAML's tokens, so a value is found whole in whichever
// notation it is written: in a flow collection, nested or over several
// lines, JSON's among them, behind an anchor or a tag, in a list, under an
// explicit key. A text that is no YAML is read as far as it goes; what is
// returned is only ever hidden beside what the lines alone hide.
func treeValues(text string, secret func(key string) bool) []span {
	// What a sensitive key takes by an alias stands at the alias's anchor,
	// before it, and can hold aliases of its own: read again until no name
	// is new, and hide every anchor where they are nested deeper than that.
	taken := map[string]bool{}
	for pass := 0; ; pass++ {
		r := treeReader{text: text, secret: secret, taken: taken, all: pass > maxAliasDepth, node: -1, dash: -1}
		known := len(taken)
		r.read()
		if len(taken) == known || r.all {
			return r.found
		}
	}
}

// maxAliasDepth is how many aliases deep an anchored value is followed.
const maxAliasDepth = 8

// span is a stretch of a text, from its first byte to the one after its
// last.
type span struct{ from, to int }

// treeReader walks the tokens of a YAML text.
type treeReader struct {
	text   string
	secret func(key string) bool
	// taken holds the anchors whose value a hidden value takes by an
	// alias; all says that every anchor counts as one.
	taken map[string]bool
	all   bool
	// pos is the next byte, line where its line starts, and fresh whether
	// no token of that line was read yet.
	pos, line int
	fresh     bool

	// flow holds the open flow collections, indents the columns of the
	// open block collections.
	flow    []flowFrame
	indents []int
	// dash is the column of the list whose item is read, -1 behind a key.
	dash int

	// node is where the last node read starts, its anchor and tag
	// included, -1 when none can be a key; props says that only its anchor
	// or tag was read so far.
	node  int
	props bool
	// asked holds the open explicit keys of the block collections, by
	// their column.
	asked []explicitKey

	// value is the hidden value being read.
	value *hiddenValue
	found []span
}

// flowFrame is an open flow collection.
type flowFrame struct {
	// start is where it opens, with its anchor and tag.
	start int
	// entry is where its current entry starts, -1 before its first token;
	// keyed says that the entry's key was read.
	entry int
	keyed bool
}

type explicitKey struct{ column, from int }

// hiddenValue is the value of a sensitive key while it is read.
type hiddenValue struct {
	// depth is the number of open flow collections at the key, column the
	// key's column where it is zero.
	depth, column int
	// anchored says that an anchor hides the value, not its key.
	anchored bool
	// span is what was read of the value; from is -1 before its first
	// token.
	span
}

func (r *treeReader) read() {
	r.fresh = true
	if strings.HasPrefix(r.text, "\uFEFF") {
		r.pos, r.line = len("\uFEFF"), len("\uFEFF")
	}
	for r.skip() {
		r.token()
	}
	r.endValue()
}

// skip goes to the next token, over white space, line breaks and comments.
// It is called only between tokens, where a # starts a comment.
func (r *treeReader) skip() bool {
	for r.pos < len(r.text) {
		if n := lineBreak(r.text, r.pos); n > 0 {
			r.pos += n
			r.line, r.fresh = r.pos, true
			if len(r.flow) == 0 {
				r.node, r.props = -1, false
			}
			continue
		}
		switch r.text[r.pos] {
		case ' ', '\t':
			r.pos++
		case '#':
			for r.pos < len(r.text) && lineBreak(r.text, r.pos) == 0 {
				r.pos++
			}
		default:
			return true
		}
	}
	return false
}

// token reads one token.
func (r *treeReader) token() {
	start, column, first := r.pos, r.pos-r.line, r.fresh
	r.fresh = false
	c := r.text[start]
	if first && column == 0 && r.documentEnds(start) {
		// A document ends here, and with it all that was open.
		r.endValue()
		r.flow, r.indents, r.asked, r.node, r.props, r.dash = nil, nil, nil, -1, false, -1
		r.pos += 3
		return
	}
	if len(r.flow) == 0 {
		r.block(start, column, first, c)
		return
	}
	r.inFlow(start, c)
}

// block reads a token outside every flow collection.
func (r *treeReader) block(start, column int, first bool, c byte) {
	indicator := (c == '-' || c == '?' || c == ':') && r.blankAt(start+1)
	if v := r.value; first && v != nil && v.depth == 0 &&
		(column < v.column || column == v.column && (c != '-' || !indicator)) {
		r.endValue()
	}
	if first {
		for len(r.indents) > 0 && r.indents[len(r.indents)-1] > column {
			r.indents = r.indents[:len(r.indents)-1]
		}
		for len(r.asked) > 0 && r.asked[len(r.asked)-1].column > column {
			r.asked = r.asked[:len(r.asked)-1]
		}
	}
	if !indicator {
		r.content(start, c)
		return
	}
	r.pos++
	switch {
	case c == ':' && r.node >= 0:
		// The key stands before the colon, on this line.
		key := r.node
		r.endKey(key)
		r.open(key - r.line)
		r.node, r.props, r.dash = -1, false, -1
		r.startValue(r.text[key:start], max(0, key-r.line))
	case c == ':':
		if n := len(r.asked); n > 0 && r.asked[n-1].column == column {
			key := r.asked[n-1].from
			r.asked = r.asked[:n-1]
			r.dash = -1
			r.startValue(r.text[key:start], column)
		}
	default:
		r.touch(start, r.pos)
		r.open(column)
		r.node, r.props, r.dash = -1, false, column
		if c == '?' {
			r.dash = -1
			if n := len(r.asked); n > 0 && r.asked[n-1].column == column {
				r.asked = r.asked[:n-1]
			}
			r.asked = append(r.asked, explicitKey{column: column, from: r.pos})
		}
	}
}

// inFlow reads a token inside a flow collection.
func (r *treeReader) inFlow(start int, c byte) {
	f := &r.flow[len(r.flow)-1]
	switch {
	case c == ',':
		if v := r.value; v != nil && v.depth == len(r.flow) {
			r.endValue()
		}
		r.touch(start, start+1)
		f.entry, f.keyed = -1, false
		r.node, r.props = -1, false
		r.pos++
	case c == ']' || c == '}':
		if v := r.value; v != nil && v.depth == len(r.flow) {
			r.endValue()
		}
		r.node, r.props = f.start, false
		r.flow = r.flow[:len(r.flow)-1]
		r.pos++
		r.touch(start, r.pos)
	case c == ':' && !f.keyed && (f.entry >= 0 || r.blankAt(start+1)):
		f.keyed = true
		key := ""
		if f.entry >= 0 {
			key = r.text[f.entry:start]
			r.endKey(f.entry)
		}
		r.node, r.props = -1, false
		r.pos++
		if r.value == nil {
			r.startValue(key, 0)
		} else {
			r.touch(start, r.pos)
		}
	default:
		if f.entry < 0 {
			f.entry = start
		}
		if c == '?' && r.blankAt(start+1) {
			r.pos++
			r.touch(start, r.pos)
			return
		}
		r.content(start, c)
	}
}

// content reads an anchor, a tag, a scalar or the opening of a flow
// collection.
func (r *treeReader) content(start int, c byte) {
	if !r.props {
		r.node = start
	}
	r.props = false
	switch c {
	case '&', '!':
		verbatim := strings.HasPrefix(r.text[start:], "!<")
		ends := ""
		if len(r.flow) > 0 && !verbatim {
			ends = ",[]{}"
			// A tag may hold a comma. A hidden value goes on behind it;
			// elsewhere it is taken to end the entry, so that no key
			// behind it is missed.
			if c == '!' && r.value != nil {
				ends = "[]{}"
			}
		}
		for r.pos < len(r.text) && !r.blankAt(r.pos) {
			if strings.IndexByte(ends, r.text[r.pos]) >= 0 {
				break
			}
			r.pos++
			if verbatim && r.text[r.pos-1] == '>' {
				break
			}
		}
		r.props = true
		if name := r.text[start+1 : r.pos]; c == '&' && r.value == nil && (r.all || r.taken[name]) {
			r.startAnchored()
		}
	case '[', '{':
		r.flow = append(r.flow, flowFrame{start: r.node, entry: -1})
		r.pos++
	case '"', '\'':
		r.quoted(c)
	case '|', '>':
		if len(r.flow) > 0 || !r.blockScalar() {
			r.plain()
		}
	case '*':
		if r.value != nil {
			name := r.text[start+1:]
			for i := range len(name) {
				if r.blankAt(start+1+i) || strings.IndexByte(",[]{}", name[i]) >= 0 {
					name = name[:i]
					break
				}
			}
			r.taken[name] = true
		}
		r.plain()
	default:
		r.plain()
	}
	r.touch(start, r.pos)
}

// startAnchored starts to hide the value whose anchor was read: what the
// key or the list's dash before it holds.
func (r *treeReader) startAnchored() {
	column := r.indent()
	if column >= 0 && column == r.dash {
		// The list's next dash ends its item.
		column++
	}
	r.value = &hiddenValue{depth: len(r.flow), column: column, anchored: true, span: span{from: -1}}
}

// endKey ends a value an anchor hides where it turns out to be the key
// that starts at from: the anchor names the key's text alone.
func (r *treeReader) endKey(from int) {
	if v := r.value; v != nil && v.anchored && v.from == from {
		r.endValue()
	}
}

// quoted reads a quoted scalar to its closing quote, over line breaks.
func (r *treeReader) quoted(quote byte) {
	for r.pos++; r.pos < len(r.text); r.pos++ {
		switch c := r.text[r.pos]; {
		case c == '\\' && quote == '"':
			r.pos++
		case c == quote && quote == '\'' && strings.HasPrefix(r.text[r.pos+1:], "'"):
			r.pos++
		case c == quote:
			r.pos++
			r.newLine()
			return
		}
	}
	r.pos = len(r.text)
}

// newLine sets where the line of pos starts, after a token that may have
// gone over a line break. What spans lines is no key outside a flow
// collection.
func (r *treeReader) newLine() {
	for i := r.pos - 1; i >= r.line; i-- {
		if n := lineBreak(r.text, i); n > 0 && i+n <= r.pos {
			r.line = i + n
			if len(r.flow) == 0 {
				r.node = -1
			}
			return
		}
	}
}

// plain reads a plain scalar, with the lines it goes on to.
func (r *treeReader) plain() {
	flow := len(r.flow) > 0
	r.pos++
	for {
		for r.pos < len(r.text) && lineBreak(r.text, r.pos) == 0 {
			c := r.text[r.pos]
			if c == '#' && r.pos > 0 && (r.text[r.pos-1] == ' ' || r.text[r.pos-1] == '\t') {
				return
			}
			if flow && strings.IndexByte(",[]{}", c) >= 0 {
				return
			}
			if c == ':' && (r.blankAt(r.pos+1) || flow && strings.IndexByte(",[]{}", r.text[r.pos+1]) >= 0) {
				return
			}
			r.pos++
		}
		// The scalar goes on where the next line that is not blank is
		// indented deeper than the block collection it stands in; inside a
		// flow collection always. A comment ends it.
		next, line := r.pos, r.line
		for next < len(r.text) {
			if n := lineBreak(r.text, next); n > 0 {
				next += n
				line = next
			} else if r.text[next] == ' ' || r.text[next] == '\t' {
				next++
			} else {
				break
			}
		}
		if next >= len(r.text) || r.text[next] == '#' || next == line && r.documentEnds(line) || !flow && next-line <= r.indent() {
			return
		}
		if flow {
			if c := r.text[next]; strings.IndexByte(",[]{}", c) >= 0 || c == ':' && r.blankAt(next+1) {
				return
			}
		} else {
			r.node = -1
		}
		r.pos, r.line = next, line
	}
}

// blockScalar reads a literal or folded scalar with its lines, and says
// whether one starts at pos.
func (r *treeReader) blockScalar() bool {
	i, given := r.pos+1, 0
	for ; i < len(r.text) && strings.IndexByte("+-123456789", r.text[i]) >= 0; i++ {
		if r.text[i] > '0' {
			given = int(r.text[i] - '0')
		}
	}
	if !r.blankAt(i) {
		return false
	}
	least := max(1, r.indent()+1)
	deep := 0
	if given > 0 {
		deep = least + given - 1
	}
	for i < len(r.text) && lineBreak(r.text, i) == 0 {
		i++
	}
	r.pos = i
	for i < len(r.text) {
		line := i + lineBreak(r.text, i)
		i = line
		for i < len(r.text) && r.text[i] == ' ' {
			i++
		}
		if i >= len(r.text) {
			break
		}
		if lineBreak(r.text, i) > 0 {
			continue
		}
		if deep == 0 {
			deep = max(least, i-line)
		}
		if i-line < deep {
			break
		}
		for i < len(r.text) && lineBreak(r.text, i) == 0 {
			i++
		}
		r.pos, r.line = i, line
	}
	r.node = -1
	return true
}

// startValue starts to hide what follows, where key is sensitive and
// nothing around it is hidden already.
func (r *treeReader) startValue(key string, column int) {
	if r.value != nil || !keyHidden(key, r.secret) {
		return
	}
	r.value = &hiddenValue{depth: len(r.flow), column: column, span: span{from: -1}}
}

// touch counts what was read to the hidden value, if there is one.
func (r *treeReader) touch(from, to int) {
	if r.value == nil {
		return
	}
	if r.value.from < 0 {
		r.value.from = from
	}
	r.value.to = to
}

// endValue ends the hidden value. A reference to a secret is none, and an
// environment variable's default is hidden by the line it stands on.
func (r *treeReader) endValue() {
	v := r.value
	r.value = nil
	if v == nil || v.from < 0 {
		return
	}
	value := r.text[v.from:v.to]
	if secretRef.MatchString(value) || v.depth == 0 && !strings.ContainsAny(value, "\r\n") && envRef.MatchString(value) {
		return
	}
	r.found = append(r.found, v.span)
}

// open notes a block collection at column.
func (r *treeReader) open(column int) {
	if r.indent() < column {
		r.indents = append(r.indents, column)
	}
}

// indent is the column of the innermost open block collection, -1 for
// none.
func (r *treeReader) indent() int {
	if len(r.indents) == 0 {
		return -1
	}
	return r.indents[len(r.indents)-1]
}

// documentEnds says whether the line that starts at i is a document marker.
func (r *treeReader) documentEnds(i int) bool {
	return (strings.HasPrefix(r.text[i:], "---") || strings.HasPrefix(r.text[i:], "...")) && r.blankAt(i+3)
}

// blankAt says whether white space, a line break or the end is at i.
func (r *treeReader) blankAt(i int) bool {
	return i >= len(r.text) || r.text[i] == ' ' || r.text[i] == '\t' || lineBreak(r.text, i) > 0
}

// lineBreak returns the length of the line break at i, 0 for none. YAML
// 1.1, which Home Assistant's loader reads, breaks a line at NEL, LS and
// PS too.
func lineBreak(s string, i int) int {
	switch s[i] {
	case '\n':
		return 1
	case '\r':
		if strings.HasPrefix(s[i+1:], "\n") {
			return 2
		}
		return 1
	case 0xC2:
		if strings.HasPrefix(s[i:], "\u0085") {
			return 2
		}
	case 0xE2:
		if strings.HasPrefix(s[i:], "\u2028") || strings.HasPrefix(s[i:], "\u2029") {
			return 3
		}
	}
	return 0
}

// keyHidden says whether the value under a key, as it is written, is
// hidden: a sensitive key, one secret holds, an alias, whose key stands
// elsewhere, and a key too long to be looked at.
func keyHidden(raw string, secret func(string) bool) bool {
	if len(raw) > maxKeyText {
		return true
	}
	key := strings.TrimSpace(raw)
	for {
		if rest, ok := strings.CutPrefix(key, "?"); ok && strings.TrimLeft(rest, " \t\r\n") != rest {
			key = strings.TrimSpace(rest)
			continue
		}
		if key != "" && (key[0] == '&' || key[0] == '!') {
			if i := strings.IndexAny(key, " \t\r\n"); i > 0 {
				key = strings.TrimSpace(key[i:])
				continue
			}
		}
		break
	}
	if strings.HasPrefix(key, "*") {
		return true
	}
	if strings.HasPrefix(key, `"`) {
		key = unescape(key)
	}
	return hidden(unquote(key), secret) || fileSensitive(raw)
}

// unescape resolves the escapes of a double-quoted scalar that stand for a
// character by its number; of every other escape the backslash goes.
func unescape(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 == len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		digits := map[byte]int{'x': 2, 'u': 4, 'U': 8}[s[i]]
		if digits > 0 && i+digits < len(s) {
			if n, err := strconv.ParseUint(s[i+1:i+1+digits], 16, 32); err == nil && n <= utf8.MaxRune {
				b.WriteRune(rune(n))
				i += digits
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
