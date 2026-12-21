// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package repoguard_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/snapshot"
)

// entrypoint is the image's binary, the one path a hook may run.
var entrypoint = regexp.MustCompile(`(?m)^ENTRYPOINT \["([^"]+)"\]$`)

// ADR 0047: the App is backed up running, through a snapshot. The
// Supervisor runs backup_pre in the running container before it copies
// the data folder and backup_post after it (supervisor/apps/app.py:1787-1795,
// :1814-1815 @e56442f); the hooks run the image's own binary, which writes
// and removes backup-snapshot/. backup_exclude applies to every backup, a
// stopped App's too (:1827-1832), so it names only the marker the server
// writes: excluding a live file would back a stopped App up without it.
func TestTheAppIsBackedUpRunningThroughItsSnapshot(t *testing.T) {
	t.Parallel()
	m := entrypoint.FindStringSubmatch(readRepoFile(t, "Dockerfile"))
	if m == nil {
		t.Fatal("Dockerfile has no ENTRYPOINT in exec form")
	}
	binary := m[1]
	want := map[string]string{
		"backup":      "hot",
		"backup_pre":  binary + " backup snapshot",
		"backup_post": binary + " backup snapshot --remove",
	}
	seen := map[string]int{}
	var exclude []string
	inExclude := false
	for line := range strings.Lines(readRepoFile(t, "addon/config.yaml")) {
		line = strings.TrimRight(line, "\n")
		if inExclude {
			if item, ok := strings.CutPrefix(line, "  - "); ok {
				exclude = append(exclude, strings.TrimSpace(item))
				continue
			}
			inExclude = false
		}
		key, value, _ := strings.Cut(line, ":")
		value = strings.TrimSpace(value)
		switch key {
		case "backup", "backup_pre", "backup_post":
			seen[key]++
			if value != want[key] {
				t.Errorf("config.yaml sets %q; want %s: %s", line, key, want[key])
			}
		case "backup_exclude":
			seen[key]++
			if value != "" {
				t.Errorf("config.yaml sets %q; this guard reads backup_exclude as a block list", line)
			}
			inExclude = true
		}
	}
	for _, key := range []string{"backup", "backup_pre", "backup_post", "backup_exclude"} {
		if seen[key] != 1 {
			t.Errorf("config.yaml sets %s %d times; want it once", key, seen[key])
		}
	}
	if !slices.Equal(exclude, []string{snapshot.Marker}) {
		t.Errorf("config.yaml excludes %q from a backup; want only the marker %q", exclude, snapshot.Marker)
	}
}
