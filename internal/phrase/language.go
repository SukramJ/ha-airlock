// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package phrase

import (
	"slices"
	"strconv"
	"strings"
)

// Languages returns the languages the server speaks, English first: it is
// the fallback.
func Languages() []Language { return []Language{English, German} }

// Supported reports whether the server speaks l.
func (l Language) Supported() bool { return slices.Contains(Languages(), l) }

// Match chooses a language from an Accept-Language header: the supported
// language with the highest weight, matched on the primary subtag, the
// earlier one on a tie; English when none matches. The answer is always
// one of Languages, never a part of the header, so nothing the browser
// sends is written into a page.
func Match(acceptLanguage string) Language {
	languages := Languages()
	best, bestQ := languages[0], 0.0
	for _, part := range strings.Split(acceptLanguage, ",") {
		tag, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		q := 1.0
		for _, p := range strings.Split(params, ";") {
			name, value, ok := strings.Cut(strings.TrimSpace(p), "=")
			if !ok || !strings.EqualFold(strings.TrimSpace(name), "q") {
				continue
			}
			v, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
			if err != nil || v < 0 || v > 1 {
				v = 0
			}
			q = v
		}
		primary, _, _ := strings.Cut(strings.TrimSpace(tag), "-")
		for _, l := range languages {
			if strings.EqualFold(primary, string(l)) && q > bestQ {
				best, bestQ = l, q
			}
		}
	}
	return best
}
