// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package dashmodes

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func yamlOf(t *testing.T, m *Modes) ([]string, bool) {
	t.Helper()
	set, read := m.YAML()
	return slices.Sorted(maps.Keys(set)), read
}

// A record read from the file is refused until this process learned a
// reading: it may miss a Core run ha-airlock did not see start. A reading
// that is not fresh adds; a fresh one replaces; what was learned outlives
// a reopen.
func TestTheRecordAddsUntilAFreshReadingAndOutlivesAReopen(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "dashboard-modes.json")
	m, reason, err := Open(path)
	if err != nil || reason != "no record was kept" {
		t.Fatalf("Open: %q, %v", reason, err)
	}
	if got, read := yamlOf(t, m); read || len(got) != 0 {
		t.Fatalf("before a reading: %v, read %t", got, read)
	}
	at := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	if _, changed, err := m.Learn([]string{"yaml-dash"}, false, at); err != nil || !changed {
		t.Fatalf("Learn: %t, %v", changed, err)
	}
	if _, changed, err := m.Learn([]string{"other-yaml"}, false, at); err != nil || !changed {
		t.Fatalf("Learn: %t, %v", changed, err)
	}
	if got, read := yamlOf(t, m); !read || !slices.Equal(got, []string{"other-yaml", "yaml-dash"}) {
		t.Errorf("after two readings that are not fresh: %v, read %t", got, read)
	}

	again, reason, err := Open(path)
	if err != nil || reason != "" {
		t.Fatalf("reopen: %q, %v", reason, err)
	}
	if got, read := yamlOf(t, again); read || !slices.Equal(got, []string{"other-yaml", "yaml-dash"}) {
		t.Errorf("reopened: %v, read %t", got, read)
	}
	if _, _, err := again.Learn(nil, false, at); err != nil {
		t.Fatal(err)
	}
	if got, read := yamlOf(t, again); !read || len(got) != 2 {
		t.Errorf("an empty reading that is not fresh took paths out: %v, read %t", got, read)
	}
	if _, changed, err := again.Learn([]string{"yaml-dash"}, true, at); err != nil || !changed {
		t.Fatalf("fresh Learn: %t, %v", changed, err)
	}
	if got, _ := yamlOf(t, again); !slices.Equal(got, []string{"yaml-dash"}) {
		t.Errorf("after a fresh reading: %v", got)
	}
}

// A record that cannot be read is kept aside and an empty one begun.
func TestAnUnreadableRecordIsSetAside(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "dashboard-modes.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	m, reason, err := Open(path)
	if err != nil || reason == "" {
		t.Fatalf("Open: %q, %v", reason, err)
	}
	if got, _ := yamlOf(t, m); len(got) != 0 {
		t.Errorf("begun with %v", got)
	}
	if _, err := os.Stat(path + ".unreadable"); err != nil {
		t.Errorf("not set aside: %v", err)
	}
}
