// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package confinement tells what the kernel confines this process to,
// and tries what a confined process must not do (ADR 0038).
//
// The Supervisor starts every App without seccomp and with Docker's
// default capabilities (supervisor/docker/interface.py:203-207,
// docker/app.py:392-424 @6ebc26e); the App's AppArmor profile is then the
// only confinement below the container's namespaces, and it holds only
// where the host loads it (docker/app.py:331-344). The server therefore
// reads its own label at start and says so on its page, rather than
// assuming the profile it ships is the one in force.
package confinement

import (
	"os"
	"strings"
)

// Files are where the kernel tells a process its AppArmor label: the
// interface of AppArmor's own (Linux 5.1 and later), then the shared one
// older kernels give the single loaded security module.
var Files = []string{"/proc/self/attr/apparmor/current", "/proc/self/attr/current"}

// State is the process's confinement as the kernel states it.
type State struct {
	// Label is the kernel's text, such as "ha_airlock (enforce)" or
	// "unconfined"; empty when no file could be read.
	Label string `json:"label"`
	// Enforced says the label names a profile in enforce mode: the one
	// state in which the profile's denials take effect.
	Enforced bool `json:"enforced"`
}

// Read returns the label of the first of files that can be read. A
// process that can read none, as off Linux or without AppArmor, has an
// empty label and is not enforced: the page then warns, which is the
// side to err on.
func Read(files []string) State {
	for _, name := range files {
		data, err := os.ReadFile(name) //nolint:gosec // a fixed kernel interface, or a test's file
		if err != nil {
			continue
		}
		label := strings.TrimSpace(strings.TrimRight(string(data), "\x00"))
		if label == "" {
			continue
		}
		return State{Label: label, Enforced: strings.HasSuffix(label, " (enforce)")}
	}
	return State{}
}
