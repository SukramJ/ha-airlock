// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package watch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/dashmodes"
	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// listingCore answers lovelace/dashboards/list with what list holds, and
// every other read with nothing. read is sent on at the first other read
// after a list: the pass, which runs once the reading is learned.
type listingCore struct {
	mu     sync.Mutex
	list   string
	listed bool
	read   chan struct{}
}

func (c *listingCore) Call(_ context.Context, command string, _, out any) error { //nolint:revive // the Core contract
	c.mu.Lock()
	list, listed := c.list, c.listed
	c.listed = command == "lovelace/dashboards/list" || listed
	c.mu.Unlock()
	if command == "lovelace/dashboards/list" {
		return json.Unmarshal([]byte(list), out)
	}
	if listed {
		c.mu.Lock()
		c.listed = false
		c.mu.Unlock()
		c.read <- struct{}{}
	}
	return nil
}

func (c *listingCore) set(list string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.list = list
}

// A YAML dashboard Core lists as stored, after an update of the stored
// dashboard it hides, stays learned as YAML across a connection lost
// without a refusal: only the reading after Core refused a connection,
// Core's start, replaces the record (ADR 0048). The control: that reading
// does take the path out.
func TestTheDashboardsModesAreReplacedOnlyAfterACoreStart(t *testing.T) {
	t.Parallel()
	modes, _, err := dashmodes.Open(filepath.Join(t.TempDir(), "dashboard-modes.json"))
	if err != nil {
		t.Fatal(err)
	}
	const (
		yamlListed   = `[{"url_path":"yaml-dash","mode":"yaml"},{"url_path":"airlock-energy","mode":"storage"}]`
		storedListed = `[{"url_path":"yaml-dash","mode":"storage"},{"url_path":"airlock-energy","mode":"storage"}]`
	)
	core := &listingCore{read: make(chan struct{})}
	var clock atomic.Int64 // seconds added to the time
	refused := fmt.Errorf("dial: %w", refusedDial(t))
	lost := errors.New("websocket: close 1000 (normal)")
	// step is what each listen does after the reading: lost, then refused
	// with no subscription, then held.
	steps := make(chan func(subscribed func()) error)
	w, err := Open(Config{
		Path: filepath.Join(t.TempDir(), "registry-baseline.json"),
		Core: core,
		Listen: func(ctx context.Context, _ []string, _ time.Duration, subscribed func(), _ func(hacore.Event)) error {
			select {
			case step := <-steps:
				return step(subscribed)
			case <-ctx.Done():
				return ctx.Err()
			}
		},
		Rules: noRules{}, Lineage: noLineage{}, Modes: modes,
		Callers: func() []rules.Caller { return nil }, Audit: noAudit{}, Notify: func(context.Context, bool) {},
		Logger: slog.New(slog.DiscardHandler), Now: func() time.Time { return time.Now().Add(time.Duration(clock.Load()) * time.Second) },
		Pace: Pace{Quiet: time.Second, Late: time.Second, Every: time.Hour, Ping: time.Second, RetryMin: time.Millisecond, RetryMax: time.Millisecond},
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go w.Run(ctx)
	// learned runs one subscription in which Core lists list, and returns
	// the record once its first reading was tried. The list changes only
	// when the subscription begins, so the one before it has ended: a
	// retry of a failed reading there may still be fresh.
	learned := func(list string) []string {
		t.Helper()
		done := make(chan struct{})
		steps <- func(subscribed func()) error {
			core.set(list)
			subscribed()
			<-done
			return lost
		}
		<-core.read
		set, read := modes.YAML()
		if !read {
			t.Fatal("the pass ran before the reading was learned")
		}
		close(done)
		return slices.Sorted(func(yield func(string) bool) {
			for p := range set {
				if !yield(p) {
					return
				}
			}
		})
	}
	if got := learned(yamlListed); !slices.Equal(got, []string{"yaml-dash"}) {
		t.Fatalf("first reading: %v", got)
	}
	if got := learned(storedListed); !slices.Equal(got, []string{"yaml-dash"}) {
		t.Errorf("a reading after a connection lost without a refusal unlearned the YAML dashboard: %v", got)
	}
	// A refusal whose subscription read no list is spent with it: a later
	// reading, after a connection lost without a refusal, only adds.
	steps <- func(func()) error { return refused }
	learned("not a list")
	if got := learned(storedListed); !slices.Equal(got, []string{"yaml-dash"}) {
		t.Errorf("a reading two subscriptions after the refusal unlearned the YAML dashboard: %v", got)
	}
	// A refusal followed by another failure, and a subscription only after
	// the window: what Core lists by then can have been overwritten since
	// its start.
	steps <- func(func()) error { return refused }
	steps <- func(func()) error { clock.Add(11); return lost }
	if got := learned(storedListed); !slices.Equal(got, []string{"yaml-dash"}) {
		t.Errorf("a reading long after the refusal unlearned the YAML dashboard: %v", got)
	}
	steps <- func(func()) error { return refused }
	steps <- func(func()) error { return lost }
	// The control: after a refusal, the reading replaces the record.
	if got := learned(storedListed); len(got) != 0 {
		t.Errorf("the reading after Core's start kept %v", got)
	}
}
