// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// tv is the media player of the source tests: registered, with the label
// airlock, controlled under toolsRule (ADR 0030).
const tv = "media_player.living_tv"

// selectOn is a step that selects source on player.
func selectOn(player, source string) map[string]any {
	return map[string]any{"action": "media_player.select_source", "target": map[string]any{"entity_id": player}, "data": map[string]any{"source": source}}
}

// setSources sets the state of tv in what Core answers for get_states:
// sources is its source_list, written as JSON, or "" for no state at all.
func (r *running) setSources(t *testing.T, sources string) {
	t.Helper()
	if sources == "" {
		r.setTV(t, "")
		return
	}
	r.setTV(t, `{"source_list":`+sources+`}`)
}

// setTV sets the state of tv in what Core answers for get_states, with
// the attributes given as a JSON object, or "" for no state at all.
func (r *running) setTV(t *testing.T, attributes string) {
	t.Helper()
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	var states []json.RawMessage
	if raw := r.home.CoreResults["get_states"]; raw != "" {
		if err := json.Unmarshal([]byte(raw), &states); err != nil {
			t.Fatal(err)
		}
	}
	kept := states[:0]
	for _, s := range states {
		var state struct {
			EntityID string `json:"entity_id"`
		}
		if json.Unmarshal(s, &state) == nil && state.EntityID != tv {
			kept = append(kept, s)
		}
	}
	if attributes != "" {
		kept = append(kept, json.RawMessage(`{"entity_id":"`+tv+`","state":"on","attributes":`+attributes+`}`))
	}
	out, err := json.Marshal(kept)
	if err != nil {
		t.Fatal(err)
	}
	r.home.CoreResults["get_states"] = string(out)
}

// unlistedMarks returns the entities of a waiting call that the page
// marks as selecting a source the player does not list.
func unlistedMarks(t *testing.T, call waitingCall) []string {
	t.Helper()
	var entities []struct {
		ID       string `json:"id"`
		Unlisted bool   `json:"unlisted"`
	}
	if err := json.Unmarshal(call.Entities, &entities); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entities {
		if e.Unlisted {
			out = append(out, e.ID)
		}
	}
	return out
}

// A script or an automation that selects a source the player lists runs
// by the rules, for both profiles, on the server as main builds it (ADR
// 0030). One that selects a source the player does not list waits for the
// owner, who is shown the player marked and not the source; a client of
// the remote profile is refused it with nothing waiting. Once approved it
// runs. The control is the listed source.
func TestServedRunSelectingAListedSourceRunsByTheRules(t *testing.T) {
	t.Parallel()
	for _, k := range runKinds() {
		t.Run(k.tool, func(t *testing.T) {
			t.Parallel()
			r, local, remote := startContentRunServer(t)
			r.setSources(t, `["TV","Radio"]`)
			k.store(r, k.config(t, selectOn(tv, "TV")))
			for _, token := range []string{local, remote} {
				if text, isError := r.callToolWith(t, token, k.tool, k.args()); isError || strings.HasPrefix(text, "NOT RUN YET") {
					t.Fatalf("a listed source: isError %t: %s", isError, text)
				}
			}
			sent := k.sent(r)

			k.store(r, k.config(t, selectOn(tv, "Netflix")))
			text, isError := r.callToolWith(t, remote, k.tool, k.args())
			if decision, _, result := r.lastRecord(t, k.tool); !isError || decision != "remote_profile" || !strings.Contains(result, tv) ||
				len(r.approvals(t)) != 0 {
				t.Fatalf("remote: isError %t, recorded %q %q: %s", isError, decision, result, text)
			}
			if text, _ := r.callToolWith(t, local, k.tool, k.args()); !strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("an unlisted source does not wait: %s", text)
			}
			waiting := r.approvals(t)
			if len(waiting) != 1 || strings.Join(unlistedMarks(t, waiting[0]), ",") != tv ||
				strings.Contains(waiting[0].Summary, "Netflix") || strings.Contains(string(waiting[0].Entities), "Netflix") {
				t.Fatalf("the page shows %+v", waiting)
			}
			if n := k.sent(r); n != sent {
				t.Fatalf("sent before the approval: %d calls, want %d", n, sent)
			}
			if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
				t.Fatalf("approve: status %d: %s", got.status, got.body)
			}
			if text, isError := r.callToolWith(t, local, k.tool, k.args()); isError || k.sent(r) != sent+1 {
				t.Fatalf("after the approval: isError %t, sent %d: %s", isError, k.sent(r), text)
			}
		})
	}
}

// An approval of a run is bound to each source's answer (ADR 0030,
// decision S7): a run that waits for an unlisted source and selects a
// listed one too waits again, and sends nothing, once the player no
// longer lists the second; under the list it was approved for, it runs.
func TestServedSourceListChangedAfterApprovalWaitsAgain(t *testing.T) {
	t.Parallel()
	k := runKinds()[0]
	r, local, _ := startContentRunServer(t)
	r.setSources(t, `["TV"]`)
	k.store(r, k.config(t, selectOn(tv, "Netflix"), selectOn(tv, "TV")))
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
	r.setSources(t, `["Radio"]`)
	if text, _ := r.callToolWith(t, local, k.tool, k.args()); !strings.HasPrefix(text, "NOT RUN YET") || k.sent(r) != 0 {
		t.Fatalf("an approval for another answer ran: sent %d: %s", k.sent(r), text)
	}
	r.setSources(t, `["TV"]`)
	if text, isError := r.callToolWith(t, local, k.tool, k.args()); isError || strings.HasPrefix(text, "NOT RUN YET") || k.sent(r) != 1 {
		t.Fatalf("under the approved answers: isError %t, sent %d: %s", isError, k.sent(r), text)
	}
}

// A source a callee selects is answered as the run's own (ADR 0030,
// decision S5): listed, the run calling script.x runs for both profiles;
// unlisted, it waits locally with the player marked and is refused to the
// remote profile.
func TestServedRunSelectingASourceThroughACalleeIsChecked(t *testing.T) {
	t.Parallel()
	for _, k := range runKinds() {
		t.Run(k.tool, func(t *testing.T) {
			t.Parallel()
			r, local, remote := startContentRunServer(t)
			r.setSources(t, `["TV"]`)
			k.store(r, k.config(t, callX))
			r.setCallee(t, selectOn(tv, "TV"))
			for _, token := range []string{local, remote} {
				if text, isError := r.callToolWith(t, token, k.tool, k.args()); isError || strings.HasPrefix(text, "NOT RUN YET") {
					t.Fatalf("a listed source in the callee: isError %t: %s", isError, text)
				}
			}
			r.setCallee(t, selectOn(tv, "Netflix"))
			if text, isError := r.callToolWith(t, remote, k.tool, k.args()); !isError {
				t.Fatalf("remote ran an unlisted source in the callee: %s", text)
			}
			if decision, _, _ := r.lastRecord(t, k.tool); decision != "remote_profile" {
				t.Fatalf("remote: recorded %q", decision)
			}
			if text, _ := r.callToolWith(t, local, k.tool, k.args()); !strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("an unlisted source in the callee does not wait: %s", text)
			}
			if waiting := r.approvals(t); len(waiting) != 1 || strings.Join(unlistedMarks(t, waiting[0]), ",") != tv {
				t.Fatalf("the page shows %+v", waiting)
			}
		})
	}
}

// startSourceAutomationServer is the automation tests' server with tv
// registered, listing TV.
func startSourceAutomationServer(t *testing.T) (r *running, accessToken string) {
	t.Helper()
	r, accessToken = startAutomationServer(t, map[string]string{automationKey: allowedAutomation(t)}, nil)
	r.addEntries(t, map[string]string{tv: toolEntities[tv]})
	r.setSources(t, `["TV"]`)
	return r, accessToken
}

// A write that selects a source the player does not list is refused with
// content_refused at the source's place, whatever approval it might get,
// nothing waiting and nothing written (ADR 0030, decision S6): an
// automation fires without the gate. A player without a state is refused
// alike. The control: a listed source is written after the approval. The
// write is decided again when its approval is used: a list that dropped
// the source while it waited refuses it then.
func TestServedWriteSelectingAnUnlistedSourceIsRefused(t *testing.T) {
	t.Parallel()
	const place = `actions[0].data["source"]`
	for name, c := range map[string]struct{ sources, source string }{
		"unlisted": {`["TV"]`, "Netflix"},
		"no state": {"", "TV"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startSourceAutomationServer(t)
			r.setSources(t, c.sources)
			before := r.storedAutomations()[automationKey]
			text, isError := r.callToolWith(t, accessToken, "automation_update",
				map[string]any{"entity_id": "automation.evening", "actions": []any{selectOn(tv, c.source)}})
			decision, _, result := r.lastRecord(t, "automation_update")
			if !isError || decision != "content_refused" || !strings.Contains(result, place) || !strings.Contains(text, place) ||
				len(r.approvals(t)) != 0 || r.storedAutomations()[automationKey] != before {
				t.Fatalf("isError %t, recorded %q %q, waiting %d: %s", isError, decision, result, len(r.approvals(t)), text)
			}
		})
	}

	r, accessToken := startSourceAutomationServer(t)
	if text, isError := r.writeServed(t, accessToken, "automation_update",
		map[string]any{"entity_id": "automation.evening", "actions": []any{selectOn(tv, "TV")}}); isError {
		t.Fatalf("control: a listed source: %s", text)
	}

	args := map[string]any{"entity_id": "automation.evening", "name": "Late"}
	if text, _ := r.callToolWith(t, accessToken, "automation_update", args); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("does not wait: %s", text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 {
		t.Fatalf("waiting %+v", waiting)
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	written := r.storedAutomations()[automationKey]
	r.setSources(t, `["Radio"]`)
	text, isError := r.callToolWith(t, accessToken, "automation_update", args)
	if decision, _, _ := r.lastRecord(t, "automation_update"); !isError || decision != "content_refused" || r.storedAutomations()[automationKey] != written {
		t.Fatalf("an approved write ran under a list without its source: isError %t, recorded %q: %s", isError, decision, text)
	}
}

// The written view answers a written automation's source from the list as
// it is now (ADR 0030, decision S9): allowed while the player lists it,
// flagged content_refused at the source's place once it no longer does,
// undecided while the player has no state.
func TestServedWrittenScriptIsFlaggedWhenItsSourceIsNoLongerListed(t *testing.T) {
	t.Parallel()
	r, accessToken := startSourceAutomationServer(t)
	if text, isError := r.writeServed(t, accessToken, "automation_update",
		map[string]any{"entity_id": "automation.evening", "actions": []any{selectOn(tv, "TV")}}); isError {
		t.Fatalf("the served write failed: %s", text)
	}
	if item := r.oneWritten(t); item.State != "allowed" {
		t.Fatalf("while listed: %+v", item)
	}
	r.setSources(t, `["Radio"]`)
	if item := r.oneWritten(t); item.State != "flagged" || item.Decision != "content_refused" || item.Place != `actions[0].data["source"]` {
		t.Fatalf("once unlisted: %+v", item)
	}
	r.setSources(t, "")
	if item := r.oneWritten(t); item.State != "undecided" {
		t.Fatalf("without a state: %+v", item)
	}
}
