// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit_test

import (
	"context"
	"slices"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

// An outcome_unknown a running writer appends for its own intent, as the
// gate does for a write whose answer was lost, closes the intent and is
// counted: ClosedUnknown names it, beside the one CloseLeftOpen closed,
// and the verification of the file counts it as unknown. The control: an
// intent closed with an ordinary outcome is in neither.
func TestAnUnknownOutcomeAppendedWhileRunningIsCounted(t *testing.T) {
	t.Parallel()
	path := forge(t, intent("switch_on"))
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	ctx := context.Background()
	if _, err := log.CloseLeftOpen(ctx); err != nil {
		t.Fatalf("close what was left open: %v", err)
	}
	lost, err := log.Append(ctx, intent("switch_off"))
	if err != nil {
		t.Fatal(err)
	}
	answered, err := log.Append(ctx, intent("light_turn_on"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := log.Append(ctx, audit.Entry{Event: audit.EventOutcomeUnknown, Intent: lost.Seq, Tool: "switch_off", Result: "unknown: no answer"}); err != nil {
		t.Fatalf("append the unknown outcome: %v", err)
	}
	if _, err := log.Append(ctx, outcome(answered.Seq)); err != nil {
		t.Fatal(err)
	}

	want := []uint64{1, lost.Seq}
	if got := log.ClosedUnknown(); !slices.Equal(got, want) {
		t.Fatalf("ClosedUnknown = %v, want %v", got, want)
	}
	summary, err := audit.VerifyFile(path)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if !slices.Equal(summary.Unknown, want) || len(summary.Open) != 0 {
		t.Fatalf("verified: unknown %v, open %v; want unknown %v and none open", summary.Unknown, summary.Open, want)
	}
}

// A log opened again names the intents an earlier writer closed as
// unknown, as ClosedUnknown says it does ("those Open found"): a start
// that closed them and failed before it noted the journal is made good by
// the next, which reads them from here.
func TestAReopenedLogNamesTheUnknownOutcomesItFound(t *testing.T) {
	t.Parallel()
	path := forge(t, intent("switch_on"), audit.Entry{Event: audit.EventOutcomeUnknown, Intent: 1}, intent("switch_off"), outcome(3))
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	if got := log.ClosedUnknown(); !slices.Equal(got, []uint64{1}) {
		t.Fatalf("ClosedUnknown = %v, want [1]", got)
	}
}
