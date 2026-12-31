// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// errDeadline is how a request ends whose answer the gate's timeout cut: it
// went to Home Assistant, and Home Assistant may have carried it out.
var errDeadline = fmt.Errorf("read answer: %w", context.DeadlineExceeded)

// lightReadFirst is a control tool that reads the states before it turns
// the kitchen light on, so that a test can fail the read before the write.
func lightReadFirst() catalog.Tool {
	return catalog.Tool{
		Name: "light_read_first", Tier: catalog.R1, Class: rules.Control,
		Subjects: catalog.Subjects{Source: catalog.SourceNamed, Of: rules.TargetEntity, Named: func(json.RawMessage) ([]string, error) {
			return []string{"light.kitchen"}, nil
		}},
		Endpoints: []catalog.Endpoint{catalog.Command("config/label_registry/list"), catalog.Service("light", "turn_on")},
		Act: func(json.RawMessage, catalog.Facts) (catalog.Action, error) {
			return catalog.Action{Sentence: phrase.Sentence{Form: phrase.Run, Object: "light_read_first"}, Entities: []string{"light.kitchen"}}, nil
		},
		Handler: func(ctx context.Context, core catalog.Core, _ json.RawMessage) (json.RawMessage, error) {
			var labels []map[string]any // wire-decoded JSON, as the label registry answers
			if err := core.Call(ctx, "config/label_registry/list", nil, &labels); err != nil {
				return nil, fmt.Errorf("config/label_registry/list: %w", err)
			}
			params := map[string]any{"domain": "light", "service": "turn_on", "target": map[string]any{"entity_id": []string{"light.kitchen"}}}
			if err := core.Call(ctx, "call_service", params, nil); err != nil {
				return nil, fmt.Errorf("call_service: %w", err)
			}
			return json.RawMessage(`{"called":"light.turn_on"}`), nil
		},
	}
}

// approved calls tool with args once, approves the request it waits on and
// calls it again: the outcome of the call that ran.
func approved(t *testing.T, f *fixture, tool, args string) gate.Outcome {
	t.Helper()
	if out := f.call(t, localClient, tool, args); !out.Waiting {
		t.Fatalf("%s did not wait for an approval: %+v", tool, out)
	}
	f.decide(t, true)
	return f.call(t, localClient, tool, args)
}

// closesItsIntent fails unless the record is an outcome whose intent is the
// announced intent of the same tool.
func closesItsIntent(t *testing.T, records []map[string]any, outcome map[string]any) {
	t.Helper()
	seq, ok := outcome["intent"].(float64)
	if !ok || seq < 1 || int(seq) > len(records) {
		t.Fatalf("the outcome names no intent: %v", outcome)
	}
	if intent := records[int(seq)-1]; intent["phase"] != audit.PhaseIntent || intent["tool"] != outcome["tool"] {
		t.Fatalf("the outcome's intent %v is not the call's announced intent: %v", seq, intent)
	}
}

// A control write that went to Home Assistant and got no answer may have
// been carried out: its outcome is recorded as unknown, closing its intent,
// never as an error. The controls end in an error: Home Assistant's own
// refusal, a request that never left, and a read that failed before
// anything was written.
func TestAWriteWhoseAnswerIsLostIsRecordedUnknown(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, tool, command string
		lost                lostAnswer
		event, result       string
	}{
		{"answer lost", "light_turn_on", "call_service", lostAnswer{err: errDeadline, carried: true}, audit.EventOutcomeUnknown, "unknown: "},
		{"no such service", "light_turn_on", "call_service", lostAnswer{err: &hacore.CommandError{Code: "not_found", Message: "refused"}}, "tool_call", "error: "},
		{"the service raised", "light_turn_on", "call_service", lostAnswer{err: &hacore.CommandError{Code: "home_assistant_error", Message: "no confirmation"}, carried: true}, audit.EventOutcomeUnknown, "unknown: "},
		{"the service timed out", "light_turn_on", "call_service", lostAnswer{err: &hacore.CommandError{Code: "timeout", Message: "Timeout"}, carried: true}, audit.EventOutcomeUnknown, "unknown: "},
		{"a validation inside the service", "light_turn_on", "call_service", lostAnswer{err: &hacore.CommandError{Code: "service_validation_error", Message: "Validation error"}, carried: true}, audit.EventOutcomeUnknown, "unknown: "},
		{"a schema inside the service", "light_turn_on", "call_service", lostAnswer{err: &hacore.CommandError{Code: "invalid_format", Message: "extra keys"}, carried: true}, audit.EventOutcomeUnknown, "unknown: "},
		{"never sent", "light_turn_on", "call_service", lostAnswer{err: fmt.Errorf("connect: %w: refused", hacore.ErrNotSent)}, "tool_call", "error: "},
		{"a read fails before the write", "light_read_first", "config/label_registry/list", lostAnswer{err: errDeadline}, "tool_call", "error: "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, defaultRules(), lightReadFirst())
			f.home.loseAnswer(tc.command, tc.lost)

			out := approved(t, &f, tc.tool, kitchenOn)

			records := f.records(t)
			last := records[len(records)-1]
			if last["event"] != tc.event || !strings.HasPrefix(fmt.Sprint(last["result"]), tc.result) || out.Output != nil {
				t.Fatalf("record = %v, want event %s, result %q…; outcome %+v", last, tc.event, tc.result, out)
			}
			closesItsIntent(t, records, last)
		})
	}
}

// labelOther is a change of the label other, which no rule of the tests
// names.
const labelOther = `{"label_id":"other","name":"Others"}`

// A configuration change whose write went to Home Assistant and got no
// answer may have been made: the journal keeps it as made and unconfirmed,
// never as failed, and the record says unknown and names the change. An
// undo then takes it back where Home Assistant holds what the change asked
// for, and is refused where it holds the state before, for the change did
// not land and the state after could not be read either. The control:
// Home Assistant's own refusal is a failed change and an error.
func TestAChangeWhoseAnswerIsLostIsKeptForUndoNotFailed(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		lost lostAnswer
		// unknown is whether the outcome is unknown; undo, the undo's
		// error, where it is tried.
		unknown bool
		undo    error
	}{
		{"carried out", lostAnswer{err: errDeadline, carried: true}, true, nil},
		{"not carried out, connection gone", lostAnswer{err: errDeadline, breaks: true}, true, gate.ErrChangedSince},
		{"refused by home assistant", lostAnswer{err: &hacore.CommandError{Code: "invalid_format", Message: "refused"}}, false, nil},
		{"refused by the registry", lostAnswer{err: &hacore.CommandError{Code: "invalid_info", Message: "refused"}}, false, nil},
		{"an error after the write", lostAnswer{err: &hacore.CommandError{Code: "unknown_error", Message: "boom"}, carried: true}, true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f, _ := registries(t, registryRules())
			f.home.loseAnswer("config/label_registry/update", tc.lost)

			out := approved(t, f, "label_update", labelOther)

			f.home.answerAgain()
			journal := f.journal.List()
			if len(journal) != 1 {
				t.Fatalf("journal = %+v", journal)
			}
			change := journal[0]
			records := f.records(t)
			last := records[len(records)-1]
			result := fmt.Sprint(last["result"])
			if !tc.unknown {
				if change.Failed == "" || change.Unconfirmed != "" || last["event"] != "tool_call" || !strings.HasPrefix(result, "error: ") {
					t.Fatalf("a refused change: journal %+v, record %v", change, last)
				}
				return
			}
			if change.Failed != "" || change.Unconfirmed == "" || last["event"] != audit.EventOutcomeUnknown ||
				!strings.HasPrefix(result, "unknown: ") || !strings.Contains(result, "; change "+change.ID) || out.Output == nil {
				t.Fatalf("a change whose answer was lost: journal %+v, record %v, outcome %+v", change, last, out)
			}
			closesItsIntent(t, records, last)

			_, err := f.gate.UndoReport(context.Background(), change.ID, changes.Admin{ID: "admin-1", Name: "Admin"})
			if !errors.Is(err, tc.undo) || (tc.undo == nil && err != nil) {
				t.Fatalf("undo = %v, want %v", err, tc.undo)
			}
			undone, _ := f.journal.Get(change.ID)
			if (undone.Undone != nil) != (tc.undo == nil) {
				t.Fatalf("after the undo: %+v", undone)
			}
			if tc.undo == nil && !strings.Contains(f.home.updates[len(f.home.updates)-1], `"name":"other"`) {
				t.Fatalf("the undo did not write the name back: %v", f.home.updates)
			}
		})
	}
}

// The client is told that a write whose answer was lost may have been
// carried out: a control call in its message, a configuration change in
// its output.
func TestTheClientIsToldAnUnknownWriteMayHaveBeenMade(t *testing.T) {
	t.Parallel()
	control := newFixture(t, defaultRules())
	control.home.loseAnswer("call_service", lostAnswer{err: errDeadline, carried: true})
	if out := approved(t, &control, "light_turn_on", kitchenOn); !strings.Contains(out.Message, "may have been carried out") {
		t.Fatalf("a control call whose answer was lost tells the client %q", out.Message)
	}

	raised := newFixture(t, defaultRules())
	raised.home.loseAnswer("call_service", lostAnswer{err: &hacore.CommandError{Code: "home_assistant_error", Message: "no confirmation"}, carried: true})
	if out := approved(t, &raised, "light_turn_on", kitchenOn); !strings.Contains(out.Message, "may have been carried out") ||
		!strings.Contains(out.Message, "reported an error") || strings.Contains(out.Message, "did not answer") {
		t.Fatalf("a control call the service raised an error for tells the client %q", out.Message)
	}

	f, _ := registries(t, registryRules())
	f.home.loseAnswer("config/label_registry/update", lostAnswer{err: errDeadline, carried: true})
	out := approved(t, f, "label_update", labelOther)
	var told struct {
		Data struct {
			Unknown string `json:"unknown"`
		} `json:"data"`
	}
	if err := json.Unmarshal(out.Output, &told); err != nil || !strings.Contains(told.Data.Unknown, "may have been carried out") {
		t.Fatalf("a change whose answer was lost tells the client %s (%v)", out.Output, err)
	}
}

// An undo whose write went to Home Assistant and got no answer may have
// been made: it is recorded as unknown and the change is not marked
// undone. The control: Home Assistant's own refusal is an undo failed.
func TestAnUndoWhoseAnswerIsLostIsRecordedUnknown(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		lost  lostAnswer
		event string
	}{
		{"answer lost", lostAnswer{err: errDeadline, carried: true}, audit.EventOutcomeUnknown},
		{"refused by home assistant", lostAnswer{err: &hacore.CommandError{Code: "invalid_format", Message: "refused"}}, "change_undo_failed"},
		{"an error after the write", lostAnswer{err: &hacore.CommandError{Code: "unknown_error", Message: "boom"}, carried: true}, audit.EventOutcomeUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f, _ := registries(t, registryRules())
			change := made(t, f, "label_update", labelOther)
			f.home.loseAnswer("config/label_registry/update", tc.lost)

			if _, err := f.gate.UndoReport(context.Background(), change.ID, changes.Admin{ID: "admin-1", Name: "Admin"}); err == nil {
				t.Fatal("an undo without an answer reported success")
			}

			records := f.records(t)
			last := records[len(records)-1]
			if last["event"] != tc.event {
				t.Fatalf("record of the undo = %v, want event %s", last, tc.event)
			}
			closesItsIntent(t, records, last)
			if after, _ := f.journal.Get(change.ID); after.Undone != nil {
				t.Fatalf("the change is marked undone: %+v", after)
			}
		})
	}
}

// created is a creation whose Apply ends the call's context once it has
// written, as a stop or the call's deadline does; its read-back and its
// state after honour the context they are given, as a request to Home
// Assistant does.
type created struct {
	mu      sync.Mutex
	objects map[string]string
	end     context.CancelFunc
}

func (c *created) has(object string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.objects[object]
	return ok
}

func (c *created) tool() catalog.Tool {
	const object = "input_boolean.late"
	return catalog.Tool{
		Name: "helper_late", Tier: catalog.R2, Kind: catalog.KindHelper, Class: rules.Configure(string(catalog.KindHelper)),
		Subjects: catalog.Subjects{Source: catalog.SourceCreated, Creates: "input_boolean"},
		Plan: func(context.Context, catalog.Core, json.RawMessage) (catalog.Change, error) {
			return catalog.Change{
				Sentence: phrase.Sentence{Form: phrase.Run, Object: "create late"}, After: json.RawMessage(`{"name":"Late"}`),
				Apply: func(context.Context, catalog.Core) (string, json.RawMessage, error) {
					c.mu.Lock()
					defer c.mu.Unlock()
					c.objects[object] = `{"name":"Late"}`
					c.end()
					return object, json.RawMessage(`{}`), nil
				},
				Left: func(ctx context.Context, _ catalog.Core, object string) (json.RawMessage, error) {
					if err := ctx.Err(); err != nil {
						return nil, err
					}
					c.mu.Lock()
					defer c.mu.Unlock()
					return json.RawMessage(c.objects[object]), nil
				},
				Restored: func(ctx context.Context, _ catalog.Core, _ string) ([]string, error) {
					return nil, ctx.Err()
				},
			}, nil
		},
		Revert: func(_ context.Context, _ catalog.Core, rec catalog.Recorded) (catalog.Change, error) {
			c.mu.Lock()
			defer c.mu.Unlock()
			return catalog.Change{
				Sentence: phrase.Sentence{Form: phrase.Run, Object: "take_back"}, Object: rec.Object, Before: json.RawMessage(c.objects[rec.Object]),
				Apply: func(context.Context, catalog.Core) (string, json.RawMessage, error) {
					c.mu.Lock()
					defer c.mu.Unlock()
					delete(c.objects, rec.Object)
					return rec.Object, json.RawMessage(`{}`), nil
				},
			}, nil
		},
	}
}

// A creation whose call ends after its write was made is read back on a
// context of its own: it is not taken back as unreadable, it stays made,
// and the journal holds the state it left.
func TestACreationWhoseCallEndsAfterItsWriteIsNotTakenBack(t *testing.T) {
	t.Parallel()
	c := &created{objects: map[string]string{}}
	f, _ := changingLogged(t, nil, changeRules(), c.tool())
	if out := f.call(t, localClient, "helper_late", `{}`); !out.Waiting {
		t.Fatalf("first call = %+v", out)
	}
	f.decide(t, true)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c.end = cancel

	out, err := f.gate.Call(ctx, localClient, "helper_late", json.RawMessage(`{}`))
	if err != nil {
		t.Fatal(err)
	}

	journal := f.journal.List()
	if !c.has("input_boolean.late") || len(journal) != 1 || journal[0].Undone != nil || string(journal[0].Left) != `{"name":"Late"}` ||
		!out.Allowed || out.Output == nil {
		t.Fatalf("a creation whose call ended after the write: present %t, journal %+v, outcome %+v", c.has("input_boolean.late"), journal, out)
	}
}

// Home Assistant's REST editors validate before they store and answer such
// a refusal with a status of 4xx; a status of 5xx is an error on the way,
// which does not say that nothing was stored.
func TestOnlyAStatusThatRefusesSaysThatNothingWasWritten(t *testing.T) {
	t.Parallel()
	for status, want := range map[int]bool{
		http.StatusBadRequest: false, http.StatusUnauthorized: false, http.StatusNotFound: false,
		http.StatusInternalServerError: true, http.StatusBadGateway: true, http.StatusGatewayTimeout: true,
	} {
		if got := gate.LeavesOpen("", &hacore.StatusError{Method: http.MethodPost, Path: "/api/config/scene/config/k", Status: status}); got != want {
			t.Errorf("status %d leaves the write open = %t, want %t", status, got, want)
		}
	}
}
