// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/halt"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/snapshot"
)

// oneLineSegments closes a segment after its first own record, unless an
// announced write is open.
func oneLineSegments(env *environment) { env.segmentBytes = 1 }

// dropClosed takes every closed segment of the stopped server's log away,
// the first one too, and says how many it were.
func dropClosed(t *testing.T, dataDir string) int {
	t.Helper()
	path := filepath.Join(dataDir, snapshot.LogName)
	later, err := audit.LaterSegments(path)
	if err != nil || len(later) < 2 {
		t.Fatalf("the log was not rotated: %d later segments, %v", len(later), err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	for _, seg := range later[:len(later)-1] {
		if err := os.Remove(seg.Path); err != nil {
			t.Fatal(err)
		}
	}
	return len(later)
}

// onOneSegment stops r, takes the closed segments away, runs change on the
// data directory and starts a server on what is left.
func (r *running) onOneSegment(t *testing.T, change func()) *running {
	t.Helper()
	r.stop()
	dropClosed(t, r.dataDir)
	if change != nil {
		change()
	}
	return r.launchedAgain(t)
}

func startRotating(t *testing.T) *running {
	t.Helper()
	return startServerIn(t, `{"public_url":"`+publicURL+`"}`, oneLineSegments)
}

// What a start reads from the audit log holds though every segment it was
// recorded in is gone: the active one carries it. Each case takes the
// store that would answer in the log's place away, or puts an older one
// back.
func TestServedRevocationHoldsOverASegment(t *testing.T) {
	t.Parallel()
	r := startRotating(t)
	r.authorize(t, rules.ProfileLocal)
	path := filepath.Join(r.dataDir, grantsFile)
	before, err := os.ReadFile(path) //nolint:gosec // test file below t.TempDir
	if err != nil {
		t.Fatal(err)
	}
	var listed struct {
		Clients []shownClient `json:"clients"`
	}
	r.listed(t, "/api/v1/clients", &listed)
	if got := r.revoke(t, listed.Clients[0].Grant); got.status != http.StatusOK {
		t.Fatalf("revoke: status %d: %s", got.status, got.body)
	}
	r.setHalt(t, true)

	next := r.onOneSegment(t, func() {
		if err := os.WriteFile(path, before, 0o600); err != nil {
			t.Fatal(err)
		}
	})
	listed.Clients = nil
	next.listed(t, "/api/v1/clients", &listed)
	if len(listed.Clients) != 0 {
		t.Errorf("the revoked client is back: %+v", listed.Clients)
	}
}

func TestServedKillSwitchHoldsOverASegment(t *testing.T) {
	t.Parallel()
	r := startRotating(t)
	r.setHalt(t, true)
	r.setRules(t, readEverything)

	next := r.onOneSegment(t, func() {
		if err := os.Remove(filepath.Join(r.dataDir, "halted")); err != nil {
			t.Fatal(err)
		}
	})
	var status struct {
		Halted bool `json:"halted"`
	}
	next.listed(t, "/api/v1/status", &status)
	if !status.Halted {
		t.Error("the kill switch is released")
	}
}

func TestServedRulesLoadOverASegment(t *testing.T) {
	t.Parallel()
	r := startRotating(t)
	r.setRules(t, readEverything)
	want := r.ruleSet(t).Hash
	r.setHalt(t, true)

	next := r.onOneSegment(t, nil)
	if got := next.ruleSet(t); got.Hash != want || got.Broken != "" {
		t.Errorf("the rules are %q, broken %q; want %q", got.Hash, got.Broken, want)
	}
}

func TestServedRestoreWaitsOverASegment(t *testing.T) {
	t.Parallel()
	first := startServer(t, `{"public_url":"`+publicURL+`"}`)
	first.stop()
	spec := first.unmarked(t)
	spec.change = oneLineSegments
	r := launch(t, spec)
	pending := r.pendingRestore(t)
	r.setHalt(t, true)

	next := r.onOneSegment(t, nil)
	if got := next.pendingRestore(t); got != pending || got == 0 {
		t.Errorf("the restore that waits is record %d, want %d", got, pending)
	}
	if got := next.apiSend(t, http.MethodPost, "/api/v1/restore/acknowledge", fmt.Sprintf(`{"record":%d}`, pending), "admin-user-id", "system-admin", next.pageToken(t)); got.status != http.StatusOK {
		t.Fatalf("acknowledge: status %d: %s", got.status, got.body)
	}
}

// A change whose write was closed as unknown is noted in the journal also
// where the segment that says so is gone: the start that closed it may
// have been cut short before it noted it.
func TestServedUnknownWriteIsNotedOverASegment(t *testing.T) {
	t.Parallel()
	r := launch(t, launchSpec{options: `{"public_url":"` + publicURL + `"}`, change: oneLineSegments, prepare: func(r *running) {
		seedAudit(t, filepath.Join(r.dataDir, snapshot.LogName), seededIntent)
	}})
	r.setHalt(t, true)

	next := r.onOneSegment(t, func() { seedIntent(t, r.dataDir) })
	next.stop()
	data, err := os.ReadFile(filepath.Join(r.dataDir, changesFile))
	if err != nil || !strings.Contains(string(data), "the server stopped before the outcome was recorded") {
		t.Errorf("the change is not noted as unconfirmed: %s, %v", data, err)
	}
}

// Every event a start reads from the log is declared as standing: with one
// declaration taken away, the start fails instead of reading a state from
// one segment. The control is every other test's start.
func TestEveryEventReadAtStartIsStanding(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.authorize(t, rules.ProfileLocal)
	r.stop()
	for event := range standingEvents() {
		t.Run(event, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if err := os.CopyFS(dir, os.DirFS(r.dataDir)); err != nil {
				t.Fatal(err)
			}
			var code int
			next := launch(t, launchSpec{home: r.home, dataDir: dir, exited: &code, change: func(env *environment) {
				env.standing = maps.Clone(standingEvents())
				delete(env.standing, event)
			}})
			if log := next.log.String(); code != exitFailed || !strings.Contains(log, "not declared as standing: "+event) {
				t.Errorf("exit %d; log:\n%s", code, log)
			}
		})
	}
}

// Calls in parallel over many boundaries: each has its record, the log
// verifies whole, and a start goes on in it.
func TestServedCallsAreRecordedAcrossARotation(t *testing.T) {
	t.Parallel()
	r := startRotating(t)
	token := r.authorize(t, rules.ProfileLocal)
	const calls = 12
	var wg sync.WaitGroup
	for range calls {
		wg.Go(func() { <-r.callInBackground(token, "system_log_list", nil) })
	}
	wg.Wait()

	if got := len(r.auditEvents(t, "tool_call")); got != calls {
		t.Errorf("%d calls on record, want %d", got, calls)
	}
	r.stop()
	var out bytes.Buffer
	if code := run(context.Background(), []string{"audit", "verify", r.dataDir}, environment{}, &out); code != exitOK || !strings.Contains(out.String(), " segments") {
		t.Errorf("audit verify: exit %d: %s", code, out.String())
	}
	next := r.launchedAgain(t)
	waitLog(t, next, "the audit log verifies")
}

// waitLog waits until the server's log holds text.
func waitLog(t *testing.T, r *running, text string) {
	t.Helper()
	for range 1000 {
		if strings.Contains(r.log.String(), text) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Errorf("the log does not say %q:\n%s", text, r.log.String())
}

// A start verifies the active segment only: a closed one that does not
// hold is found beside the running server, and does not stop it.
func TestServedBreakInAClosedSegmentIsFoundAndStopsNothing(t *testing.T) {
	t.Parallel()
	r := startRotating(t)
	r.setHalt(t, true)
	r.stop()
	path := filepath.Join(r.dataDir, snapshot.LogName)
	if err := os.WriteFile(path, []byte("not a log\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	next := r.launchedAgain(t)
	waitLog(t, next, "the audit log does not verify")
	if got := next.setHalt(t, false); got.status != http.StatusOK {
		t.Errorf("release: status %d", got.status)
	}
}

// "audit verify" reads the data directory as the whole log, tells a gap
// from a break by its message, and says of one segment where it stands.
func TestAuditVerifyReadsADirectoryAndNamesAGap(t *testing.T) {
	t.Parallel()
	verify := func(path string) (int, string) {
		var out bytes.Buffer
		code := run(context.Background(), []string{"audit", "verify", path}, environment{}, &out)
		return code, out.String()
	}
	dir := t.TempDir()
	path := filepath.Join(dir, snapshot.LogName)
	log, err := audit.Open(path, audit.WithSegmentBytes(1), audit.WithStanding(standingEvents()))
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if _, err := log.Append(context.Background(), audit.Entry{Event: halt.Event, Decision: "engaged"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	later, err := audit.LaterSegments(path)
	if err != nil || len(later) != 2 {
		t.Fatalf("%d later segments, %v", len(later), err)
	}
	if code, out := verify(dir); code != exitOK || !strings.Contains(out, "; 3 segments") {
		t.Errorf("the directory: exit %d: %s", code, out)
	}
	if code, out := verify(path); code != exitOK || !strings.Contains(out, "closed, the log goes on at record 3 in audit/00000000000000000003.jsonl") {
		t.Errorf("the first segment: exit %d: %s", code, out)
	}
	if code, out := verify(later[0].Path); code != exitOK || !strings.Contains(out, "begins at record 3, anchored by its own first line only") {
		t.Errorf("a later segment: exit %d: %s", code, out)
	}
	moved := filepath.Join(t.TempDir(), "moved")
	if err := os.Rename(later[1].Path, moved); err != nil {
		t.Fatal(err)
	}
	if code, out := verify(dir); code != exitFailed || !strings.Contains(out, "the last segment is closed") {
		t.Errorf("without the active segment: exit %d: %s", code, out)
	}
	if err := os.Rename(moved, later[1].Path); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(later[0].Path); err != nil {
		t.Fatal(err)
	}
	if code, out := verify(dir); code != exitFailed || !strings.Contains(out, "segments of the audit log are missing: records 3 to 6") {
		t.Errorf("with a gap: exit %d: %s", code, out)
	}
}

// A backup of the running App taken while its log went on in new segments
// restores to the snapshot's instant, through the hook and the server's own
// start, and the log verifies whole.
func TestAHotCopyAcrossARotationRestoresToItsSnapshot(t *testing.T) {
	t.Parallel()
	first := startRotating(t)
	first.setHalt(t, true)
	if code, out := backupHook(t, first.dataDir, "snapshot"); code != exitOK {
		t.Fatalf("backup_pre: exit %d; log:\n%s", code, out)
	}
	engaged := len(first.auditEvents(t, halt.Event))
	first.setHalt(t, false)
	first.setHalt(t, true)
	first.setHalt(t, false)

	next := launch(t, first.unmarked(t))
	var status struct {
		Halted bool `json:"halted"`
	}
	next.listed(t, "/api/v1/status", &status)
	if !status.Halted {
		t.Error("the kill switch is released, as after the snapshot")
	}
	restores := next.auditEvents(t, snapshot.Event)
	if got := len(next.auditEvents(t, halt.Event)); got != engaged || len(restores) != 1 {
		t.Fatalf("%d records of the kill switch and %d of a restore, want %d and 1", got, len(restores), engaged)
	}
	if result := string(restores[0]["result"]); !strings.Contains(result, "segments begun after it (") {
		t.Errorf("the restore does not name the segments set aside: %s", result)
	}
}

// An administrator removes the log's oldest files on the page: refused
// while a backup's snapshot stands; then on record, with who did it; the
// halt recorded in a removed file holds over a restart without its flag,
// and the log verifies.
func TestServedRemovalIsOnRecordAndChangesNothingInForce(t *testing.T) {
	t.Parallel()
	r := startRotating(t)
	r.setHalt(t, true)
	r.setRules(t, readEverything)
	r.setRules(t, readEverything+" ")

	segments := func(r *running) (listed []audit.SegmentInfo) {
		t.Helper()
		var page struct {
			Segments []audit.SegmentInfo `json:"segments"`
		}
		r.listed(t, "/api/v1/audit", &page)
		return page.Segments
	}
	listed := segments(r)
	if len(listed) < 3 || listed[0].State != audit.SegmentActive {
		t.Fatalf("segments %+v", listed)
	}
	through := listed[1].Last
	remove := func() page {
		t.Helper()
		return r.apiSend(t, http.MethodPost, "/api/v1/audit/remove", fmt.Sprintf(`{"through":%d}`, through), "admin-user-id", "system-admin", r.pageToken(t))
	}
	path := filepath.Join(r.dataDir, snapshot.LogName)
	first, err := os.ReadFile(path) //nolint:gosec // test file below t.TempDir
	if err != nil {
		t.Fatal(err)
	}
	standing := filepath.Join(r.dataDir, snapshot.Dir)
	if err := os.Mkdir(standing, 0o700); err != nil {
		t.Fatal(err)
	}
	if got := remove(); got.status != http.StatusConflict {
		t.Errorf("beside a backup: status %d: %s", got.status, got.body)
	}
	if still, err := os.ReadFile(path); err != nil || !bytes.Equal(still, first) { //nolint:gosec // as above
		t.Errorf("the refused removal changed the first file: %v", err)
	}
	if err := os.Remove(standing); err != nil {
		t.Fatal(err)
	}
	if got := remove(); got.status != http.StatusOK {
		t.Fatalf("remove: status %d: %s", got.status, got.body)
	}
	listed = segments(r)
	oldest := listed[len(listed)-1]
	if oldest.State != audit.SegmentRemoved || oldest.Last != through || oldest.By != "admin-user-id" || oldest.Record == 0 {
		t.Errorf("the oldest is listed as %+v", oldest)
	}
	for _, s := range listed {
		if s.State == audit.SegmentMissing {
			t.Errorf("a removed segment is listed as missing: %+v", s)
		}
	}

	r.stop()
	if err := os.Remove(filepath.Join(r.dataDir, "halted")); err != nil {
		t.Fatal(err)
	}
	whole, err := audit.VerifyLog(context.Background(), path)
	if err != nil || whole.First != through+1 {
		t.Errorf("verify: first %d, %v; want %d", whole.First, err, through+1)
	}
	next := r.launchedAgain(t)
	var status struct {
		Halted bool `json:"halted"`
	}
	next.listed(t, "/api/v1/status", &status)
	if !status.Halted {
		t.Error("the kill switch is released")
	}
}

// A removal a backup overtook is not ended by a start while that backup's
// snapshot stands, and is by the next one without it. In a directory that
// came from the backup the snapshot is no sign of one under way.
func TestAStartEndsARemovalOnlyWithNoBackupUnderWay(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for name, restored := range map[string]bool{"beside the backup": false, "from the backup": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			env := environment{dataDir: t.TempDir(), segmentBytes: 1}
			open := func() *audit.Log {
				t.Helper()
				log, err := openAudit(ctx, env, slog.New(slog.DiscardHandler))
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = log.Close() })
				return log
			}
			log := open()
			for range 3 {
				if _, err := log.Append(ctx, audit.Entry{Event: halt.Event, Decision: "engaged"}); err != nil {
					t.Fatal(err)
				}
			}
			path := filepath.Join(env.dataDir, snapshot.LogName)
			later, err := audit.LaterSegments(path)
			if err != nil || len(later) < 2 {
				t.Fatalf("%d later segments, %v", len(later), err)
			}
			through, asked := later[1].First-1, 0
			err = log.Remove(ctx, through, "owner", func() error {
				asked++
				if asked == 1 {
					return nil
				}
				return snapshot.ErrStanding
			})
			if err == nil {
				t.Fatal("the removal was not put off")
			}
			if code, out := backupHook(t, env.dataDir, "snapshot"); code != exitOK {
				t.Fatalf("backup_pre: exit %d; log:\n%s", code, out)
			}
			if err := log.Close(); err != nil {
				t.Fatal(err)
			}
			first := func() uint64 {
				t.Helper()
				whole, err := audit.VerifyLog(ctx, path)
				if err != nil {
					t.Fatal(err)
				}
				return whole.First
			}

			if restored {
				if err := os.Remove(filepath.Join(env.dataDir, snapshot.Marker)); err != nil {
					t.Fatal(err)
				}
				open()
				if got := first(); got != through+1 {
					t.Errorf("restored: the log begins at record %d, want %d", got, through+1)
				}
				return
			}
			log = open()
			if got := first(); got != 1 {
				t.Errorf("beside the backup: the log begins at record %d, want 1", got)
			}
			if err := log.Close(); err != nil {
				t.Fatal(err)
			}
			if code, out := backupHook(t, env.dataDir, "snapshot", "--remove"); code != exitOK {
				t.Fatalf("backup_post: exit %d; log:\n%s", code, out)
			}
			open()
			if got := first(); got != through+1 {
				t.Errorf("after the backup: the log begins at record %d, want %d", got, through+1)
			}
		})
	}
}
