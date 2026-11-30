// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"net/http"

	"github.com/SukramJ/ha-airlock/internal/phrase"
)

// pageLanguage chooses the page's language from the browser's
// Accept-Language header (phrase.Match). Core's Ingress forwards the
// header to the Supervisor
// (core/homeassistant/components/hassio/ingress.py:28-37, :263-267 at
// 78677c03648), and the Supervisor's Ingress to the App
// (supervisor/supervisor/api/ingress.py:47-58, :400-409 at 9fd4135).
//
// A language the administrator chose comes before the header (language).
func pageLanguage(r *http.Request) string {
	return string(phrase.Match(r.Header.Get("Accept-Language")))
}
