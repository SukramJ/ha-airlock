// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/halt"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/worksession"
)

// sessionEnds ends the open work session on what happens outside it (ADR
// 0057, decision 7). An end that could not be recorded has taken effect and
// is recorded by the next start, so it is logged and does not fail what
// caused it. With a halt or the end of a client's access it also takes back
// the calls that wait and the approvals not yet used (ADR 0056).
type sessionEnds struct {
	store     *worksession.Store
	approvals *approval.Store
	logger    *slog.Logger
}

func (e sessionEnds) any(ctx context.Context, reason worksession.Reason) {
	e.log(ctx, e.store.EndAny(ctx, reason))
}

func (e sessionEnds) client(ctx context.Context, client string, reason worksession.Reason) {
	e.log(ctx, e.store.EndClient(ctx, client, reason))
}

func (e sessionEnds) log(ctx context.Context, err error) {
	if err != nil {
		e.logger.ErrorContext(ctx, "the end of the work session is not recorded", slog.Any("error", err))
	}
}

// access is told by the grants' store of a client whose access changed; an
// empty profile is one that was revoked.
func (e sessionEnds) access(ctx context.Context, client, profile string) {
	switch profile {
	case rules.ProfileLocal:
	case "":
		e.client(ctx, client, worksession.ReasonRevoked)
		e.approvals.WithdrawClient(ctx, client, "the client's access was revoked")
	default:
		e.client(ctx, client, worksession.ReasonProfile)
	}
}

// endingSwitch is the kill switch as the page presses it. It is asked what it
// is, not what was pressed: engaging takes effect though it reports an error.
type endingSwitch struct {
	*halt.Switch
	ends sessionEnds
}

func (s endingSwitch) Set(ctx context.Context, engage bool, by string) error {
	err := s.Switch.Set(ctx, engage, by)
	if s.Engaged() {
		// The switch is on by now, so nothing is approved or parked after
		// this: a call that parks later looks at the switch again.
		s.ends.any(ctx, worksession.ReasonKillSwitch)
		s.ends.approvals.WithdrawAll(ctx, "tool calls were halted")
	}
	return err
}

// endingApprovals are the waiting calls as the page decides them: who denies
// a client's call ends its session.
type endingApprovals struct {
	*approval.Store
	ends sessionEnds
}

func (a endingApprovals) Decide(ctx context.Context, id string, approve bool, by string) error {
	client := ""
	pending := a.Pending()
	for i := range pending {
		if pending[i].ID == id {
			client = pending[i].Client
		}
	}
	err := a.Store.Decide(ctx, id, approve, by)
	if err == nil && !approve {
		a.ends.client(ctx, client, worksession.ReasonDenied)
	}
	return err
}

// inForce is the rule set as changedRules compares it.
type inForce interface {
	InForce() ([]rules.Rule, string, error)
}

// changedRules runs change and ends the session where another rule set is in
// force afterwards, or none: a change that reports an error may have broken
// the set, which then has no hash.
func (e sessionEnds) changedRules(ctx context.Context, store inForce, change func() error) error {
	_, before, _ := store.InForce()
	err := change()
	if _, after, _ := store.InForce(); after != before {
		e.any(ctx, worksession.ReasonRules)
	}
	return err
}

// sessionNotice returns what tells the owner, in Home Assistant, that a work
// session is open, or has ended and waits for its review: at the start and
// after every change of the store, until ctx ends. It names neither the
// application nor the scope; the page does. One Home Assistant did not take is
// sent again after the time again. It is the only sender, so that
// the last notice sent is of the last state, and the store is not held while
// Home Assistant answers.
func sessionNotice(core catalog.Core, store *worksession.Store, again time.Duration, logger *slog.Logger) func(context.Context) {
	open := sendNotice(core, logger, sessionNoticeID,
		"A work session is open: an application may change what you ticked without asking each time. Open ha-airlock in Home Assistant to see or end it.")
	ended := sendNotice(core, logger, sessionNoticeID,
		"A work session has ended. Open ha-airlock in Home Assistant to see what it changed.")
	return func(ctx context.Context) {
		for {
			var sent bool
			if store.Current(ctx) != nil {
				sent = open(ctx, true)
			} else {
				sent = ended(ctx, store.Pending(ctx) != nil)
			}
			var retry <-chan time.Time
			if !sent {
				retry = time.After(again)
			}
			select {
			case <-ctx.Done():
				return
			case <-store.Changed():
			case <-retry:
			}
		}
	}
}
