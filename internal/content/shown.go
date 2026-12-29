// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content

import (
	"strings"
	"unicode"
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

// seenWhole reports whether the owner who reads s sees all it holds: every
// character Visible or a line break, and the two an emoji is written with
// only where one is, once, so that no run of them carries what nobody sees.
func seenWhole(s string) bool {
	text := []rune(s)
	at := func(i int) rune {
		if i < 0 || i >= len(text) {
			return 0
		}
		return text[i]
	}
	symbol := func(r rune) bool { return Visible(r) && unicode.In(r, unicode.So, unicode.Sk, unicode.Sm, unicode.Po) }
	for i, r := range text {
		switch r {
		case '\n':
		case emojiStyle:
			digit := strings.ContainsRune("0123456789#*", at(i-1)) && at(i+1) == keycap
			if !digit && (at(i-1) < unicode.MaxASCII || !symbol(at(i-1))) {
				return false
			}
		case zeroWidthJoiner:
			before := at(i - 1)
			if before == emojiStyle {
				before = at(i - 2)
			}
			if !unicode.In(before, unicode.So, unicode.Sk) || !unicode.Is(unicode.So, at(i+1)) {
				return false
			}
		default:
			if !Visible(r) {
				return false
			}
		}
	}
	return true
}
