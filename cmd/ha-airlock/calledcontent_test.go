// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"net/http"
	"strings"
	"testing"
)

// callX is a step that calls script.x, which the gate follows (ADR 0029).
var callX = map[string]any{"action": "script.turn_on", "target": map[string]any{"entity_id": "script.x"}}

// setCallee registers script.x as Core's script integration does, in the
// list the entries are answered from, running the steps.
func (r *running) setCallee(t *testing.T, steps ...map[string]any) {
	t.Helper()
	config := scriptConfig(t, steps...)
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	list := r.home.CoreResults["config/entity_registry/list"]
	if !strings.Contains(list, `"entity_id":"script.x"`) {
		entry := sceneEntity("script.x", "script", "null", "null", "null", "airlock")
		r.home.CoreResults["config/entity_registry/list"] = strings.TrimSuffix(list, "]") + "," + entry + "]"
	}
	r.home.Scripts["x"] = config
}

// A script or an automation that calls script.x is decided by what
// script.x does, on the server as main builds it (ADR 0029): what script.x
// acts on is decided for control as if the run acted on it itself. A
// denied entity there refuses the run, which the client is not told; a
// lock there makes the run wait for the owner, who is shown the lock; a
// script.x that cannot be read whole, or that calls the run back, makes it
// wait as not read whole. A client of the remote profile is refused all
// three, and nothing waits for it. The control: script.x acting on an
// allowed entity runs at once for both profiles.
func TestServedRunOfAScriptCallingAScriptIsDecidedByTheCalledContent(t *testing.T) {
	t.Parallel()
	template := map[string]any{"action": "light.turn_on", "target": map[string]any{"entity_id": "{{ 'light.unmatched' }}"}}
	for _, k := range runKinds() {
		t.Run(k.tool, func(t *testing.T) {
			t.Parallel()
			r, local, remote := startContentRunServer(t)
			k.store(r, k.config(t, callX))
			r.setCallee(t, turnOn("light.unmatched"))
			for _, token := range []string{local, remote} {
				if text, isError := r.callToolWith(t, token, k.tool, k.args()); isError || strings.HasPrefix(text, "NOT RUN YET") {
					t.Fatalf("control: isError %t: %s", isError, text)
				}
			}
			sent := k.sent(r)

			r.setCallee(t, turnOn("light.denied"))
			for _, token := range []string{local, remote} {
				text, isError := r.callToolWith(t, token, k.tool, k.args())
				decision, _, result := r.lastRecord(t, k.tool)
				if !isError || decision != "deny" || !strings.Contains(result, "light.denied") || strings.Contains(text, "light.denied") {
					t.Fatalf("denied in the callee: isError %t, recorded %q %q, told %q", isError, decision, result, text)
				}
			}

			for name, steps := range map[string][]map[string]any{
				"a lock":      {step("lock.unlock", "lock.x", nil)},
				"unread":      {template},
				"a cycle":     {step(k.service, k.entity, nil)},
				"lock behind": {turnOn("light.unmatched"), step("lock.unlock", "lock.x", nil)},
			} {
				r.setCallee(t, steps...)
				text, isError := r.callToolWith(t, remote, k.tool, k.args())
				if decision, _, _ := r.lastRecord(t, k.tool); !isError || decision != "remote_profile" || len(r.approvals(t)) != 0 {
					t.Fatalf("%s, remote: isError %t, recorded %q: %s", name, isError, decision, text)
				}
				if text, _ := r.callToolWith(t, local, k.tool, k.args()); !strings.HasPrefix(text, "NOT RUN YET") {
					t.Fatalf("%s, local does not wait: %s", name, text)
				}
				waiting := r.approvals(t)
				if len(waiting) != 1 {
					t.Fatalf("%s: waiting %+v", name, waiting)
				}
				unread := strings.Contains(waiting[0].Summary, "cannot read everything it does")
				lock := strings.Contains(string(waiting[0].Entities), `{"id":"lock.x"`)
				if strings.HasPrefix(name, "a lock") || name == "lock behind" {
					if unread || !lock {
						t.Fatalf("%s: the page shows %+v", name, waiting)
					}
				} else if !unread {
					t.Fatalf("%s: the page shows %+v", name, waiting)
				}
				if got := r.decide(t, waiting[0].ID, false); got.status != http.StatusOK {
					t.Fatalf("deny: status %d: %s", got.status, got.body)
				}
			}
			if n := k.sent(r); n != sent {
				t.Fatalf("a refused or waiting run was sent: %d calls, want %d", n, sent)
			}
		})
	}
}

// An approval of a run binds what every callee does (ADR 0029, N8):
// script.x changed after the approval, though only in its alias, so that
// neither the entities nor why the run waits change, the run waits again
// and nothing is sent; set back to what was approved, it runs.
func TestServedCalledContentChangedAfterApprovalWaitsAgain(t *testing.T) {
	t.Parallel()
	for _, k := range runKinds() {
		t.Run(k.tool, func(t *testing.T) {
			t.Parallel()
			r, local, _ := startContentRunServer(t)
			k.store(r, k.config(t, callX))
			r.setCallee(t, step("lock.unlock", "lock.x", nil))
			approved := r.storedCallee()
			if text, _ := r.callToolWith(t, local, k.tool, k.args()); !strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("does not wait: %s", text)
			}
			waiting := r.approvals(t)
			if len(waiting) != 1 {
				t.Fatalf("waiting %+v", waiting)
			}
			if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
				t.Fatalf("approve: status %d: %s", got.status, got.body)
			}
			r.putCallee(strings.Replace(approved, `"alias":"Evening"`, `"alias":"Late"`, 1))
			if text, _ := r.callToolWith(t, local, k.tool, k.args()); !strings.HasPrefix(text, "NOT RUN YET") || k.sent(r) != 0 {
				t.Fatalf("an approval for another callee ran: sent %d: %s", k.sent(r), text)
			}
			r.putCallee(approved)
			if text, isError := r.callToolWith(t, local, k.tool, k.args()); isError || strings.HasPrefix(text, "NOT RUN YET") || k.sent(r) != 1 {
				t.Fatalf("the approved callee: isError %t, sent %d: %s", isError, k.sent(r), text)
			}
		})
	}
}

// An approval of a write is for what the configuration calls as the owner
// was shown it: script.x changed after the approval, the write waits again
// and nothing is written; set back to what was approved, it is written.
func TestServedCalledContentChangedAfterAWritesApprovalWaitsAgain(t *testing.T) {
	t.Parallel()
	r, token := startScriptServer(t, map[string]string{}, nil)
	r.setCallee(t, turnOn("light.allowed"))
	approved := r.storedCallee()
	way := scriptWays(t, callX)[0]
	if text, _ := r.callToolWith(t, token, way.tool, way.args); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("does not wait: %s", text)
	}
	r.approve(t, r.approvals(t)[0].ID)
	r.setCallee(t, turnOn("light.allowed"), turnOn("light.allowed"))
	text, _ := r.callToolWith(t, token, way.tool, way.args)
	if waiting := r.approvals(t); !strings.HasPrefix(text, "NOT RUN YET") || len(r.scriptPosts()) != 0 || len(waiting) != 1 {
		t.Fatalf("an approval for another callee wrote %d scripts, %d wait: %s", len(r.scriptPosts()), len(waiting), text)
	}
	r.putCallee(approved)
	if text, isError := r.callToolWith(t, token, way.tool, way.args); isError || strings.HasPrefix(text, "NOT RUN YET") || len(r.scriptPosts()) != 1 {
		t.Fatalf("the approved callee: isError %t, %d written: %s", isError, len(r.scriptPosts()), text)
	}
}

// storedCallee is what script.x runs now.
func (r *running) storedCallee() string {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	return r.home.Scripts["x"]
}

// putCallee replaces what script.x runs.
func (r *running) putCallee(config string) {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	r.home.Scripts["x"] = config
}

// A script written to call script.x is decided by what script.x does
// (ADR 0029, N7): a script.x that cannot be read whole, that acts on a
// lock or on a denied entity, refuses the write before anything waits or
// is written, and the client is told the place of the call where it gave
// it, never what script.x holds. The control: a script.x acting on an
// allowed entity lets the write wait for the owner, who is shown that
// entity.
func TestServedWriteCallingAnUnreadScriptIsRefused(t *testing.T) {
	t.Parallel()
	template := map[string]any{"action": "light.turn_on", "target": map[string]any{"entity_id": "{{ 'light.allowed' }}"}}
	for name, c := range map[string]struct {
		callee           map[string]any
		decision, reason string
	}{
		"unread": {template, "content_refused", "what it calls cannot be read whole: script.x: "},
		"a lock": {step("lock.unlock", "lock.x", nil), "lock_minimum", "never named by configuration that acts"},
		"denied": {turnOn("light.denied"), "deny", "deny-denied"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startScriptServer(t, map[string]string{}, nil)
			r.setCallee(t, turnOn("light.allowed"))
			ways := scriptWays(t, callX)
			if text, _ := r.callToolWith(t, accessToken, ways[0].tool, ways[0].args); !strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("control: %s", text)
			}
			waiting := r.approvals(t)
			if len(waiting) != 1 || !strings.Contains(string(waiting[0].Entities), `{"id":"light.allowed"`) {
				t.Fatalf("control: the page shows %+v", waiting)
			}
			if got := r.decide(t, waiting[0].ID, false); got.status != http.StatusOK {
				t.Fatalf("deny: status %d: %s", got.status, got.body)
			}

			r.setCallee(t, c.callee)
			for _, way := range ways {
				r.putScript("evening", way.stored)
				text, isError := r.callToolWith(t, accessToken, way.tool, way.args)
				r.refusedScript(t, way.name, way.tool, way.stored, c.decision, "sequence[0].target.entity_id", c.reason, text, isError, way.named)
				if strings.Contains(text, "light.") || strings.Contains(text, "lock.x") {
					t.Errorf("%s: the client is told what script.x holds: %s", way.name, text)
				}
			}
		})
	}
}

// What ha-airlock wrote is decided on the page by what it calls as well
// (ADR 0029, N7): a script written to call script.x is listed allowed
// with what script.x acts on; once script.x acts on a denied entity, the
// same listing flags it at the place of the call.
func TestServedWrittenScriptIsFlaggedByWhatItCalls(t *testing.T) {
	t.Parallel()
	r, accessToken := startScriptServer(t, map[string]string{"evening": scriptConfig(t, callX)}, nil)
	r.setCallee(t, turnOn("light.allowed"))
	if text, isError := r.writeServed(t, accessToken, "script_update", map[string]any{"entity_id": "script.evening", "name": "Late"}); isError {
		t.Fatalf("the served write failed: %s", text)
	}
	item := r.oneWritten(t)
	if item.State != "allowed" || !strings.Contains(strings.Join(uses(item), ";"), "light.allowed control") {
		t.Fatalf("after the write: %+v, entities %v", item, uses(item))
	}
	r.setCallee(t, turnOn("light.denied"))
	item = r.oneWritten(t)
	if item.State != "flagged" || item.Decision != "deny" || item.Place != "sequence[0].target.entity_id" {
		t.Fatalf("after script.x changed: %+v, want flagged at the call", item)
	}
}
