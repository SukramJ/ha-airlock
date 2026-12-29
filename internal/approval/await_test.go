// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package approval_test

import (
	"context"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/audit"
)

// A decision is told to one call: the one that waits for it, or, where none
// does yet, the first that asks.
func TestADecisionIsToldToOneCall(t *testing.T) {
	t.Parallel()
	for _, held := range []bool{true, false} {
		f := newFixture(t)
		if _, _, err := f.store.Resolve(t.Context(), &approval.Request{Key: "k", Client: "c", Tool: "t"}, nil); err != nil {
			t.Fatal(err)
		}
		told := make(chan bool, 1)
		if held {
			go func() { told <- f.store.Await(t.Context(), "k") }()
			time.Sleep(50 * time.Millisecond)
		}
		if err := f.store.Decide(t.Context(), f.store.Pending()[0].ID, true, "admin"); err != nil {
			t.Fatal(err)
		}
		if held && !<-told {
			t.Fatal("the call that waited was not told")
		}
		if got := f.store.Await(t.Context(), "k"); got == held {
			t.Fatalf("held %t: a call that asks after the decision is told %t", held, got)
		}
		if f.store.Await(t.Context(), "k") {
			t.Fatalf("held %t: the decision was told twice", held)
		}
		if status, _, _ := f.store.Resolve(t.Context(), &approval.Request{Key: "k", Client: "c", Tool: "t"}, nil); status != approval.Approved {
			t.Fatalf("held %t: waiting used the approval up: status %d", held, status)
		}
	}
}

// Nothing is told where no such request waits or the caller is gone.
func TestAwaitWithoutARequestOrACallerEnds(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	if f.store.Await(t.Context(), "nothing") {
		t.Fatal("a decision on a request that does not exist")
	}
	if _, _, err := f.store.Resolve(t.Context(), &approval.Request{Key: "k", Client: "c", Tool: "t"}, nil); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if f.store.Await(ctx, "k") {
		t.Fatal("a decision that nobody took")
	}
}

// A request that expires is no longer waited for: the call is let go then,
// not when its own time is up.
func TestAwaitEndsWhenTheRequestExpires(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	if _, _, err := f.store.Resolve(t.Context(), &approval.Request{Key: "k", Client: "c", Tool: "t"}, nil); err != nil {
		t.Fatal(err)
	}
	told := make(chan bool, 1)
	go func() { told <- f.store.Await(t.Context(), "k") }()
	time.Sleep(50 * time.Millisecond)
	f.advance(approval.WaitFor)
	f.store.Sweep(t.Context())
	select {
	case decided := <-told:
		if decided {
			t.Fatal("an expired request counts as decided")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the call waits for a request that is gone")
	}
}

// leavingLog is an audit log during whose first append, which the store
// makes under its lock, the call that waits leaves.
type leavingLog struct{ leave func() }

func (l leavingLog) Append(context.Context, audit.Entry) (audit.Receipt, error) {
	l.leave()
	time.Sleep(50 * time.Millisecond)
	return audit.Receipt{}, nil
}

// A decision taken as the call that waited left is told to the next one.
func TestADecisionTakenAsTheCallLeftIsToldToTheNext(t *testing.T) {
	t.Parallel()
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	store := approval.New(leavingLog{leave}, nil, time.Now)
	if _, _, err := store.Resolve(t.Context(), &approval.Request{Key: "k", Client: "c", Tool: "t"}, nil); err != nil {
		t.Fatal(err)
	}
	told := make(chan bool, 1)
	go func() { told <- store.Await(ctx, "k") }()
	time.Sleep(50 * time.Millisecond)
	if err := store.Decide(t.Context(), store.Pending()[0].ID, true, "admin"); err != nil {
		t.Fatal(err)
	}
	if <-told {
		t.Fatal("the call that left was told")
	}
	if !store.Await(t.Context(), "k") {
		t.Fatal("the decision was told to nobody")
	}
}
