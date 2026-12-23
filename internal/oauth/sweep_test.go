// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package oauth_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/oauth"
)

// A temp file a killed write left beside the grants, a copy of them, is
// removed when the store opens; a file that only shares its prefix is the
// owner's and kept.
func TestALeftoverTempFileIsRemovedAtOpen(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "grants.json")
	leftover := filepath.Join(filepath.Dir(path), ".grants-123")
	kept := filepath.Join(filepath.Dir(path), ".grants-backup")
	for _, p := range []string{leftover, kept} {
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := oauth.Open(context.Background(), path, failingLog{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(leftover); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the leftover temp file is still there: %v", err)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Errorf("the owner's file beside the store is gone: %v", err)
	}
}
