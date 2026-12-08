// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

//go:build !unix

package hafiles

import "io/fs"

// names is how many names a file has. The App runs on Linux; elsewhere the
// count is not read, and a file whose names are unknown is not read.
func names(fs.FileInfo) uint64 { return 2 }
