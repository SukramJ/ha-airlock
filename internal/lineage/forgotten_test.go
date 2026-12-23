// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package lineage

import (
	"path/filepath"
	"testing"
	"time"
)

// The restore an id is cut at is the last one before it was first
// observed, not a later one its record came through: with a second
// restore, the first still stands for it.
func TestAnIDIsCutAtTheRestoreBeforeItsFirstObservation(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "entity-lineage.json")
	l, _, err := Open(path, t0, nil, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	l.f.Entries["sensor.before"] = Entry{FirstObserved: t0}
	l.f.Entries["sensor.between"] = Entry{FirstObserved: t2}
	if err := l.save(); err != nil {
		t.Fatal(err)
	}
	if l, _, err = Open(path, t3, []time.Time{t1, t3}, time.Time{}); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]time.Time{"sensor.before": {}, "sensor.between": t1, "sensor.never": t3} {
		if got := l.Cut(id).Forgotten; !got.Equal(want) {
			t.Errorf("%s: %v, want %v", id, got, want)
		}
	}
}
