// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/halt"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/worksession"
)

// fullDisk is an audit log that takes nothing.
type fullDisk struct{}

func (fullDisk) Append(context.Context, audit.Entry) (audit.Receipt, error) {
	return audit.Receipt{}, errors.New("disk full")
}

func (fullDisk) Last(_ context.Context, _ string) (audit.Record, bool, error) {
	return audit.Record{}, false, nil
}

// setInForce is a rule set that can break.
type setInForce struct {
	hash string
	err  error
}

func (s *setInForce) InForce() ([]rules.Rule, string, error) { return nil, s.hash, s.err }

// A cause that reports an error ends the session where it took effect all the
// same, and leaves it where it did not.
func TestASessionEndsByWhatTookEffectNotByWhatSucceeded(t *testing.T) {
	t.Parallel()
	failed := errors.New("not stored")
	for name, c := range map[string]struct {
		cause func(t *testing.T, ends sessionEnds) error
		ended bool
	}{
		"the kill switch engaged and not recorded": {func(t *testing.T, ends sessionEnds) error {
			t.Helper()
			s, err := halt.Open(t.Context(), filepath.Join(t.TempDir(), "halt"), fullDisk{})
			if err != nil {
				t.Fatal(err)
			}
			return endingSwitch{s, ends}.Set(t.Context(), true, "admin")
		}, true},
		"a denial not recorded": {func(t *testing.T, ends sessionEnds) error {
			t.Helper()
			waiting := approval.New(fullDisk{}, func(context.Context, bool) {}, time.Now)
			if _, _, err := waiting.Resolve(t.Context(), &approval.Request{Key: "k", Client: testClientID, Tool: "t"}, nil); err != nil {
				t.Fatal(err)
			}
			return endingApprovals{waiting, ends}.Decide(t.Context(), waiting.Pending()[0].ID, false, "admin")
		}, false},
		"a rule set that broke": {func(t *testing.T, ends sessionEnds) error {
			t.Helper()
			set := &setInForce{hash: "h"}
			return ends.changedRules(t.Context(), set, func() error { set.hash, set.err = "", failed; return failed })
		}, true},
		"a rule set refused": {func(t *testing.T, ends sessionEnds) error {
			t.Helper()
			return ends.changedRules(t.Context(), &setInForce{hash: "h"}, func() error { return failed })
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			log, err := audit.Open(filepath.Join(t.TempDir(), "audit.jsonl"), audit.WithStanding(standingEvents()))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = log.Close() })
			store, err := worksession.Load(t.Context(), log, worksession.SystemClock())
			if err != nil {
				t.Fatal(err)
			}
			if _, err := store.Open(t.Context(), &worksession.Request{
				Client: testClientID, Profile: rules.ProfileLocal, RulesHash: "h",
				Scope: worksession.Scope{Registries: true}, Numbers: worksession.Defaults(),
			}, "session-admin"); err != nil {
				t.Fatal(err)
			}
			if err := c.cause(t, sessionEnds{store, approval.New(nil, nil, time.Now), slog.New(slog.DiscardHandler)}); err == nil {
				t.Fatal("the cause reports no error")
			}
			if ended := store.Current(t.Context()) == nil; ended != c.ended {
				t.Errorf("ended = %t, want %t", ended, c.ended)
			}
		})
	}
}
