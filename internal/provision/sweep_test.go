// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package provision_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

// A temp file a killed write left beside the credential holds the refresh
// token; it is removed when Ensure starts, and a file that only shares its
// prefix is the owner's and kept.
func TestALeftoverTempFileIsRemovedAtOpen(t *testing.T) {
	t.Parallel()
	s := newSetup(t, provisiontest.NewHome(t))
	dir := filepath.Dir(s.cfg.CredentialPath)
	leftover, kept := filepath.Join(dir, ".credential-123"), filepath.Join(dir, ".credential-backup")
	for _, p := range []string{leftover, kept} {
		if err := os.WriteFile(p, []byte(`{"refresh_token":"x"}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := ensure(t, s.cfg); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	if _, err := os.Stat(leftover); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the leftover temp file is still there: %v", err)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Errorf("the owner's file beside the credential is gone: %v", err)
	}
}
