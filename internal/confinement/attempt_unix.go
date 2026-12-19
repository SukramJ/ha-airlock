// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

//go:build unix

package confinement

import (
	"os"
	"syscall"
)

// rawSocket opens and closes a raw ICMP socket: it needs CAP_NET_RAW.
func rawSocket() error {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_RAW, syscall.IPPROTO_ICMP)
	if err != nil {
		return os.NewSyscallError("socket", err)
	}
	return syscall.Close(fd)
}

// mknod makes and removes the character device 1:3 (null): it needs
// CAP_MKNOD.
func mknod(name string) error {
	if err := syscall.Mknod(name, syscall.S_IFCHR|0o600, 1<<8|3); err != nil {
		return os.NewSyscallError("mknod", err)
	}
	return os.Remove(name)
}
