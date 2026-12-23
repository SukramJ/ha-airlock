// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package lineage_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/lineage"
)

// A start that set an unreadable record aside and was killed before it
// wrote the next leaves only the file set aside: the record begun then is
// lost since now, not empty from the first. The control: neither file.
func TestALineageSetAsideWithoutASuccessorIsBegunAsLost(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	for name, aside := range map[string]bool{"set aside": true, "first start": false} {
		path := filepath.Join(t.TempDir(), "entity-lineage.json")
		if aside {
			if err := os.WriteFile(path+".unreadable", []byte("{"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		l, reason, err := lineage.Open(path, now, nil, time.Time{})
		if err != nil || reason == "" {
			t.Fatalf("%s: reason %q, %v", name, reason, err)
		}
		if lost := l.Cut("sensor.any").Lost; lost.Equal(now) != aside || lost.IsZero() == aside {
			t.Errorf("%s: lost %v", name, lost)
		}
	}
}
