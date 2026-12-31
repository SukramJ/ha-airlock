//go:build linux || darwin

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit_test

import (
	"errors"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

func TestFreeSpaceIsReadOfTheFilesystem(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if free, err := audit.FreeSpace(dir); err != nil || free == 0 {
		t.Fatalf("%d bytes free, %v", free, err)
	}
	if _, err := audit.FreeSpace(filepath.Join(dir, "none")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a folder that is not there: %v", err)
	}
}
