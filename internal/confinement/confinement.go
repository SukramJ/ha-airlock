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
	// Enforced says the label names the App's own profile in enforce
	// mode: the one state in which its denials take effect. Another
	// profile in enforce mode is not it: where the host refuses the App's
	// profile at an update, the Supervisor drops it and starts the App
	// again under Docker's default (supervisor/host/apparmor.py:111-125,
	// apps/app.py:1401-1409, apps/model.py:467-473, docker/app.py:331-344
	// @6ebc26e), "docker-default (enforce)", which holds none of its
	// limits. At an install the same refusal fails the install
	// (apps/app.py:1227-1236).
	Enforced bool `json:"enforced"`
}

// Read returns the label of the first of files that can be read, and
// whether it is profile, the App's own, in enforce mode. The Supervisor
// names the App's profile after its slug (utils/apparmor.py:57-85
// @6ebc26e; measured: label "<slug> (enforce)"). A process that can read
// no label, as off Linux or without AppArmor, or that does not know its
// profile's name, is not enforced: the page then warns, which is the side
// to err on.
func Read(files []string, profile string) State {
	for _, name := range files {
		data, err := os.ReadFile(name) //nolint:gosec // a fixed kernel interface, or a test's file
		if err != nil {
			continue
		}
		label := strings.TrimSpace(strings.TrimRight(string(data), "\x00"))
		if label == "" {
			continue
		}
		return State{Label: label, Enforced: profile != "" && label == profile+" (enforce)"}
	}
	return State{}
}

// StatusFile is where the kernel states a process's capabilities.
const StatusFile = "/proc/self/status"

// Effective returns the process's effective capability set as the kernel
// states it, in hex ("CapEff"), or "" where it cannot be read. It tells a
// denial the profile made from one the container's set made: a
// capability missing here was never the profile's to deny.
func Effective(statusFile string) string {
	data, err := os.ReadFile(statusFile) //nolint:gosec // a fixed kernel interface, or a test's file
	if err != nil {
		return ""
	}
	for line := range strings.Lines(string(data)) {
		if value, ok := strings.CutPrefix(line, "CapEff:"); ok {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
