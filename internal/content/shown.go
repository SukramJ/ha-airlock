// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// zeroWidthJoiner joins the parts of an emoji, emojiStyle asks for a
// character's emoji form, and keycap encloses a digit.
const (
	zeroWidthJoiner = '\u200d'
	emojiStyle      = '\ufe0f'
	keycap          = '\u20e3'
)

// Visible reports whether r is seen where it is shown, and leaves the text
// around it as it is. A control or format character, a separator of lines,
// a character Unicode has not assigned, one it lets a renderer leave out
// and the empty Braille cell are not.
func Visible(r rune) bool {
	return unicode.IsGraphic(r) && r != '\u2800' && r != unicode.ReplacementChar &&
		!unicode.In(r, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

// SeenAt reports whether the character that begins at byte i of text is seen
// there: it is Visible, or one of the two an emoji is written with where one
// is, once, so that no run of them carries what nobody sees.
func SeenAt(text string, i int) bool {
	r, size := utf8.DecodeRuneInString(text[i:])
	last := func(end int) (rune, int) {
		before, n := utf8.DecodeLastRuneInString(text[:end])
		return before, end - n
	}
	next, _ := utf8.DecodeRuneInString(text[i+size:])
	before, at := last(i)
	switch r {
	case emojiStyle:
		if strings.ContainsRune("0123456789#*", before) {
			return next == keycap
		}
		return before > unicode.MaxASCII && Visible(before) && unicode.In(before, unicode.So, unicode.Sk, unicode.Sm, unicode.Po)
	case zeroWidthJoiner:
		if before == emojiStyle {
			before, _ = last(at)
		}
		return Visible(before) && unicode.In(before, unicode.So, unicode.Sk) && Visible(next) && unicode.Is(unicode.So, next)
	default:
		return Visible(r)
	}
}

// seenWhole reports whether the owner who reads s sees all it holds: every
// character is seen where it stands, or is a line break.
func seenWhole(s string) bool {
	for i, r := range s {
		if r != '\n' && !SeenAt(s, i) {
			return false
		}
	}
	return true
}
