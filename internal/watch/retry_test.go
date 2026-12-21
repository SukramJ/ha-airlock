// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package watch

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// refusedDial is the error a dial to a port nobody listens on returns, as
// Core's address answers while Core starts.
func refusedDial(t *testing.T) error {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	_, err = net.Dial("tcp", addr)
	if !errors.Is(err, syscall.ECONNREFUSED) {
		t.Fatalf("a dial to a closed port gave %v, not a refusal", err)
	}
	return err
}

// tries runs a watcher whose every listen fails with err for the window,
// with a wait from 5 ms to 10 s, and counts the listens.
func tries(t *testing.T, err error, window time.Duration) int64 {
	t.Helper()
	var n atomic.Int64
	w, openErr := Open(Config{
		Path: filepath.Join(t.TempDir(), "registry-baseline.json"),
		Core: &recordingCore{},
		Listen: func(context.Context, []string, time.Duration, func(), func(hacore.Event)) error {
			n.Add(1)
			return err
		},
		Rules:   noRules{},
		Lineage: noLineage{},
		Modes:   noModes{},
		Callers: func() []rules.Caller { return nil },
		Audit:   noAudit{},
		Notify:  func(context.Context, bool) {},
		Logger:  slog.New(slog.DiscardHandler),
		Now:     time.Now,
		Pace:    Pace{Quiet: time.Second, Late: time.Second, Every: time.Second, Ping: time.Second, RetryMin: 5 * time.Millisecond, RetryMax: 10 * time.Second},
	})
	if openErr != nil {
		t.Fatal(openErr)
	}
	ctx, cancel := context.WithTimeout(context.Background(), window)
	defer cancel()
	w.Run(ctx)
	return n.Load()
}

// While Core starts, its address refuses the connection; what Core
// rewrites in the registry before the subscription is back is cut as
// changed unheard (ADR 0042). A refused connection is therefore tried
// again at the shortest wait, where any other failure waits longer each
// time. In 600 ms at 5 ms a refusal is tried about a hundred times; a
// doubling wait (5, 10, 20, …, 320 ms) allows seven.
func TestARefusedConnectionIsTriedAgainAtTheShortestWait(t *testing.T) {
	t.Parallel()
	refused := fmt.Errorf("refresh access token: request: %w", refusedDial(t))
	if got := tries(t, refused, 600*time.Millisecond); got < 30 {
		t.Errorf("a refused connection was tried %d times in 600 ms; at the shortest wait it is tried at least 30", got)
	}
	// The control: a failure that is not a refusal still waits longer each time.
	if got := tries(t, errors.New("listen to home assistant: websocket: close 1000 (normal)"), 600*time.Millisecond); got > 10 {
		t.Errorf("another failure was tried %d times in 600 ms; with a doubling wait it is tried at most 10", got)
	}
}
