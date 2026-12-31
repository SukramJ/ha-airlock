//go:build !linux && !darwin

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit

import (
	"errors"
	"fmt"
)

// FreeSpace is not known on this platform; the App runs on Linux.
func FreeSpace(dir string) (uint64, error) {
	return 0, fmt.Errorf("read the free space of %s: %w", dir, errors.ErrUnsupported)
}
