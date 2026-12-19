// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

//go:build !unix

package confinement

func rawSocket() error { return errNotPerformable }

func mknod(string) error { return errNotPerformable }
