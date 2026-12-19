// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package repoguard_test

import (
	"regexp"
	"strings"
	"testing"
)

// granting are the keys of an App's configuration that give its container
// more than Docker's default, or a wider way into Home Assistant: the
// host's namespaces, devices, kernel modules, capabilities beyond the
// default set, the profile switched off, Docker's or the auth API, and
// a Supervisor role above default (supervisor/apps/validate.py:509-548
// and :578 @6ebc26e). ha-airlock needs none; its one way out of the container is
// the Supervisor's API under the default role, and Core's.
var granting = []string{
	"host_network", "host_pid", "host_ipc", "host_uts", "host_dbus",
	"devices", "udev", "privileged", "apparmor", "full_access",
	"audio", "video", "gpio", "usb", "uart", "devicetree", "kernel_modules",
	"realtime", "stdin", "docker_api", "auth_api", "hassio_role", "journald",
}

var topLevelKey = regexp.MustCompile(`^([a-z_]+):`)

// TestTheAppAsksTheSupervisorForNoPrivilege holds config.yaml to what the
// App needs: none of the keys that widen its container or its role
// stands there, so each is at the Supervisor's default (ADR 0038). The
// App's maps are held read-only by
// TestTheAppMapsHomeAssistantsConfigurationReadOnly.
func TestTheAppAsksTheSupervisorForNoPrivilege(t *testing.T) {
	t.Parallel()
	for line := range strings.Lines(readRepoFile(t, "config.yaml")) {
		m := topLevelKey.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		for _, key := range granting {
			if m[1] == key {
				t.Errorf("config.yaml sets %q: %s", key, strings.TrimSpace(line))
			}
		}
	}
}
