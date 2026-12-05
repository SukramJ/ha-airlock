// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit_test

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

// holderEnv, when set to a path, makes the test binary a process that opens
// the log at that path, appends an intent, says "locked" and waits to be
// killed.
const holderEnv = "HA_AIRLOCK_AUDIT_HOLDER"

func TestMain(m *testing.M) {
	if path := os.Getenv(holderEnv); path != "" {
		os.Exit(holdLog(path))
	}
	os.Exit(m.Run())
}

// holdLog is the helper process of TestALogWhoseWriterWasKilledOpens.
func holdLog(path string) int {
	log, err := audit.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "open:", err)
		return 1
	}
	if _, err := log.Append(context.Background(), intent("switch_on")); err != nil {
		fmt.Fprintln(os.Stderr, "append:", err)
		return 1
	}
	fmt.Println("locked")
	time.Sleep(time.Hour) // until the test kills it
	return 1
}

// A second Open of a log that is open is refused before it appends, also
// inside one process; the first goes on appending. Once the first is
// closed, the same Open succeeds: the refusal came from the holder.
func TestASecondOpenOfALogInUseIsRefused(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	first, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := first.Append(ctx, read("states_get")); err != nil {
		t.Fatalf("append: %v", err)
	}

	if second, err := audit.Open(path); !errors.Is(err, audit.ErrInUse) {
		if second != nil {
			_ = second.Close()
		}
		t.Fatalf("second open = %v, want ErrInUse", err)
	}
	if _, err := first.Append(ctx, read("states_get")); err != nil {
		t.Fatalf("append after the refused open: %v", err)
	}
	if summary, err := audit.VerifyFile(path); err != nil || summary.Records != 2 {
		t.Fatalf("verify = %+v, %v; want 2 records", summary, err)
	}

	if err := first.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	again, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open after close: %v", err)
	}
	if err := again.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
}

// A process that held the log and was killed leaves no lock behind: the
// next Open succeeds, and the intent it left is closed as unknown.
//
// Not parallel: between fork and exec the helper holds a copy of every
// descriptor of this process, the locks of the other tests' logs with
// them, and a test that closes its log and opens it again would find it
// still held.
func TestALogWhoseWriterWasKilledOpens(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	holder := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^$") //nolint:gosec // the test binary itself
	holder.Env = append(os.Environ(), holderEnv+"="+path)
	holder.Stderr = os.Stderr
	out, err := holder.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := holder.Start(); err != nil {
		t.Fatalf("start the holder: %v", err)
	}
	t.Cleanup(func() { _ = holder.Process.Kill(); _ = holder.Wait() })
	if line, err := bufio.NewReader(out).ReadString('\n'); err != nil || line != "locked\n" {
		t.Fatalf("holder said %q, %v", line, err)
	}

	if log, err := audit.Open(path); !errors.Is(err, audit.ErrInUse) {
		if log != nil {
			_ = log.Close()
		}
		t.Fatalf("open beside the holder = %v, want ErrInUse", err)
	}
	if err := holder.Process.Kill(); err != nil {
		t.Fatalf("kill the holder: %v", err)
	}
	_ = holder.Wait()

	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open after the holder was killed: %v", err)
	}
	defer func() { _ = log.Close() }()
	closed, err := log.CloseLeftOpen(context.Background())
	if err != nil || !slices.Equal(closed, []uint64{1}) {
		t.Fatalf("close left open = %v, %v; want the holder's intent 1", closed, err)
	}
}

// A lock that fails for another reason than another holder refuses the
// open, and nothing is written; the same Open with the platform's lock
// opens.
func TestALogThatCannotBeLockedIsNotOpened(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	refused := errors.New("no lock on this filesystem")

	log, err := audit.Open(path, audit.WithLock(func(*os.File) error { return refused }))

	if !errors.Is(err, refused) || errors.Is(err, audit.ErrInUse) || log != nil {
		t.Fatalf("open with a failing lock = %v, %v; want its error, not ErrInUse", log, err)
	}
	if info, err := os.Stat(path); err != nil || info.Size() != 0 {
		t.Fatalf("the log after the refused open: %v, %v; want an empty file", info, err)
	}
	log, err = audit.Open(path)
	if err != nil {
		t.Fatalf("open with the platform's lock: %v", err)
	}
	if err := log.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
}
