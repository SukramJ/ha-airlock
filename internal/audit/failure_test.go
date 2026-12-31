// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

func read(tool string) audit.Entry {
	return audit.Entry{Event: "tool_call", Client: "client-a", Tool: tool, Decision: "allow", Result: "done"}
}

// A sync that fails after its line reached the file leaves the Log not
// knowing its own number and head. Every later append is refused, so the
// file keeps a chain Open accepts; the line that did reach it is an
// intent, and the restart closes it as outcome_unknown.
func TestAFailedSyncRefusesEveryLaterAppendAndTheLogStillOpens(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	var logged bytes.Buffer
	log, err := audit.Open(path, audit.WithLogger(slog.New(slog.NewTextHandler(&logged, nil))), standing("tool_call"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := log.Append(ctx, read("states_get")); err != nil {
		t.Fatalf("append before the failure: %v", err)
	}

	audit.FailNextSync(log)
	if _, err := log.Append(ctx, intent("switch_on")); !errors.Is(err, audit.ErrFailed) {
		t.Fatalf("append whose sync fails = %v, want ErrFailed", err)
	}
	for _, entry := range []audit.Entry{read("states_get"), intent("switch_off")} {
		if _, err := log.Append(ctx, entry); !errors.Is(err, audit.ErrFailed) {
			t.Fatalf("append after the failure = %v, want ErrFailed", err)
		}
	}
	if _, err := log.Read(ctx, 0, 10, audit.Filter{}); !errors.Is(err, audit.ErrBroken) || !errors.Is(err, audit.ErrFailed) {
		t.Fatalf("read after the failure = %v, want ErrBroken naming ErrFailed", err)
	}
	if _, _, err := log.Last(ctx, "tool_call"); !errors.Is(err, audit.ErrBroken) || !errors.Is(err, audit.ErrFailed) {
		t.Fatalf("last after the failure = %v, want ErrBroken naming ErrFailed", err)
	}
	if got := strings.Count(logged.String(), "level=ERROR"); got != 1 {
		t.Fatalf("the failure was logged %d times, want once:\n%s", got, logged.String())
	}
	if err := log.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	summary, err := audit.VerifyFile(path)
	if err != nil {
		t.Fatalf("verify after the failure: %v", err)
	}
	if summary.Records != 2 {
		t.Fatalf("records = %d, want 2 (the read and the intent whose sync failed)", summary.Records)
	}
	if got := seqs(summary.Open); !slices.Equal(got, []uint64{2}) {
		t.Fatalf("open = %v, want [2]", got)
	}

	again, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open after the failure: %v", err)
	}
	t.Cleanup(func() { _ = again.Close() })
	closed, err := again.CloseLeftOpen(ctx)
	if err != nil || !slices.Equal(closed, []uint64{2}) {
		t.Fatalf("close left open = %v, %v; want [2]", closed, err)
	}
	if _, err := again.Append(ctx, read("states_get")); err != nil {
		t.Fatalf("append after the restart: %v", err)
	}
}

// A write that stops halfway, as on a full disk, is taken back by the
// process that made it: exactly its own bytes. The Log still takes no more
// entries and reports itself broken, and the next start opens it with every
// record it had confirmed.
func TestATornWriteIsTakenBackAndTheNextStartOpensTheLog(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	if _, err := log.Append(ctx, intent("switch_on")); err != nil {
		t.Fatalf("append before the failure: %v", err)
	}
	confirmed, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	audit.TearNextWrite(log)
	for range 2 {
		if _, err := log.Append(ctx, read("states_get")); !errors.Is(err, audit.ErrFailed) {
			t.Fatalf("append = %v, want ErrFailed", err)
		}
	}
	if left, err := os.ReadFile(path); err != nil || !bytes.Equal(left, confirmed) {
		t.Fatalf("the file holds (%v)\n%s\nwant what was confirmed:\n%s", err, left, confirmed)
	}
	if _, err := log.Read(ctx, 0, 10, audit.Filter{}); !errors.Is(err, audit.ErrBroken) || !errors.Is(err, audit.ErrFailed) {
		t.Fatalf("read after the failure = %v, want ErrBroken naming the failed write", err)
	}
	if err := log.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	again, err := audit.Open(path)
	if err != nil {
		t.Fatalf("the next start: %v", err)
	}
	t.Cleanup(func() { _ = again.Close() })
	if closed, err := again.CloseLeftOpen(ctx); err != nil || !slices.Equal(closed, []uint64{1}) {
		t.Fatalf("close left open = %v, %v; want [1]", closed, err)
	}
}

// Bytes the Log did not write are never cut off, and neither is its own
// line in front of them.
func TestATornWriteIsLeftWhereTheFileEndsInAnothersBytes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	audit.TearNextWriteBeforeAnother(log)
	if _, err := log.Append(ctx, read("states_get")); !errors.Is(err, audit.ErrFailed) {
		t.Fatalf("append = %v, want ErrFailed", err)
	}
	if left, err := os.ReadFile(path); err != nil || !bytes.HasPrefix(left, []byte("{")) || !bytes.HasSuffix(left, []byte("another's")) {
		t.Fatalf("the file holds %q (%v)", left, err)
	}
}

// Where the torn line cannot be taken back it stays, and no start accepts
// it. The Log refuses every later append so that nothing is written onto
// it, and a start does not cut it: a log that cuts its own lines at start
// would let whoever can tear one remove it.
func TestATornWriteRefusesEveryLaterAppendAndLeavesTheTailForTheOperator(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	if _, err := log.Append(ctx, read("states_get")); err != nil {
		t.Fatalf("append before the failure: %v", err)
	}

	audit.TearNextWriteForGood(log)
	if _, err := log.Append(ctx, read("states_get")); !errors.Is(err, audit.ErrFailed) {
		t.Fatalf("torn append = %v, want ErrFailed", err)
	}
	if _, err := log.Append(ctx, read("states_get")); !errors.Is(err, audit.ErrFailed) {
		t.Fatalf("append after the torn line = %v, want ErrFailed", err)
	}
	if _, err := log.Read(ctx, 0, 10, audit.Filter{}); !errors.Is(err, audit.ErrBroken) || !errors.Is(err, audit.ErrFailed) {
		t.Fatalf("read after the torn line = %v, want ErrBroken naming the failed write", err)
	}

	summary, err := audit.VerifyFile(path)
	if !errors.Is(err, audit.ErrBroken) {
		t.Fatalf("verify = %v, want ErrBroken at the torn line", err)
	}
	if summary.Records != 1 {
		t.Fatalf("records before the torn line = %d, want 1", summary.Records)
	}
	// The next process opens it once this one has let go of it.
	if err := log.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	// A refused open lets go of the log: the next one is refused for the
	// break again, not for a lock left behind.
	for range 2 {
		if _, err := audit.Open(path); !errors.Is(err, audit.ErrBroken) {
			t.Fatalf("open = %v, want ErrBroken", err)
		}
	}
}
