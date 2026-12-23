// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// startStill starts a server whose clock stands but for what the test
// adds to it, so that no allowance refills while the test calls.
func startStill(t *testing.T) (r *running, ahead *atomic.Int64) {
	t.Helper()
	at := time.Now()
	ahead = &atomic.Int64{}
	return launch(t, launchSpec{
		options: `{"public_url":"` + publicURL + `"}`,
		change: func(env *environment) {
			env.now = func() time.Time { return at.Add(time.Duration(ahead.Load())) }
		},
	}), ahead
}

// callUntilRefused calls at once until the transport refuses the token,
// at most limit times, and returns how many calls the server took.
func (r *running) callUntilRefused(t *testing.T, token string, limit int) int {
	t.Helper()
	for n := range limit {
		if r.mcpStatus(t, token) == http.StatusUnauthorized {
			return n
		}
		r.callToolWith(t, token, "no_such_tool", map[string]any{})
	}
	return limit
}

// A client that keeps calling after its allowance is ended once it was
// refused as often as it may call (30 a minute for the remote profile):
// its calls stand in the audit log, then one record that ended it, and the
// transport refuses its token from there on, with no record. So it is on a
// halted server, whose refusals count as well.
func TestServedClientThatCallsOnAfterItsAllowanceIsEnded(t *testing.T) {
	t.Parallel()
	for name, halted := range map[string]bool{"running": false, "halted": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, _ := startStill(t)
			token := r.authorize(t, rules.ProfileRemote)
			if halted {
				if got := r.setHalt(t, true); got.status != http.StatusOK {
					t.Fatalf("halt: %d %s", got.status, got.body)
				}
			}
			if n := r.callUntilRefused(t, token, 70); n != 61 {
				t.Errorf("the server took %d calls, want 61", n)
			}
			if n := len(r.auditEvents(t, "tool_call")); n != 61 {
				t.Errorf("%d records of calls, want 61", n)
			}
			ended := r.auditEvents(t, "grant_revoked")
			if len(ended) != 1 || !strings.Contains(string(ended[0]["result"]), "kept calling") {
				t.Errorf("the end is recorded as %v", ended)
			}
		})
	}
}

// The control: a client that stops at its first refusal keeps its access
// and calls again once a minute has passed.
func TestServedClientThatWaitsAfterARefusalKeepsItsAccess(t *testing.T) {
	t.Parallel()
	r, ahead := startStill(t)
	token := r.authorize(t, rules.ProfileRemote)
	if n := r.callUntilRefused(t, token, 31); n != 31 {
		t.Fatalf("the server took %d calls, want 31", n)
	}
	if decision, _, _ := r.lastRecord(t, "no_such_tool"); decision != "rate_limited" {
		t.Fatalf("the call beyond the allowance is recorded %q", decision)
	}
	ahead.Store(int64(time.Minute))
	r.callToolWith(t, token, "no_such_tool", map[string]any{})
	if decision, _, _ := r.lastRecord(t, "no_such_tool"); decision == "rate_limited" || len(r.auditEvents(t, "grant_revoked")) != 0 {
		t.Errorf("after a minute the call is recorded %q", decision)
	}
}
