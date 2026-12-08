// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"unicode/utf8"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// refusing is an audit log that refuses the entries when selects and
// appends every other one to the log it wraps.
type refusing struct {
	gate.Appender
	when    func(*audit.Entry) bool
	refused atomic.Int32
	// err is what a refusal returns; nil is a full disk.
	err error
}

func (r *refusing) Append(ctx context.Context, entry audit.Entry) (audit.Receipt, error) {
	if r.when(&entry) {
		r.refused.Add(1)
		if r.err != nil {
			return audit.Receipt{}, r.err
		}
		return audit.Receipt{}, errors.New("disk full")
	}
	return r.Appender.Append(ctx, entry)
}

// refuse returns a wrap for newLoggedFixture that refuses what when
// selects, and the wrapper, to count what it refused.
func refuse(when func(*audit.Entry) bool) (func(gate.Appender) gate.Appender, *refusing) {
	r := &refusing{when: when}
	return func(log gate.Appender) gate.Appender { r.Appender = log; return r }, r
}

func intents(e *audit.Entry) bool { return e.Phase == audit.PhaseIntent }

// none refuses nothing: the control of a fixture that refuses.
func none(*audit.Entry) bool { return false }

// An approved action whose intent the audit log does not take is not sent:
// Home Assistant sees no service call, the call ends with one record that
// says why, and the approval is used up. The control: the same log taking
// every entry lets the action through.
func TestActionIsNotSentWhenItsIntentCannotBeAppended(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		when  func(*audit.Entry) bool
		calls int
	}{{"intent refused", intents, 0}, {"control", none, 1}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wrap, log := refuse(tc.when)
			f := newLoggedFixture(t, wrap, defaultRules())
			f.call(t, localClient, "light_turn_on", kitchenOn)
			f.decide(t, true)

			out := f.call(t, localClient, "light_turn_on", kitchenOn)

			if got := len(f.home.called()); got != tc.calls {
				t.Fatalf("services called = %d, want %d; outcome %+v", got, tc.calls, out)
			}
			if tc.calls == 1 {
				return
			}
			if out.Allowed || out.Output != nil || !strings.Contains(out.Message, "did not run") || log.refused.Load() != 1 {
				t.Fatalf("outcome = %+v, %d refused", out, log.refused.Load())
			}
			records := f.records(t)
			last := records[len(records)-1]
			if last["result"] != "refused: the write could not be announced in the audit log" || last["phase"] != nil ||
				last["intent"] != nil || last["approver"] != "admin-1" {
				t.Fatalf("record of the call = %v", last)
			}
			if again := f.call(t, localClient, "light_turn_on", kitchenOn); !again.Waiting {
				t.Fatalf("the approval was not used up: %+v", again)
			}
		})
	}
}

// An approved change whose intent the audit log does not take is neither
// journalled nor made. The control: the same log taking every entry.
func TestChangeIsNotMadeOrJournalledWhenItsIntentCannotBeAppended(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		when func(*audit.Entry) bool
		made bool
	}{{"intent refused", intents, false}, {"control", none, true}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wrap, _ := refuse(tc.when)
			f, h := changingLogged(t, wrap, changeRules())
			f.call(t, localClient, "helper_set", setGuest)
			f.decide(t, true)

			out := f.call(t, localClient, "helper_set", setGuest)

			made := h.state("input_boolean.guest") == `{"name":"Visitors"}`
			if journalled := len(f.journal.List()); made != tc.made || journalled != map[bool]int{true: 1, false: 0}[tc.made] {
				t.Fatalf("made = %t, journalled %d; outcome %+v", made, journalled, out)
			}
			if tc.made {
				return
			}
			if out.Allowed || !strings.Contains(out.Message, "was not made") {
				t.Fatalf("outcome = %+v", out)
			}
			if again := f.call(t, localClient, "helper_set", setGuest); !again.Waiting {
				t.Fatalf("the approval was not used up: %+v", again)
			}
		})
	}
}

// A log that takes nothing at all: the write is not made, and the call
// returns an error because not even its refusal could be recorded.
func TestNothingIsSentWhenTheLogRefusesEveryAppend(t *testing.T) {
	t.Parallel()
	wrap, _ := refuse(func(*audit.Entry) bool { return true })
	f := newLoggedFixture(t, wrap, with(defaultRules()[:1], rules.Allow, rules.Control))

	out, err := f.gate.Call(context.Background(), localClient, "probe_R1", nil)

	if err == nil || out.Output != nil || out.Allowed {
		t.Fatalf("outcome = %+v, err %v", out, err)
	}
	if runs := f.runs[catalog.R1].Load(); runs != 0 {
		t.Fatalf("the action ran %d times", runs)
	}
}

// A write leaves two records: the intent, with the arguments, before
// anything is sent, and the outcome, which names the intent by its
// sequence number and leaves the arguments to it. A change's journal entry
// names the intent too. The control: a read is one record with neither.
func TestOutcomeNamesItsIntentAndTheChangeCarriesIt(t *testing.T) {
	t.Parallel()
	pair := func(t *testing.T, records []map[string]any) {
		t.Helper()
		if len(records) < 2 {
			t.Fatalf("%d records", len(records))
		}
		intent, outcome := records[len(records)-2], records[len(records)-1]
		if intent["phase"] != "intent" || intent["arguments"] == nil || intent["result"] != nil || intent["intent"] != nil {
			t.Fatalf("intent = %v", intent)
		}
		if outcome["intent"] != intent["seq"] || outcome["phase"] != nil || outcome["arguments"] != nil ||
			!strings.HasPrefix(fmt.Sprint(outcome["result"]), "ok: ") || outcome["tool"] != intent["tool"] ||
			outcome["decision"] != intent["decision"] || outcome["rules_hash"] != intent["rules_hash"] {
			t.Fatalf("outcome = %v for intent %v", outcome, intent)
		}
	}
	t.Run("action", func(t *testing.T) {
		t.Parallel()
		f := newFixture(t, with(defaultRules()[:1], rules.Allow, rules.Control))
		if out := f.call(t, localClient, "probe_R1", `{"entity_id":"light.kitchen"}`); !out.Allowed {
			t.Fatalf("outcome = %+v", out)
		}
		pair(t, f.records(t))
	})
	t.Run("change", func(t *testing.T) {
		t.Parallel()
		f, _ := changing(t, changeRules())
		f.call(t, localClient, "helper_set", setGuest)
		f.decide(t, true)
		f.call(t, localClient, "helper_set", setGuest)
		records := f.records(t)
		pair(t, records)
		journal := f.journal.List()
		if len(journal) != 1 || float64(journal[0].Intent) != records[len(records)-2]["seq"] {
			t.Fatalf("journal = %+v, intent %v", journal, records[len(records)-2]["seq"])
		}
	})
	t.Run("read", func(t *testing.T) {
		t.Parallel()
		f := newFixture(t, defaultRules())
		f.call(t, localClient, "probe_R0", `{}`)
		records := f.records(t)
		if len(records) != 1 || records[0]["phase"] != nil || records[0]["intent"] != nil {
			t.Fatalf("records of a read = %v", records)
		}
	})
}

// A creation Home Assistant gave a deleted entry's registration back is
// taken back as a write of its own: its intent and outcome sit inside the
// call's, recorded as an undo by ha-airlock. Where the log does not take
// the take-back's intent, nothing is sent: the creation stays, flagged
// NOT taken back. The control of both: a fresh creation is one pair.
func TestTakeBackIsAnnouncedAsItsOwnPairInsideTheCalls(t *testing.T) {
	t.Parallel()
	takeBacks := func(e *audit.Entry) bool { return e.Phase == audit.PhaseIntent && e.Event == "change_undone" }
	for _, tc := range []struct {
		name     string
		restored []string
		when     func(*audit.Entry) bool
		events   []string
		holds    bool
	}{
		{"taken back", []string{"labels"}, none, []string{"tool_call/intent", "change_undone/intent", "change_undone", "tool_call"}, false},
		{"take-back not announced", []string{"labels"}, takeBacks, []string{"tool_call/intent", "tool_call"}, true},
		{"take-back failed", []string{"labels"}, none, []string{"tool_call/intent", "change_undone/intent", "change_undo_failed", "tool_call"}, true},
		{"control", nil, none, []string{"tool_call/intent", "tool_call"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wrap, _ := refuse(tc.when)
			f, h := changingLogged(t, wrap, changeRules())
			h.restored, h.failBack = tc.restored, tc.name == "take-back failed"
			f.call(t, localClient, "helper_new", `{"name":"Party"}`)
			f.decide(t, true)

			out := f.call(t, localClient, "helper_new", `{"name":"Party"}`)

			if holds := h.state("input_boolean.new") != ""; holds != tc.holds {
				t.Fatalf("Home Assistant holds the creation: %t; outcome %+v", holds, out)
			}
			records := f.records(t)
			events := make([]string, 0, len(records)-2)
			seqOf := map[string]any{}
			for _, r := range records[2:] { // the waiting call and the approval
				event := fmt.Sprint(r["event"])
				if r["phase"] == "intent" {
					seqOf[event] = r["seq"]
					event += "/intent"
				} else if want := seqOf[strings.Replace(event, "change_undo_failed", "change_undone", 1)]; r["intent"] != want {
					t.Fatalf("outcome %v does not name its intent %v", r, want)
				}
				events = append(events, event)
			}
			if fmt.Sprint(events) != fmt.Sprint(tc.events) {
				t.Fatalf("records = %v, want %v", events, tc.events)
			}
			last := fmt.Sprint(records[len(records)-1]["result"])
			id := f.journal.List()[0].ID
			if tc.name == "taken back" || tc.name == "take-back failed" {
				// The intent names the change it takes back, so that one
				// closed as unknown at a start still says which.
				if intent := records[len(records)-3]; fmt.Sprint(intent["arguments"]) != fmt.Sprint(map[string]any{"change": id}) || intent["approver"] != gate.TakenBackBy {
					t.Fatalf("take-back's intent = %v", intent)
				}
			}
			switch tc.name {
			case "taken back":
				if back := records[len(records)-2]; back["approver"] != gate.TakenBackBy || back["result"] != "ok: change "+id+" taken back" {
					t.Fatalf("take-back's outcome = %v", back)
				}
				if mark := f.journal.List()[0].Undone; mark == nil || strconv.FormatUint(mark.Intent, 10) != fmt.Sprint(seqOf["change_undone"]) {
					t.Fatalf("journal's mark = %+v, want the take-back's intent %v", mark, seqOf["change_undone"])
				}
			case "take-back failed":
				back := records[len(records)-2]
				if !strings.HasPrefix(fmt.Sprint(back["result"]), "not undone: change "+id+": ") || !strings.Contains(last, "NOT taken back") {
					t.Fatalf("take-back's outcome = %v, call's result %q", back, last)
				}
			case "take-back not announced":
				journal := f.journal.List()
				if !strings.Contains(last, "NOT taken back: the take-back could not be announced") || len(journal) != 1 || journal[0].Restored == "" {
					t.Fatalf("result %q, journal %+v", last, journal)
				}
			}
		})
	}
}

// Home Assistant's error text goes into an outcome's result, and one of
// its messages can be larger than a line of the log: the result is cut, so
// that the outcome is appended and its intent closed.
func TestOutcomeOfAWriteWhoseErrorIsLargerThanALineIsRecordedCut(t *testing.T) {
	t.Parallel()
	var runs atomic.Int32
	loud := probeTool(catalog.R1, &runs)
	loud.Name = "probe_loud"
	loud.Handler = func(context.Context, catalog.Core, json.RawMessage) (json.RawMessage, error) {
		return nil, errors.New(strings.Repeat("é", 3<<20))
	}
	f := newFixture(t, with(defaultRules()[:1], rules.Allow, rules.Control), loud)

	f.call(t, localClient, "probe_loud", `{}`)

	records := f.records(t)
	outcome := records[len(records)-1]
	result := fmt.Sprint(outcome["result"])
	if outcome["intent"] != records[len(records)-2]["seq"] || len(result) > 64<<10 || !strings.HasSuffix(result, "(cut)") || !utf8.ValidString(result) {
		t.Fatalf("outcome of %d bytes: %.80s…", len(result), result)
	}
}

// A tool of R0 is not announced, so its connection only reads: a write it
// declared does not reach Home Assistant. The control: the same tool's
// declared read passes.
func TestToolOfR0CannotWriteWhatItDeclares(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, command string
		passes        bool
	}{{"write", "input_boolean/update", false}, {"control", "input_boolean/list", true}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var runs atomic.Int32
			tool := probeTool(catalog.R0, &runs)
			tool.Name = "probe_writing_read"
			tool.Endpoints = []catalog.Endpoint{catalog.Command(tc.command)}
			tool.Handler = func(ctx context.Context, core catalog.Core, _ json.RawMessage) (json.RawMessage, error) {
				var out json.RawMessage
				err := core.Call(ctx, tc.command, map[string]string{"input_boolean_id": "guest"}, &out)
				return json.RawMessage(`{}`), err
			}
			f := newFixture(t, defaultRules(), tool)

			out := f.call(t, localClient, "probe_writing_read", `{}`)

			f.home.mu.Lock()
			sent := slices.Contains(f.home.commands, tc.command)
			f.home.mu.Unlock()
			records := f.records(t)
			if sent != tc.passes || len(records) != 1 || (records[0]["decision"] == "undeclared_endpoint") == tc.passes {
				t.Fatalf("sent %t, outcome %+v, records %v", sent, out, records)
			}
		})
	}
}

// Of the REST requests that are not a GET, a tool of R0 sends Core's check
// of the configuration alone (restReadsOnly): another POST it declares is
// refused as a write. The control is the check, which passes the gate (and
// meets this stand-in, which speaks no REST).
func TestToolOfR0PostsOnlyTheConfigurationCheck(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, path, key string
		passes          bool
	}{{"write", "/api/config/scene/config/{key}", "evening", false}, {"check", "/api/config/core/check_config", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var runs atomic.Int32
			tool := probeTool(catalog.R0, &runs)
			tool.Name = "probe_posting_read"
			tool.Endpoints = []catalog.Endpoint{catalog.REST(http.MethodPost, tc.path)}
			tool.Handler = func(ctx context.Context, core catalog.Core, _ json.RawMessage) (json.RawMessage, error) {
				return json.RawMessage(`{}`), core.Do(ctx, http.MethodPost, tc.path, tc.key, nil, nil)
			}
			f := newFixture(t, defaultRules(), tool)

			out := f.call(t, localClient, "probe_posting_read", `{}`)
			records := f.records(t)
			if len(records) != 1 || (records[0]["decision"] == "undeclared_endpoint") == tc.passes {
				t.Fatalf("outcome %+v, records %v", out, records)
			}
		})
	}
}
