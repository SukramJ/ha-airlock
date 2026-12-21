// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package repoguard_test

import (
	"regexp"
	"slices"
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
	"tmpfs", "services", "environment",
}

// known are the keys config.yaml may set: each is read and judged here,
// as none of granting is among them. A key beside them, quoted or not,
// fails until it is added with a reason (ADR 0038). backup grants
// nothing: it says only whether the Supervisor stops the App while it
// copies the data folder (supervisor/apps/validate.py:551-554 @f5fedf8;
// ADR 0046, held by TestTheAppIsBackedUpStopped).
var known = []string{
	"name", "version", "homeassistant", "slug", "description", "url", "arch",
	"hassio_api", "homeassistant_api", "init", "ingress", "ingress_port",
	"panel_title", "panel_icon", "map", "ports", "ports_description",
	"options", "schema", "image", "backup",
}

// topLevelKey matches a plain key at the start of a line, the one
// spelling config.yaml uses.
var topLevelKey = regexp.MustCompile(`^([a-z_]+):( |\n|$)`)

// TestTheAppAsksTheSupervisorForNoPrivilege holds config.yaml to what the
// App needs: none of the keys that widen its container or its role
// stands there, so each is at the Supervisor's default, and no key it does
// not know stands there either (ADR 0038). The
// App's maps are held read-only by
// TestTheAppMapsHomeAssistantsConfigurationReadOnly.
func TestTheAppAsksTheSupervisorForNoPrivilege(t *testing.T) {
	t.Parallel()
	for line := range strings.Lines(readRepoFile(t, "addon/config.yaml")) {
		if line == "\n" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, " ") {
			continue
		}
		m := topLevelKey.FindStringSubmatch(line)
		if m == nil {
			// An anchor, a tag, an explicit key or a quoted one: YAML spells
			// a key in more ways than this guard reads, so it reads only the
			// plain one.
			t.Errorf("config.yaml holds a top-level line this guard does not read: %s", strings.TrimSpace(line))
			continue
		}
		switch {
		case slices.Contains(granting, m[1]):
			t.Errorf("config.yaml sets %q: %s", m[1], strings.TrimSpace(line))
		case !slices.Contains(known, m[1]):
			t.Errorf("config.yaml sets %q, a key this guard does not know: %s", m[1], strings.TrimSpace(line))
		}
	}
}
