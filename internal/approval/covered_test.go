// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package approval_test

import (
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/approval"
)

// Another approval is asked only where no administrator has decided on this
// very call, and where it covers the call nothing waits for the owner.
func TestAnotherApprovalIsAskedOnlyForAnUndecidedCall(t *testing.T) {
	t.Parallel()
	yes, no := true, false
	for name, c := range map[string]struct {
		parked        bool
		decided       *bool
		covers, asked bool
		want          approval.Status
		waiting       int
	}{
		"new, covered":           {covers: true, asked: true, want: approval.Covered},
		"new, not covered":       {asked: true, want: approval.Waiting, waiting: 1},
		"waiting, covered":       {parked: true, covers: true, asked: true, want: approval.Covered},
		"waiting, not covered":   {parked: true, asked: true, want: approval.Waiting, waiting: 1},
		"denied stays denied":    {parked: true, decided: &no, covers: true, want: approval.Denied},
		"approved is used first": {parked: true, decided: &yes, covers: true, want: approval.Approved},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			req := request(t, "client-a", "switch_turn_on", `{}`)
			if c.parked {
				f.resolve(t, req)
			}
			if c.decided != nil {
				if err := f.store.Decide(t.Context(), f.store.Pending()[0].ID, *c.decided, "admin"); err != nil {
					t.Fatal(err)
				}
			}
			asked := false
			status, _, err := f.store.Resolve(t.Context(), req, func() bool {
				asked = true
				return c.covers
			})
			if err != nil || status != c.want || asked != c.asked {
				t.Errorf("status %d, asked %t, %v; want %d, %t", status, asked, err, c.want, c.asked)
			}
			if got := len(f.store.Pending()); got != c.waiting {
				t.Errorf("%d requests wait, want %d", got, c.waiting)
			}
		})
	}
}

// An earlier call held for the owner's decision is answered at once when the
// request it waits for is withdrawn, and not as if it had been decided.
func TestAHeldCallIsAnsweredWhenItsRequestIsWithdrawn(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	req := request(t, "client-a", "switch_turn_on", `{}`)
	f.resolve(t, req)
	told := make(chan bool, 1)
	go func() { told <- f.store.Await(t.Context(), req.Key) }()
	time.Sleep(50 * time.Millisecond)
	if status, _, err := f.store.Resolve(t.Context(), req, func() bool { return true }); status != approval.Covered || err != nil {
		t.Fatalf("status %d, %v", status, err)
	}
	select {
	case decided := <-told:
		if decided {
			t.Error("the held call is told of a decision")
		}
	case <-time.After(5 * time.Second):
		t.Error("the held call still waits")
	}
}
