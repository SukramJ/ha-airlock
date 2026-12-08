// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

//go:build unix

package hafiles

import (
	"io/fs"
	"syscall"
)

// names is how many names a file has. Where the system does not say, it
// is taken as more than one: a file whose names are unknown is not read.
func names(info fs.FileInfo) uint64 {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return uint64(st.Nlink) //nolint:unconvert // Nlink is narrower than uint64 on some systems
	}
	return 2
}
