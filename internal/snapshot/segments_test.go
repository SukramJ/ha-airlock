// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package snapshot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

// grow appends n records to the directory's log, each closing the segment
// before it.
func grow(t *testing.T, dir string, n int) {
	t.Helper()
	log, err := audit.Open(filepath.Join(dir, LogName), audit.WithSegmentBytes(1))
	if err != nil {
		t.Fatal(err)
	}
	for range n {
		if _, err := log.Append(context.Background(), audit.Entry{Event: "test"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
}

func whole(t *testing.T, dir string) audit.Whole {
	t.Helper()
	w, err := audit.VerifyLog(context.Background(), filepath.Join(dir, LogName))
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// A log that goes on in a new segment between the reads starts the instant
// again: the boundary is in the segment that is active, not in one closed
// since.
func TestASnapshotCutByARotationIsTakenAgain(t *testing.T) {
	t.Parallel()
	dir := opened(t, 2)
	calls := 0
	m, err := take(dir, time.Now, func() {
		calls++
		if calls == 1 {
			grow(t, dir, 1)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if w := whole(t, dir); calls != 2 || m.Log.Segment != 4 || m.Log.Records != w.Last || m.Log.Head != w.Head || m.Format != formatSegments {
		t.Fatalf("boundary %+v, format %d, after %d attempts; want the end of the new segment, record %d", m.Log, m.Format, calls, w.Last)
	}
}

// A backup taken while the log went on restores to its instant: the tail of
// the boundary's segment and every segment begun after it are set aside,
// and the log goes on in the boundary's segment. The boundary is once in
// the first segment and once in a later one.
func TestSegmentsBegunAfterTheSnapshotAreSetAside(t *testing.T) {
	t.Parallel()
	for name, before := range map[string]int{"boundary in the first segment": 0, "boundary in a later segment": 2} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := opened(t, 2)
			grow(t, dir, before)
			m, err := Take(dir, time.Now)
			if err != nil {
				t.Fatal(err)
			}
			want := whole(t, dir)
			grow(t, dir, 3)
			grown := whole(t, dir)
			if err := os.Remove(filepath.Join(dir, Marker)); err != nil {
				t.Fatal(err)
			}

			r, err := restoreOpen(t, dir)
			if err != nil {
				t.Fatal(err)
			}
			if r.Origin != Snapshot || len(r.Segments) != grown.Segments-want.Segments || r.TailBytes == 0 {
				t.Errorf("restored %+v; want %d segments set aside", r, grown.Segments-want.Segments)
			}
			if got := whole(t, dir); got.Last != m.Log.Records || got.Head != want.Head || got.Closed || got.Segments != want.Segments {
				t.Errorf("the log ends at record %d in %d segments, want %d in %d", got.Last, got.Segments, want.Last, want.Segments)
			}
			for _, segment := range append([]string{filepath.Base(m.Log.file())}, r.Segments...) {
				if info, err := os.Stat(filepath.Join(dir, r.Aside, segment)); err != nil || info.Size() == 0 {
					t.Errorf("%s is not set aside: %v", segment, err)
				}
				if !strings.Contains(r.Result(), segment) && segment != filepath.Base(m.Log.file()) {
					t.Errorf("the record does not name %s: %s", segment, r.Result())
				}
			}
			grow(t, dir, 1)
			whole(t, dir)
		})
	}
}

// A backup of a log never rotated carries a manifest an earlier release
// reads: format 1 and no segment. One such manifest, of an earlier release,
// is put back as it always was, though the log has gone on in segments.
func TestASnapshotOfAnEarlierReleaseRestores(t *testing.T) {
	t.Parallel()
	dir := opened(t, 2)
	if _, err := Take(dir, time.Now); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(dir, Dir, manifestName)) //nolint:gosec // the test's own directory
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Format int                        `json:"format"`
		Log    map[string]json.RawMessage `json:"log"`
	}
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatal(err)
	}
	if _, named := m.Log["segment"]; m.Format != 1 || named || len(m.Log) != 3 {
		t.Fatalf("the manifest is not one of the earlier format: %s", body)
	}
	grow(t, dir, 2)
	if err := os.Remove(filepath.Join(dir, Marker)); err != nil {
		t.Fatal(err)
	}
	if r, err := restoreOpen(t, dir); err != nil || r.Log.Records != 2 {
		t.Fatalf("restored %+v, %v", r, err)
	}
	if got := whole(t, dir); got.Last != 2 || got.Segments != 1 {
		t.Errorf("the log ends at record %d in %d segments, want 2 in 1", got.Last, got.Segments)
	}
}

// A manifest whose format and segment do not go together, or that names a
// segment the log does not hold, is put back nowhere.
func TestAManifestOfASegmentThatIsNotThereIsRefused(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(dir string, body []byte) []byte{
		"format 1 with a segment": func(_ string, body []byte) []byte {
			return bytes.Replace(body, []byte(`"format":2`), []byte(`"format":1`), 1)
		},
		"a later format": func(_ string, body []byte) []byte {
			return bytes.Replace(body, []byte(`"format":2`), []byte(`"format":3`), 1)
		},
		"the segment gone": func(dir string, body []byte) []byte {
			if err := os.RemoveAll(filepath.Join(dir, audit.SegmentsDir)); err != nil {
				t.Error(err)
			}
			return body
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := opened(t, 2)
			grow(t, dir, 1)
			if _, err := Take(dir, time.Now); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, Dir, manifestName)
			body, err := os.ReadFile(path) //nolint:gosec // the test's own directory
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, change(dir, body), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(filepath.Join(dir, Marker)); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(filepath.Join(dir, LogName)) //nolint:gosec // the test's own directory
			if err != nil {
				t.Fatal(err)
			}
			if _, err := restoreOpen(t, dir); !errors.Is(err, ErrMismatch) {
				t.Errorf("restore: %v, want a mismatch", err)
			}
			if after, err := os.ReadFile(filepath.Join(dir, LogName)); err != nil || !bytes.Equal(after, before) { //nolint:gosec // the test's own directory
				t.Errorf("the log changed: %v", err)
			}
		})
	}
}

// A removal of segments that finds no backup under way has its record in
// the log before the backup reads where the log stands: the directory is
// there first. A snapshot that is not taken leaves none, or no segment
// could be removed until the next start.
func TestTheSnapshotsDirectoryIsThereBeforeTheInstantIsRead(t *testing.T) {
	t.Parallel()
	dir := opened(t, 2)
	if err := Free(dir); err != nil {
		t.Fatalf("before: %v", err)
	}
	n := 0
	_, err := take(dir, time.Now, func() {
		if err := Free(dir); !errors.Is(err, ErrStanding) {
			t.Errorf("while the instant is read: %v, want standing", err)
		}
		n++
		if err := os.WriteFile(filepath.Join(dir, "busy.json"), []byte{byte('0' + n%10), byte('0' + n/10)}, 0o600); err != nil {
			t.Error(err)
		}
	})
	if !errors.Is(err, ErrBusy) {
		t.Fatalf("take: %v, want busy", err)
	}
	if err := Free(dir); err != nil {
		t.Errorf("after a snapshot that was not taken: %v", err)
	}
}
