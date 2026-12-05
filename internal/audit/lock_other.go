//go:build !unix || solaris || aix

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit

import (
	"errors"
	"fmt"
	"os"
)

// lockFile cannot lock on this platform, so Open refuses every log here:
// no process appends to a log without holding it alone.
func lockFile(*os.File) error {
	return fmt.Errorf("no file lock on this platform: %w", errors.ErrUnsupported)
}
