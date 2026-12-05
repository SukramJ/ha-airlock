//go:build unix && !solaris && !aix

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// lockFile takes an exclusive flock on file without waiting. The lock
// belongs to the open file, not to the process: a second open of the same
// path, also in this process, is refused, and the kernel releases the lock
// when the file is closed or its process ends, also by a kill. Another
// holder is ErrInUse; any other failure, a filesystem that does not take
// flock among them, is returned as it is, and Open refuses the log.
func lockFile(file *os.File) error {
	conn, err := file.SyscallConn()
	if err != nil {
		return fmt.Errorf("reach the descriptor: %w", err)
	}
	var lockErr error
	if err := conn.Control(func(fd uintptr) {
		for {
			lockErr = syscall.Flock(int(fd), syscall.LOCK_EX|syscall.LOCK_NB)
			if !errors.Is(lockErr, syscall.EINTR) {
				return
			}
		}
	}); err != nil {
		return fmt.Errorf("reach the descriptor: %w", err)
	}
	if errors.Is(lockErr, syscall.EWOULDBLOCK) {
		return ErrInUse
	}
	return lockErr
}
