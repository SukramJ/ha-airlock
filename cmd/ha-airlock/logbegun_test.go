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

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/snapshot"
)

// logAside moves the stopped server's audit log away, as an owner does who
// wants a new chain; the marker and every store stay.
func logAside(t *testing.T, dataDir string) {
	t.Helper()
	if err := os.Rename(filepath.Join(dataDir, snapshot.LogName), filepath.Join(t.TempDir(), "old.jsonl")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dataDir, snapshot.Marker)); err != nil {
		t.Fatalf("the marker does not stand: %v", err)
	}
}

// launchedAgain stops r and starts a server on its data directory, without
// waiting for the watcher: it does not run while the rules are refused.
func (r *running) launchedAgain(t *testing.T) *running {
	t.Helper()
	r.stop()
	return launch(t, launchSpec{home: r.home, dataDir: r.dataDir, options: `{"public_url":"` + publicURL + `"}`})
}

// An audit log begun anew beside the stores of an opened directory ends
// every grant, on record, and the page says so: a grant only the old log
// said was revoked could be among them. A second start does it no more.
// The control, a start in place, is TestServedRestoreEndsEveryGrant's.
func TestServedLogBegunAnewBesideStoresEndsEveryGrant(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.authorize(t, rules.ProfileLocal)
	r.stop()
	logAside(t, r.dataDir)

	for start := range 2 {
		r = r.launchedAgain(t)
		var listed struct {
			Clients []shownClient `json:"clients"`
		}
		r.listed(t, "/api/v1/clients", &listed)
		ended, begun := r.auditEvents(t, "grant_revoked"), r.auditEvents(t, snapshot.Event)
		if len(listed.Clients) != 0 || len(ended) != 1 || len(begun) != 1 {
			t.Fatalf("start %d: clients %+v, ended %d, recorded %d", start, listed.Clients, len(ended), len(begun))
		}
		var e snapshot.Ending
		if err := json.Unmarshal(begun[0]["arguments"], &e); err != nil || !e.LogBegun || !e.EndsGrants {
			t.Errorf("start %d: the record says %s, %v", start, begun[0]["arguments"], err)
		}
		var status struct {
			Restored struct {
				LogBegun bool `json:"log_begun"`
			} `json:"restored"`
		}
		r.listed(t, "/api/v1/status", &status)
		if !status.Restored.LogBegun {
			t.Errorf("start %d: the page is not told that the log was begun anew", start)
		}
	}
}

// The restores the old log held cut history (ADR 0051). With them gone,
// nothing from before the new log is told, of an id the record holds too.
func TestServedHistoryBeforeALogBegunAnewIsWithheld(t *testing.T) {
	t.Parallel()
	r := modifiedRecorded(t, "sensor.a")
	seen, _ := r.lineageOf(t)
	observed := seen["sensor.a"].FirstObserved
	r.stop()
	logAside(t, r.dataDir)

	r = r.launchedAgain(t)
	if got := r.rulesPost(t, "/api/v1/rules/accept", `{"shown":"`+r.ruleSet(t).Hash+`"}`); got.status != http.StatusOK {
		t.Fatalf("accept the rules: status %d, %s", got.status, got.body)
	}
	rows := [][2]string{{"before", epoch(observed.Add(-time.Hour))}, {"after", epoch(time.Now().Add(-time.Millisecond))}}
	r.answers(historyRows(map[string][][2]string{"sensor.a": rows}), `{}`)

	got := r.states(t, r.authorize(t, rules.ProfileLocal), observed.Add(-2*time.Hour).Truncate(time.Second), "sensor.a")
	if fmt.Sprint(got["sensor.a"]) != "[after]" {
		t.Errorf("%v, want the rows from the new log on only", got)
	}
}

// A start cut short at any step after it found the log begun anew does it
// again: the grants never outlive it, and the journal holds no number of
// the old log once the new one holds a record.
func TestASettlingOfALogBegunAnewCutShortRunsAgain(t *testing.T) {
	t.Parallel()
	first := startServer(t, `{"public_url":"`+publicURL+`"}`)
	first.authorize(t, rules.ProfileLocal)
	first.stop()
	logAside(t, first.dataDir)
	seedIntent(t, first.dataDir)
	type cut struct{}
	for step := 1; step <= 4; step++ {
		dir := t.TempDir()
		if err := os.CopyFS(dir, os.DirFS(first.dataDir)); err != nil {
			t.Fatal(err)
		}
		at := 0
		func() {
			defer func() {
				if p := recover(); p != nil && p != (cut{}) {
					panic(p)
				}
			}()
			_, _ = openAuditBetween(context.Background(), environment{dataDir: dir}, slog.New(slog.DiscardHandler), func() {
				at++
				if at == step {
					panic(cut{})
				}
			})
		}()
		if at != step {
			t.Fatalf("cut at step %d, want %d", at, step)
		}
		if _, err := os.Stat(filepath.Join(dir, snapshot.Marker)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("step %d: the marker stands before the directory is settled: %v", step, err)
		}
		// The cut start is this process: the kernel still holds its lock on
		// the file, so the next start is given a copy.
		again := t.TempDir()
		if err := os.CopyFS(again, os.DirFS(dir)); err != nil {
			t.Fatal(err)
		}
		settledAsLogBegun(t, fmt.Sprintf("step %d", step), again)
	}
}

// settledAsLogBegun starts on dir and fails unless that settled it as one
// whose audit log was begun anew: on record as that, no grant left, and no
// record number of the old log in the journal.
func settledAsLogBegun(t *testing.T, name, dir string) {
	t.Helper()
	log, err := openAudit(context.Background(), environment{dataDir: dir}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("%s: the start: %v", name, err)
	}
	defer func() { _ = log.Close() }()
	if last := lastEnding(t, log); !last.LogBegun || !last.EndsGrants {
		t.Errorf("%s: the last restore on record is %+v, want a log begun anew", name, last)
	}
	grants, err := os.ReadFile(filepath.Join(dir, grantsFile)) //nolint:gosec // the test's own directory
	if err != nil || strings.TrimSpace(string(grants)) != "[]" {
		t.Errorf("%s: the grants after the start: %s, %v", name, grants, err)
	}
	journal, err := changes.Open(filepath.Join(dir, changesFile), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	if noted, err := journal.UnconfirmUnknown(context.Background(), []uint64{1}, "another write"); err != nil || len(noted) != 0 {
		t.Errorf("%s: noted %v for a record of the new log, %v", name, noted, err)
	}
}

// lastEnding is what the last restore on record says of itself.
func lastEnding(t *testing.T, log *audit.Log) snapshot.Ending {
	t.Helper()
	last, found, err := log.Last(context.Background(), snapshot.Event)
	if err != nil || !found {
		t.Fatalf("the last restore on record: found %v, %v", found, err)
	}
	var e snapshot.Ending
	if err := json.Unmarshal(last.Arguments, &e); err != nil {
		t.Fatal(err)
	}
	return e
}

// A backup whose snapshot holds stores but no audit record was taken after
// the log had been removed under the running server: putting it back is no
// ordinary restore, what the log held is gone there too.
func TestARestoredSnapshotWithoutARecordIsSettledAsALogBegunAnew(t *testing.T) {
	t.Parallel()
	first := startServer(t, `{"public_url":"`+publicURL+`"}`)
	first.authorize(t, rules.ProfileLocal)
	first.stop()
	logAside(t, first.dataDir)
	seedIntent(t, first.dataDir)
	if m, err := snapshot.Take(first.dataDir, time.Now); err != nil || m.Log.Records != 0 {
		t.Fatalf("the snapshot: %+v, %v", m, err)
	}
	if err := os.Remove(filepath.Join(first.dataDir, snapshot.Marker)); err != nil {
		t.Fatal(err)
	}
	settledAsLogBegun(t, "restored", first.dataDir)
}

// A hook that read the marker before the start took it away can write its
// snapshot after the start's record. Cut short then, the start runs again
// from that snapshot, and still as a log begun anew.
func TestASettlingCutShortBesideAHooksSnapshotRunsAgain(t *testing.T) {
	t.Parallel()
	first := startServer(t, `{"public_url":"`+publicURL+`"}`)
	first.authorize(t, rules.ProfileLocal)
	first.stop()
	logAside(t, first.dataDir)
	settledAsLogBegun(t, "the first start", first.dataDir)
	if m, err := snapshot.Take(first.dataDir, time.Now); err != nil || m.Log.Records == 0 {
		t.Fatalf("the hook's snapshot: %+v, %v", m, err)
	}
	if err := os.Remove(filepath.Join(first.dataDir, snapshot.Marker)); err != nil {
		t.Fatal(err)
	}
	settledAsLogBegun(t, "the next start", first.dataDir)
}

// A folder whose log was begun anew, settled and used since, and that is
// then restored from a backup of the stopped App, is an ordinary restore:
// the log knows what happened, and the journal's numbers are its own.
func TestARestoreAfterALogBegunAnewWasSettledIsAnOrdinaryOne(t *testing.T) {
	t.Parallel()
	first := startServer(t, `{"public_url":"`+publicURL+`"}`)
	first.authorize(t, rules.ProfileLocal)
	first.stop()
	logAside(t, first.dataDir)
	settledAsLogBegun(t, "begun anew", first.dataDir)
	log, err := openAudit(context.Background(), environment{dataDir: first.dataDir}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := log.Append(context.Background(), audit.Entry{Event: "test"}); err != nil {
		t.Fatal(err)
	}
	_ = log.Close()
	if err := os.Remove(filepath.Join(first.dataDir, snapshot.Marker)); err != nil {
		t.Fatal(err)
	}
	log, err = openAudit(context.Background(), environment{dataDir: first.dataDir}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = log.Close() }()
	if last := lastEnding(t, log); last.LogBegun || !last.EndsGrants {
		t.Errorf("the restore on record is %+v, want an ordinary one", last)
	}
}

// seedIntent stores a journal with one change that names record 1.
func seedIntent(t *testing.T, dataDir string) {
	t.Helper()
	seeded, err := json.Marshal([]changes.Change{{
		ID: "old", Tool: "input_boolean_update", Kind: "input_boolean", Object: "x", Intent: 1,
		Before: json.RawMessage(`{"name":"Old"}`), After: json.RawMessage(`{"name":"New"}`),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, changesFile), seeded, 0o600); err != nil {
		t.Fatal(err)
	}
}
