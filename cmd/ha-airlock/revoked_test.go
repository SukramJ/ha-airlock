// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

// A client revoked on the page stays revoked over a start whose grants
// file still holds it, as a write that failed leaves it: the page lists
// none. The control: the same start without the revocation lists it.
func TestServedRevocationHoldsThoughTheGrantsFileWasNotWritten(t *testing.T) {
	t.Parallel()
	for name, revoked := range map[string]bool{"revoked": true, "not revoked": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.authorize(t, "local")
			path := filepath.Join(r.dataDir, "grants.json")
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var listed struct {
				Clients []shownClient `json:"clients"`
			}
			r.listed(t, "/api/v1/clients", &listed)
			if revoked {
				if got := r.revoke(t, listed.Clients[0].Grant); got.status != http.StatusOK {
					t.Fatalf("revoke: status %d: %s", got.status, got.body)
				}
			}
			r.stop()
			if err := os.WriteFile(path, before, 0o600); err != nil {
				t.Fatal(err)
			}
			next := launch(t, launchSpec{home: r.home, dataDir: r.dataDir, options: `{"public_url":"` + publicURL + `"}`})
			listed.Clients = nil
			next.listed(t, "/api/v1/clients", &listed)
			if (len(listed.Clients) == 0) != revoked {
				t.Fatalf("the page lists %+v", listed.Clients)
			}
		})
	}
}
