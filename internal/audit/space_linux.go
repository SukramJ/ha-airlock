// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit

import (
	"fmt"
	"syscall"
)

// FreeSpace is how many bytes this process can still write on the
// filesystem that holds dir.
func FreeSpace(dir string) (uint64, error) {
	var fs syscall.Statfs_t
	if err := syscall.Statfs(dir, &fs); err != nil {
		return 0, fmt.Errorf("read the free space of %s: %w", dir, err)
	}
	// Blocks are counted in fragments where the filesystem names their
	// size, as statvfs(3) reads it.
	unit := fs.Frsize
	if unit <= 0 {
		unit = fs.Bsize
	}
	return fs.Bavail * uint64(max(unit, 0)), nil
}
