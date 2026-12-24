// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/snapshot"
)

// backupHook runs the App's backup_pre ("snapshot") or backup_post
// ("snapshot", "--remove") on a data directory, as the Supervisor does
// beside the running server.
func backupHook(t *testing.T, dataDir string, args ...string) (code int, log string) {
	t.Helper()
	var out bytes.Buffer
	code = run(context.Background(), append([]string{"backup"}, args...), environment{dataDir: dataDir}, &out)
	return code, out.String()
}

// hotCopy copies a running server's data directory as the Supervisor's
// archive holds it: every file, the marker left out by backup_exclude.
func hotCopy(t *testing.T, from string) string {
	t.Helper()
	to := t.TempDir()
	err := filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o700)
		}
		if d.Name() == snapshot.Marker {
			return nil
		}
		data, err := os.ReadFile(path) //nolint:gosec // the test's own directory
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(to, rel), data, 0o600)
	})
	if err != nil {
		t.Fatalf("copy the data directory: %v", err)
	}
	return to
}

// records reads an audit log's records.
func records(t *testing.T, path string) []map[string]any {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // the test's own directory
	if err != nil {
		t.Fatal(err)
	}
	var out []map[string]any
	for line := range strings.Lines(string(data)) {
		var l struct {
			Entry map[string]any `json:"entry"`
		}
		if err := json.Unmarshal([]byte(line), &l); err != nil {
			t.Fatalf("audit line %q: %v", line, err)
		}
		out = append(out, l.Entry)
	}
	return out
}

func events(rs []map[string]any, event string) int {
	n := 0
	for _, r := range rs {
		if r["event"] == event {
			n++
		}
	}
	return n
}

// A backup taken while the server runs, through the App's hook, restores
// to its snapshot's instant: the copy's audit log, written on after the
// snapshot and cut in the middle of a line as a hot copy cuts it, is put
// back to the snapshot's boundary, and what came after it, the cut line
// and a store written after the snapshot, is set aside, never dropped.
// The restored server starts, its log verifies, and it records the
// restore.
func TestAHotCopyWithATornTailRestoresToItsSnapshot(t *testing.T) {
	t.Parallel()
	first := launch(t, launchSpec{})
	if code, out := backupHook(t, first.dataDir, "snapshot"); code != exitOK {
		t.Fatalf("backup_pre: exit %d; log:\n%s", code, out)
	}
	at := auditLines(t, first)
	if got := first.setHalt(t, true); got.status != 200 {
		t.Fatalf("engage the kill switch after the snapshot: %d %s", got.status, got.body)
	}
	copied := hotCopy(t, first.dataDir)
	logPath := filepath.Join(copied, snapshot.LogName)
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_WRONLY, 0o600) //nolint:gosec // the test's own directory
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(`{"hash":"0123`); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	tail, err := os.ReadFile(logPath) //nolint:gosec // the test's own directory
	if err != nil {
		t.Fatal(err)
	}

	restored := launch(t, launchSpec{home: first.home, dataDir: copied})
	if got := restored.setHalt(t, false); got.status != 200 {
		t.Fatalf("the restored server: %d %s", got.status, got.body)
	}

	if _, err := audit.VerifyFile(logPath); err != nil {
		t.Fatalf("the restored audit log: %v", err)
	}
	rs := records(t, logPath)
	if events(rs, snapshot.Event) != 1 {
		t.Fatalf("the restored log holds %d records of the restore, want 1", events(rs, snapshot.Event))
	}
	if rs[at]["event"] != snapshot.Event {
		t.Fatalf("record %d after the snapshot's %d is %v, want the restore's", at+1, at, rs[at]["event"])
	}
	if result, _ := rs[at]["result"].(string); !strings.Contains(result, "halted") {
		t.Fatalf("the restore's record does not name the store it set aside: %q", result)
	}
	aside := filepath.Join(copied, "set-aside-after-"+strconv.Itoa(at))
	kept, err := os.ReadFile(filepath.Join(aside, snapshot.LogName)) //nolint:gosec // the test's own directory
	if err != nil {
		t.Fatalf("the tail set aside: %v", err)
	}
	if !bytes.HasSuffix(tail, kept) || !bytes.HasSuffix(kept, []byte(`{"hash":"0123`)) {
		t.Fatalf("the tail set aside is not the copy's log after the boundary:\n%s", kept)
	}
	if _, err := os.Stat(filepath.Join(aside, "halted")); err != nil {
		t.Fatalf("the store written after the snapshot is not set aside: %v", err)
	}
	for _, gone := range []string{snapshot.Dir} {
		if _, err := os.Stat(filepath.Join(copied, gone)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s is left after the restore: %v", gone, err)
		}
	}
	if _, err := os.Stat(filepath.Join(copied, snapshot.Marker)); err != nil {
		t.Fatalf("the restored server wrote no marker: %v", err)
	}
}

// A snapshot left in place, as a server killed before the backup's post
// hook leaves it, is never put back on a start in place: the marker says
// the server opened the directory, so every record stays.
func TestAStartInPlaceWithAStaleSnapshotKeepsEveryRecord(t *testing.T) {
	t.Parallel()
	first := launch(t, launchSpec{})
	if code, out := backupHook(t, first.dataDir, "snapshot"); code != exitOK {
		t.Fatalf("backup_pre: exit %d; log:\n%s", code, out)
	}
	if got := first.setHalt(t, true); got.status != 200 {
		t.Fatalf("engage the kill switch: %d %s", got.status, got.body)
	}
	left := hotCopy(t, filepath.Join(first.dataDir, snapshot.Dir))
	first.stop()
	// The stop removed it; a kill would not have.
	if err := os.CopyFS(filepath.Join(first.dataDir, snapshot.Dir), os.DirFS(left)); err != nil {
		t.Fatal(err)
	}
	before := auditLines(t, first)

	second := launch(t, launchSpec{home: first.home, dataDir: first.dataDir})
	if _, err := os.Stat(filepath.Join(first.dataDir, "halted")); err != nil {
		t.Fatalf("the start in place put the snapshot's stores back: %v", err)
	}
	second.stop()

	rs := records(t, filepath.Join(first.dataDir, snapshot.LogName))
	if len(rs) < before || events(rs, snapshot.Event) != 0 {
		t.Fatalf("the start in place holds %d records (had %d), %d of a restore", len(rs), before, events(rs, snapshot.Event))
	}
}

// The hook reads beside the server and takes nothing from it: the server
// keeps the audit log's lock and appends on, and the snapshot names the
// boundary the log had.
func TestASnapshotBesideTheServerLeavesItTheLock(t *testing.T) {
	t.Parallel()
	r := launch(t, launchSpec{})
	if code, out := backupHook(t, r.dataDir, "snapshot"); code != exitOK {
		t.Fatalf("backup_pre: exit %d; log:\n%s", code, out)
	}
	path := filepath.Join(r.dataDir, snapshot.LogName)
	if _, err := audit.Open(path); !errors.Is(err, audit.ErrInUse) {
		t.Fatalf("a second open beside the server after the snapshot: %v, want ErrInUse", err)
	}
	if got := r.setHalt(t, true); got.status != 200 {
		t.Fatalf("the server after the snapshot: %d %s", got.status, got.body)
	}
	if _, err := audit.VerifyFile(path); err != nil {
		t.Fatalf("audit log: %v", err)
	}
}

// Every file the server keeps in its data directory is in the snapshot,
// byte for byte, but the audit log, held as its boundary, the marker,
// which is left out of every backup, and the Supervisor's options; and the
// server keeps no store in a folder, which the snapshot would not hold.
func TestTheSnapshotHoldsEveryFileTheServerWrites(t *testing.T) {
	t.Parallel()
	r := launch(t, launchSpec{options: `{}`})
	if got := r.setHalt(t, true); got.status != 200 {
		t.Fatalf("engage the kill switch: %d %s", got.status, got.body)
	}
	if code, out := backupHook(t, r.dataDir, "snapshot"); code != exitOK {
		t.Fatalf("backup_pre: exit %d; log:\n%s", code, out)
	}
	entries, err := os.ReadDir(r.dataDir)
	if err != nil {
		t.Fatal(err)
	}
	var outside []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			if name != snapshot.Dir {
				t.Errorf("the server keeps a folder %s, which the snapshot does not hold", name)
			}
			continue
		}
		live, err := os.ReadFile(filepath.Join(r.dataDir, name)) //nolint:gosec // the test's own directory
		if err != nil {
			t.Fatal(err)
		}
		held, err := os.ReadFile(filepath.Join(r.dataDir, snapshot.Dir, name)) //nolint:gosec // the test's own directory
		switch {
		case errors.Is(err, os.ErrNotExist):
			outside = append(outside, name)
		case err != nil:
			t.Fatal(err)
		case !bytes.Equal(live, held):
			t.Errorf("the snapshot's %s is not the live one", name)
		}
	}
	slices.Sort(outside)
	if want := []string{snapshot.LogName, snapshot.Marker, "options.json"}; !slices.Equal(outside, want) {
		t.Fatalf("files outside the snapshot: %v, want %v", outside, want)
	}
}

// A stop removes a snapshot the post hook did not: a backup of the
// stopped App runs no hook, and would otherwise archive an instant older
// than its files.
func TestAStopRemovesTheSnapshot(t *testing.T) {
	t.Parallel()
	r := launch(t, launchSpec{})
	if code, out := backupHook(t, r.dataDir, "snapshot"); code != exitOK {
		t.Fatalf("backup_pre: exit %d; log:\n%s", code, out)
	}
	r.stop()
	if _, err := os.Stat(filepath.Join(r.dataDir, snapshot.Dir)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the snapshot after a stop: %v", err)
	}
}

// A listener that fails ends the server by itself, possibly while a backup
// copies the data directory: the snapshot stays for it. The control is the
// same server asked to stop, which removes it.
func TestAServerWhoseListenerFailsLeavesTheSnapshot(t *testing.T) {
	t.Parallel()
	for _, fails := range []bool{false, true} {
		t.Run(fmt.Sprintf("fails=%t", fails), func(t *testing.T) {
			t.Parallel()
			fail := make(chan struct{})
			r := launch(t, launchSpec{change: func(env *environment) {
				env.listen = func(ctx context.Context, network, addr string) (net.Listener, error) {
					ln, err := (&net.ListenConfig{}).Listen(ctx, network, addr)
					if err != nil {
						return nil, err
					}
					return failingListener{ln, fail}, nil
				}
			}})
			if code, out := backupHook(t, r.dataDir, "snapshot"); code != exitOK {
				t.Fatalf("backup_pre: exit %d; log:\n%s", code, out)
			}
			dir := filepath.Join(r.dataDir, snapshot.Dir)
			if !fails {
				r.stop()
				if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("the snapshot after a stop that was asked for: %v", err)
				}
				return
			}
			close(fail)
			select {
			case <-r.exited:
			case <-time.After(15 * time.Second):
				t.Fatalf("the server did not end after its listener failed; log:\n%s", r.log.String())
			}
			if r.code != exitFailed || !strings.Contains(r.log.String(), "accept failed on purpose") {
				t.Fatalf("exit %d; log:\n%s", r.code, r.log.String())
			}
			if _, err := os.Stat(dir); err != nil {
				t.Fatalf("a server that failed removed the snapshot of a backup under way: %v", err)
			}
		})
	}
}

// A backup can begin while the server still starts. When a listener then
// cannot be opened, whichever it is, the start has failed and leaves the
// snapshot the backup is about to copy. The control is the same start
// without the failure: its clean stop removes the snapshot.
func TestAStartWhoseListenerCannotBeOpenedLeavesTheSnapshot(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		fails int // which listener, counted from 1; 0 for none
	}{{"the first listener fails", 1}, {"the second listener fails", 2}, {"none fails", 0}} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dataDir := t.TempDir()
			dir := filepath.Join(dataDir, snapshot.Dir)
			asked := 0 // listeners are opened one after the other
			change := func(env *environment) {
				env.listen = func(ctx context.Context, network, addr string) (net.Listener, error) {
					asked++
					if asked == 1 {
						if code, out := backupHook(t, dataDir, "snapshot"); code != exitOK {
							t.Errorf("backup_pre during the start: exit %d; log:\n%s", code, out)
						}
					}
					if asked == c.fails {
						return nil, errors.New("listen failed on purpose")
					}
					return (&net.ListenConfig{}).Listen(ctx, network, addr)
				}
			}
			spec := launchSpec{dataDir: dataDir, options: `{"public_url":"` + publicURL + `"}`, change: change}
			if c.fails == 0 {
				r := launch(t, spec)
				if _, err := os.Stat(dir); err != nil {
					t.Fatalf("the snapshot beside the running server: %v", err)
				}
				r.stop()
				if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("the snapshot after a clean stop: %v", err)
				}
				return
			}
			var code int
			spec.exited = &code
			r := launch(t, spec)
			if code != exitFailed || !strings.Contains(r.log.String(), "listen failed on purpose") {
				t.Fatalf("exit %d; log:\n%s", code, r.log.String())
			}
			if _, err := os.Stat(dir); err != nil {
				t.Fatalf("a start that failed removed the snapshot of a backup under way: %v", err)
			}
		})
	}
}

// The post hook removes the snapshot, and on a directory without one it
// succeeds: a backup must not fail for it.
func TestThePostHookRemovesTheSnapshot(t *testing.T) {
	t.Parallel()
	r := launch(t, launchSpec{})
	if code, out := backupHook(t, r.dataDir, "snapshot"); code != exitOK {
		t.Fatalf("backup_pre: exit %d; log:\n%s", code, out)
	}
	for range 2 {
		if code, out := backupHook(t, r.dataDir, "snapshot", "--remove"); code != exitOK {
			t.Fatalf("backup_post: exit %d; log:\n%s", code, out)
		}
		if _, err := os.Stat(filepath.Join(r.dataDir, snapshot.Dir)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("the snapshot after the post hook: %v", err)
		}
	}
}
