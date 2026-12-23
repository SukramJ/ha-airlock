// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/snapshot"
)

// unmarked copies the stopped or running server's data directory as a
// backup holds it: without the marker.
func (r *running) unmarked(t *testing.T) launchSpec {
	t.Helper()
	return launchSpec{home: r.home, dataDir: hotCopy(t, r.dataDir), options: `{"public_url":"` + publicURL + `"}`}
}

// pendingRestore is the restore the page's status carries, zero without.
func (r *running) pendingRestore(t *testing.T) uint64 {
	t.Helper()
	var status struct {
		Restored struct {
			Record uint64 `json:"record"`
		} `json:"restored"`
	}
	r.listed(t, "/api/v1/status", &status)
	return status.Restored.Record
}

// A start on a data directory from a backup, of the running App or of the
// stopped one, ends every grant in it, on record, and says so on the page:
// a client revoked after the backup would otherwise be back. The control:
// the same directory with its marker, a start in place, keeps the grant
// and records no restore.
func TestServedRestoreEndsEveryGrant(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ hook, marked bool }{
		"running App": {hook: true}, "stopped App": {}, "start in place": {marked: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			first := startServer(t, `{"public_url":"`+publicURL+`"}`)
			first.authorize(t, rules.ProfileLocal)
			var listed struct {
				Clients []shownClient `json:"clients"`
			}
			first.listed(t, "/api/v1/clients", &listed)
			grant := listed.Clients[0].Grant
			if c.hook {
				if code, out := backupHook(t, first.dataDir, "snapshot"); code != exitOK {
					t.Fatalf("backup_pre: exit %d; log:\n%s", code, out)
				}
			} else {
				first.stop()
			}
			spec := first.unmarked(t)
			if c.marked {
				if err := snapshot.Mark(spec.dataDir); err != nil {
					t.Fatal(err)
				}
			}

			next := launch(t, spec)

			listed.Clients = nil
			next.listed(t, "/api/v1/clients", &listed)
			ended := len(next.auditEvents(t, "grant_revoked"))
			restores := len(next.auditEvents(t, snapshot.Event))
			if c.marked {
				if len(listed.Clients) != 1 || ended != 0 || restores != 0 || next.pendingRestore(t) != 0 {
					t.Fatalf("a start in place: clients %+v, ended %d, restores %d", listed.Clients, ended, restores)
				}
				return
			}
			if len(listed.Clients) != 0 || ended != 1 || restores != 1 || next.pendingRestore(t) == 0 {
				t.Fatalf("clients %+v, ended %d, restores %d, shown %d", listed.Clients, ended, restores, next.pendingRestore(t))
			}
			if e := next.auditEvents(t, "grant_revoked")[0]; !strings.Contains(string(e["arguments"]), grant) {
				t.Errorf("the record names %s, want the grant %s", e["arguments"], grant)
			}
		})
	}
}

// An empty data directory is a first start, not a restore; the control:
// one store in it makes it one.
func TestAFirstStartIsNotARestore(t *testing.T) {
	t.Parallel()
	for name, store := range map[string]bool{"empty": false, "a store": true} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "options.json"), []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
		if store {
			if err := os.WriteFile(filepath.Join(dir, "preferences.json"), []byte("{}"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		log, err := openAudit(context.Background(), environment{dataDir: dir}, slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatal(err)
		}
		_, recorded, err := log.Last(context.Background(), snapshot.Event)
		if err != nil || recorded != store {
			t.Errorf("%s: a restore recorded %t, want %t (%v)", name, recorded, store, err)
		}
		if _, err := os.Stat(filepath.Join(dir, snapshot.Marker)); err != nil {
			t.Errorf("%s: no marker: %v", name, err)
		}
		_ = log.Close()
	}
}

// The provision command opens the directory as the server does: it ends
// the grants of a restored one, too.
func TestProvisionOnARestoredFolderEndsEveryGrant(t *testing.T) {
	t.Parallel()
	first := startServer(t, `{"public_url":"`+publicURL+`"}`)
	first.authorize(t, rules.ProfileLocal)
	first.stop()
	spec := first.unmarked(t)
	log, err := openAudit(context.Background(), environment{dataDir: spec.dataDir}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = log.Close() }()
	data, err := os.ReadFile(filepath.Join(spec.dataDir, grantsFile))
	if err != nil || strings.TrimSpace(string(data)) != "[]" {
		t.Fatalf("the grants after openAudit: %s, %v", data, err)
	}
}

// A backup that starts while the server settles a restored directory is
// refused at every step, and one after it is kept: the snapshot of a new
// backup is never the one the start removes.
func TestABackupDuringTheStartAfterARestoreIsRefused(t *testing.T) {
	t.Parallel()
	first := launch(t, launchSpec{})
	if code, out := backupHook(t, first.dataDir, "snapshot"); code != exitOK {
		t.Fatalf("backup_pre: exit %d; log:\n%s", code, out)
	}
	dir := first.unmarked(t).dataDir
	steps := 0
	log, err := openAuditBetween(context.Background(), environment{dataDir: dir}, slog.New(slog.DiscardHandler), func() {
		steps++
		if _, err := snapshot.Take(dir, time.Now); !errors.Is(err, snapshot.ErrNotOpened) {
			t.Errorf("a snapshot before step %d: %v, want ErrNotOpened", steps, err)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = log.Close() }()
	if steps != 4 {
		t.Errorf("%d steps, want 4", steps)
	}
	if _, err := os.Stat(filepath.Join(dir, snapshot.Dir)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the backup's snapshot is left: %v", err)
	}
	if _, err := snapshot.Take(dir, time.Now); err != nil {
		t.Errorf("a snapshot after the start: %v", err)
	}
}

// The page shows a restore until an administrator acknowledges it, over a
// restart too, and the acknowledgement is on record with the user.
func TestServedRestoreIsShownUntilAnAdministratorAcknowledgesIt(t *testing.T) {
	t.Parallel()
	first := startServer(t, `{"public_url":"`+publicURL+`"}`)
	first.stop()
	r := launch(t, first.unmarked(t))
	again := func(r *running) *running {
		r.stop()
		return launch(t, launchSpec{home: r.home, dataDir: r.dataDir, options: `{"public_url":"` + publicURL + `"}`})
	}
	r = again(r)
	record := r.pendingRestore(t)
	if record == 0 {
		t.Fatal("the restore is not shown after a restart")
	}
	acknowledge := func(n uint64) int {
		return r.apiSend(t, http.MethodPost, "/api/v1/restore/acknowledge", fmt.Sprintf(`{"record":%d}`, n), "admin-user-id", "system-admin", r.pageToken(t)).status
	}
	if status := acknowledge(record + 1); status != http.StatusConflict || r.pendingRestore(t) != record {
		t.Fatalf("another record: status %d", status)
	}
	if status := acknowledge(record); status != http.StatusOK || r.pendingRestore(t) != 0 {
		t.Fatalf("acknowledge: status %d, still shown %d", status, r.pendingRestore(t))
	}
	var approver string
	if e := r.auditEvents(t, "restore_acknowledged"); len(e) != 1 || json.Unmarshal(e[0]["approver"], &approver) != nil || approver != "admin-user-id" {
		t.Fatalf("recorded %v", e)
	}
	if r = again(r); r.pendingRestore(t) != 0 {
		t.Error("shown again after a restart")
	}
}

// An id the restored record does not hold may have had another holder
// between the backup and the restore: a local client reads it from the
// restore on. The control: an id the record holds is read whole.
func TestServedIdTheRestoredRecordDoesNotHoldIsReadFromTheRestore(t *testing.T) {
	t.Parallel()
	first := modifiedRecorded(t, "sensor.a")
	seen, _ := first.lineageOf(t)
	observed := seen["sensor.a"].FirstObserved
	first.stop()
	spec := first.unmarked(t)
	first.setModified(sameModified("100.5", "sensor.a", "sensor.b"), "sensor.a", "sensor.b")

	r := launch(t, spec)
	r.waitWatch(t, "watching", func(w watchState) bool { return w.State == "watching" })
	entries, _ := r.lineageOf(t)
	later := entries["sensor.b"].FirstObserved.Add(time.Millisecond)
	rows := [][2]string{{"before", epoch(observed.Add(-time.Hour))}, {"after", epoch(later)}}
	r.answers(historyRows(map[string][][2]string{"sensor.a": rows, "sensor.b": rows}), `{}`)

	got := r.states(t, r.authorize(t, rules.ProfileLocal), observed.Add(-2*time.Hour).Truncate(time.Second), "sensor.a", "sensor.b")
	if fmt.Sprint(got["sensor.b"]) != "[after]" || fmt.Sprint(got["sensor.a"]) != "[before after]" {
		t.Errorf("after the restore: %v, want sensor.b from the restore and sensor.a whole", got)
	}
}
