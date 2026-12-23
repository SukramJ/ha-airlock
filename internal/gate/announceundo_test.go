// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/gate"
)

// shape names a record by its event, and an intent as event/intent.
func shape(r map[string]any) string {
	if r["phase"] == audit.PhaseIntent {
		return fmt.Sprint(r["event"]) + "/intent"
	}
	return fmt.Sprint(r["event"])
}

// undoIntents selects the intent of an undo, and so lets the change it
// takes back be made.
func undoIntents(e *audit.Entry) bool {
	return e.Phase == audit.PhaseIntent && e.Event == "change_undone"
}

// An administrator's undo whose intent the audit log does not take is not
// sent and not marked: the object stays as the change left it, the
// journal says nothing of an undo, and the one record says why. The
// control: the same log taking every entry lets the undo through as a
// pair whose outcome names its intent, and the journal's mark names it too.
func TestUndoIsNotSentOrMarkedWhenItsIntentCannotBeAppended(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		when func(*audit.Entry) bool
	}{{"intent refused", undoIntents}, {"control", none}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wrap, _ := refuse(tc.when)
			f, h := changingLogged(t, wrap, changeRules())
			change := made(t, f, "helper_set", setGuest)
			before := len(f.records(t))

			err := f.gate.Undo(context.Background(), change.ID, changes.Admin{ID: "admin-1"})

			records := f.records(t)[before:]
			got, _ := f.journal.Get(change.ID)
			if tc.name == "control" {
				if err != nil || h.state("input_boolean.guest") != `{"name":"Guests"}` || len(records) != 2 {
					t.Fatalf("undo: %v, state %s, records %v", err, h.state("input_boolean.guest"), records)
				}
				intent, outcome := records[0], records[1]
				if shape(intent) != "change_undone/intent" || fmt.Sprint(intent["arguments"]) != fmt.Sprint(map[string]any{"change": change.ID}) ||
					intent["approver"] != "admin-1" {
					t.Fatalf("intent = %v", intent)
				}
				if shape(outcome) != "change_undone" || outcome["intent"] != intent["seq"] || outcome["arguments"] != nil {
					t.Fatalf("outcome = %v, intent seq %v", outcome, intent["seq"])
				}
				if got.Undone == nil || strconv.FormatUint(got.Undone.Intent, 10) != fmt.Sprint(intent["seq"]) {
					t.Fatalf("journal's mark = %+v, want intent %v", got.Undone, intent["seq"])
				}
				return
			}
			if !errors.Is(err, gate.ErrNotAnnounced) || h.state("input_boolean.guest") != `{"name":"Visitors"}` || got.Undone != nil {
				t.Fatalf("undo: %v, state %s, journal %+v", err, h.state("input_boolean.guest"), got.Undone)
			}
			if len(records) != 1 || shape(records[0]) != "change_not_undone" || records[0]["intent"] != nil ||
				!strings.Contains(fmt.Sprint(records[0]["result"]), "could not be announced") || !strings.Contains(fmt.Sprint(records[0]["result"]), "disk full") {
				t.Fatalf("records = %v, want one change_not_undone that names the cause", records)
			}
		})
	}
}

// An undo refused after reading Home Assistant announces nothing: it
// wrote nothing, so it stays one record, without phase or intent.
func TestUndoRefusedAfterReadingIsOneRecord(t *testing.T) {
	t.Parallel()
	f, h := changing(t, changeRules())
	change := made(t, f, "helper_set", setGuest)
	h.set("input_boolean.guest", `{"name":"Renamed by hand"}`)
	before := len(f.records(t))

	if err := f.gate.Undo(context.Background(), change.ID, changes.Admin{ID: "admin-1"}); !errors.Is(err, gate.ErrChangedSince) {
		t.Fatalf("undo: %v", err)
	}

	records := f.records(t)[before:]
	if len(records) != 1 || shape(records[0]) != "change_not_undone" || records[0]["intent"] != nil {
		t.Fatalf("records = %v", records)
	}
}

// An undo that fails once it is announced closes its intent: the outcome
// change_undo_failed names it, and the journal is not marked.
func TestUndoThatFailsAfterItsIntentClosesIt(t *testing.T) {
	t.Parallel()
	f, h := changing(t, changeRules())
	change := made(t, f, "helper_new", `{"name":"Party"}`)
	h.failBack = true
	before := len(f.records(t))

	if err := f.gate.Undo(context.Background(), change.ID, changes.Admin{ID: "admin-1"}); err == nil {
		t.Fatal("the failing undo reported success")
	}

	records := f.records(t)[before:]
	if len(records) != 2 {
		t.Fatalf("records = %v, want intent and outcome", records)
	}
	if got := []string{shape(records[0]), shape(records[1])}; !slices.Equal(got, []string{"change_undone/intent", "change_undo_failed"}) ||
		records[1]["intent"] != records[0]["seq"] {
		t.Fatalf("records = %v", records)
	}
	if got, _ := f.journal.Get(change.ID); got.Undone != nil {
		t.Fatalf("a failed undo marked the journal: %+v", got.Undone)
	}
}

// forgetting is a gate over one standing automation that Home Assistant
// no longer holds, editor and entity, with its audit log wrapped.
func forgetting(t *testing.T, wrap func(gate.Appender) gate.Appender) (*gate.Gate, *audit.Log, *changes.Journal, string) {
	t.Helper()
	log, journal, ids := standingAutomations(t, "first")
	h := &home{labels: map[string][]string{}, platform: map[string]string{}, unique: map[string]string{}}
	g := gate.New(gate.Config{
		End:   endNone,
		Audit: wrap(log), Core: &editorGone{home: h, asked: map[string]int{}}, Tools: catalog.All(), Timeout: 5 * time.Second,
		Journal: journal, Rules: &testRules{set: defaultRules()}, App: testSlug,
	})
	return g, log, journal, ids[0]
}

// logged returns the log's records, oldest first.
func logged(t *testing.T, log *audit.Log) []audit.Record {
	t.Helper()
	page, err := log.Read(context.Background(), 0, 100, audit.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	slices.Reverse(page.Records)
	return page.Records
}

// A forget sends nothing to Home Assistant, but it marks the journal, and
// a mark is announced before it is made: whose intent the audit log does
// not take, nothing is forgotten, and the one record says why. The
// control: the same log taking every entry forgets, as a pair whose
// outcome names its intent, and the journal's mark names it too.
func TestForgetMarksNothingWhenItsIntentCannotBeAppended(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		when func(*audit.Entry) bool
	}{{"intent refused", intents}, {"control", none}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wrap, _ := refuse(tc.when)
			g, log, journal, id := forgetting(t, wrap)

			ids, err := g.Forget(context.Background(), id, changes.Admin{ID: "admin-1"})

			records := logged(t, log)
			got, _ := journal.Get(id)
			if tc.name == "control" {
				if err != nil || len(ids) != 1 || len(records) != 2 {
					t.Fatalf("forget: %v, ids %v, records %+v", err, ids, records)
				}
				intent, outcome := records[0], records[1]
				if intent.Event != "change_forgotten" || intent.Phase != audit.PhaseIntent || string(intent.Arguments) != `{"change":"`+id+`"}` ||
					intent.Approver != "admin-1" {
					t.Fatalf("intent = %+v", intent)
				}
				if outcome.Event != "change_forgotten" || outcome.Phase != "" || outcome.Intent != intent.Seq || outcome.Arguments != nil {
					t.Fatalf("outcome = %+v, intent seq %d", outcome, intent.Seq)
				}
				if got.Forgotten == nil || got.Forgotten.Intent != intent.Seq {
					t.Fatalf("journal's mark = %+v, want intent %d", got.Forgotten, intent.Seq)
				}
				return
			}
			if !errors.Is(err, gate.ErrNotAnnounced) || ids != nil || got.Forgotten != nil {
				t.Fatalf("forget: %v, ids %v, journal %+v", err, ids, got.Forgotten)
			}
			if len(records) != 1 || records[0].Event != "change_not_forgotten" || records[0].Phase != "" || records[0].Intent != 0 ||
				!strings.Contains(records[0].Result, "disk full") {
				t.Fatalf("records = %+v, want one change_not_forgotten", records)
			}
		})
	}
}

// failingForget is a journal whose forget fails as a full disk does.
type failingForget struct{ gate.Journal }

func (failingForget) Forget(context.Context, string, changes.Admin, uint64) ([]string, error) {
	return nil, errors.New("disk full")
}

// A forget the journal refuses once it is announced closes its intent:
// the outcome change_not_forgotten names it.
func TestForgetThatFailsAfterItsIntentClosesIt(t *testing.T) {
	t.Parallel()
	log, journal, ids := standingAutomations(t, "first")
	h := &home{labels: map[string][]string{}, platform: map[string]string{}, unique: map[string]string{}}
	g := gate.New(gate.Config{
		End:   endNone,
		Audit: log, Core: &editorGone{home: h, asked: map[string]int{}}, Tools: catalog.All(), Timeout: 5 * time.Second,
		Journal: failingForget{journal}, Rules: &testRules{set: defaultRules()}, App: testSlug,
	})

	if _, err := g.Forget(context.Background(), ids[0], changes.Admin{ID: "admin-1"}); err == nil {
		t.Fatal("the failing forget reported success")
	}

	records := logged(t, log)
	if len(records) != 2 || records[0].Event != "change_forgotten" || records[0].Phase != audit.PhaseIntent ||
		records[1].Event != "change_not_forgotten" || records[1].Intent != records[0].Seq {
		t.Fatalf("records = %+v", records)
	}
}

// An undo or a forget that could not be announced carries the cause
// beside ErrNotAnnounced, for the page to answer by: a log that takes no
// more records, a request gone away.
func TestUndoAndForgetNameTheirCauseWhenNotAnnounced(t *testing.T) {
	t.Parallel()
	for _, cause := range []error{
		fmt.Errorf("%w: sync audit log: input/output error", audit.ErrFailed),
		fmt.Errorf("append audit entry: %w", context.Canceled),
	} {
		want := audit.ErrFailed
		if errors.Is(cause, context.Canceled) {
			want = context.Canceled
		}

		wrap, r := refuse(undoIntents)
		r.err = cause
		f, _ := changingLogged(t, wrap, changeRules())
		change := made(t, f, "helper_set", setGuest)
		err := f.gate.Undo(context.Background(), change.ID, changes.Admin{ID: "admin-1"})
		if !errors.Is(err, gate.ErrNotAnnounced) || !errors.Is(err, want) {
			t.Errorf("undo: %v, want ErrNotAnnounced and %v", err, want)
		}

		wrap, r = refuse(intents)
		r.err = cause
		g, _, _, id := forgetting(t, wrap)
		_, err = g.Forget(context.Background(), id, changes.Admin{ID: "admin-1"})
		if !errors.Is(err, gate.ErrNotAnnounced) || !errors.Is(err, want) {
			t.Errorf("forget: %v, want ErrNotAnnounced and %v", err, want)
		}
	}
}
