// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package rulestore_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// A temp file a killed write left beside the store is removed when the
// store opens; a file that only shares its prefix is the owner's and kept.
func TestALeftoverTempFileIsRemovedAtOpen(t *testing.T) {
	t.Parallel()
	p := newPlace(t)
	path := p.rules
	leftover := filepath.Join(filepath.Dir(path), ".rules-123")
	kept := filepath.Join(filepath.Dir(path), ".rules-backup")
	for _, p := range []string{leftover, kept} {
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	p.open(t)

	if _, err := os.Stat(leftover); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the leftover temp file is still there: %v", err)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Errorf("the owner's file beside the store is gone: %v", err)
	}
}
