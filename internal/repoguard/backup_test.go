// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package repoguard_test

import (
	"strings"
	"testing"
)

// ADR 0046: the App is backed up stopped. A hot backup copies the data
// folder file by file while the server writes it, taking each file's
// length at its stat (securetar 2026.10.0 __init__.py:1889-1891 through
// tarfile's add), so the copy can hold a line of the audit log cut in
// the middle, which refuses the restored App's start. With backup: cold
// the Supervisor stops the App before the copy and starts it after
// (supervisor/apps/app.py:1790-1792, :1810-1812 @f5fedf8); backup_pre
// and backup_post, which cold ignores (apps/app.py:1790-1795,
// :1810-1812), and backup_exclude, which gives no consistent copy, are
// not set.
func TestTheAppIsBackedUpStopped(t *testing.T) {
	t.Parallel()
	cold := 0
	for line := range strings.Lines(readRepoFile(t, "addon/config.yaml")) {
		line = strings.TrimRight(line, "\n")
		key, value, _ := strings.Cut(line, ":")
		switch key {
		case "backup":
			if strings.TrimSpace(value) != "cold" {
				t.Errorf("config.yaml sets %q; want backup: cold", line)
			}
			cold++
		case "backup_pre", "backup_post", "backup_exclude":
			t.Errorf("config.yaml sets %q; a cold backup takes none", line)
		}
	}
	if cold != 1 {
		t.Errorf("config.yaml sets backup %d times; want backup: cold once", cold)
	}
}
