// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"strconv"
	"strings"
)

// Languages the page speaks. The first is the fallback.
var languages = []string{"en", "de"}

// pageLanguage chooses the page's language from the browser's
// Accept-Language header: the supported language with the highest weight,
// matched on the primary subtag, the earlier one on a tie; English when
// none matches. Core's Ingress forwards the header to the Supervisor
// (core/homeassistant/components/hassio/ingress.py:28-37, :263-267 at
// 78677c03648), and the Supervisor's Ingress to the App
// (supervisor/supervisor/api/ingress.py:47-58, :400-409 at 9fd4135). The
// answer is always one of languages, never a part of the header, so
// nothing the browser sends is written into the page.
//
// A setting the administrator stores comes before the header; it is not
// built yet.
func pageLanguage(acceptLanguage string) string {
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
			if strings.EqualFold(primary, l) && q > bestQ {
				best, bestQ = l, q
			}
		}
	}
	return best
}
