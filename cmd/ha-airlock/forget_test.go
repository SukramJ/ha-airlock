// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// forget asks the page's API, as the administrator, to forget the object
// of a change.
func (r *running) forget(t *testing.T, id string) page {
	t.Helper()
	return r.apiSend(t, http.MethodPost, "/api/v1/changes/forget", `{"id":"`+id+`"}`, "admin-user-id", "system-admin", r.pageToken(t))
}

// forgettable reads the list of changes as the page does and says, by
// change id, whether it offers to forget and in which state it lists it.
func (r *running) forgettable(t *testing.T) map[string]string {
	t.Helper()
	var out struct {
		Items []struct {
			ID          string `json:"id"`
			Forgettable bool   `json:"forgettable"`
			Forgotten   *struct {
				By string `json:"by"`
			} `json:"forgotten"`
		} `json:"items"`
	}
	r.listed(t, "/api/v1/changes", &out)
	got := map[string]string{}
	for _, c := range out.Items {
		switch {
		case c.Forgotten != nil:
			got[c.ID] = "forgotten by " + c.Forgotten.By
		case c.Forgettable:
			got[c.ID] = "offered"
		default:
			got[c.ID] = "-"
		}
	}
	return got
}

// refusedWith asserts a page answer is a 409 with the key.
func refusedWith(t *testing.T, step string, got page, key string) {
	t.Helper()
	var answer struct {
		Key string `json:"key"`
	}
	if got.status != http.StatusConflict || json.Unmarshal([]byte(got.body), &answer) != nil || answer.Key != key {
		t.Fatalf("%s: status %d: %s, want 409 %s", step, got.status, got.body, key)
	}
}

// ADR 0008, step 7, decision 5: an administrator forgets an object that
// Home Assistant no longer holds, by the test the card of what ha-airlock
// wrote leaves it out by: not while the editor holds it, not while its
// entity stands, and only from its standing change. Once forgotten, every
// made change of the object no longer stands, the card does not list it
// when it comes back, the list does not offer it again, and its changes
// are not undone. Every attempt read against Home Assistant is an audit
// record.
func TestServedForgetLetsGoOnlyAnObjectThatIsGone(t *testing.T) {
	t.Parallel()
	r, accessToken := startAutomationServer(t, map[string]string{automationKey: allowedAutomation(t)}, nil)
	for _, name := range []string{"Late", "Later"} {
		if text, isError := r.writeServed(t, accessToken, "automation_update", map[string]any{"entity_id": "automation.evening", "name": name}); isError {
			t.Fatalf("write %s: %s", name, text)
		}
	}
	journal := r.journal(t)
	older, newer := journal[len(journal)-2].ID, journal[len(journal)-1].ID

	// Present in Home Assistant: not offered, refused, recorded.
	if got := r.forgettable(t); got[newer] != "-" || got[older] != "-" {
		t.Fatalf("an object Home Assistant holds is offered: %v", got)
	}
	refusedWith(t, "the object is there", r.forget(t, newer), "error.forget.not_gone")
	refusedWith(t, "an older change", r.forget(t, older), "error.forget.not_forgettable")

	// Its entity is gone from the registries, but the editor holds it: it
	// is not forgotten.
	r.home.Mu.Lock()
	entries := r.home.CoreResults["config/entity_registry/get_entries"]
	gone := strings.Replace(entries, `"automation.evening":`+storedAutomationEntry, `"automation.evening":null`, 1)
	if gone == entries {
		r.home.Mu.Unlock()
		t.Fatal("the stand-in's registry does not hold automation.evening")
	}
	r.home.CoreResults["config/entity_registry/get_entries"] = gone
	r.home.Mu.Unlock()
	refusedWith(t, "the editor holds it", r.forget(t, newer), "error.forget.not_gone")
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/get_entries"] = entries
	r.home.Mu.Unlock()

	// The editor no longer holds it, but its entity stands: it may still
	// run, so it is not forgotten.
	r.home.Mu.Lock()
	stored := r.home.Automations[automationKey]
	delete(r.home.Automations, automationKey)
	r.home.Mu.Unlock()
	if got := r.forgettable(t); got[newer] != "-" {
		t.Fatalf("an object whose entity stands is offered: %v", got)
	}
	refusedWith(t, "the entity stands", r.forget(t, newer), "error.forget.not_gone")
	refusals := r.auditEvents(t, "change_not_forgotten")
	if n := len(refusals); n != 3 {
		t.Fatalf("%d refusals read against Home Assistant were recorded, want 3", n)
	}
	for _, e := range refusals {
		if e["phase"] != nil || e["intent"] != nil {
			t.Fatalf("a forget refused after reading was announced: %s", e)
		}
	}
	for _, c := range r.journal(t) {
		if c.Forgotten != nil {
			t.Fatalf("a refused forget marked change %s", c.ID)
		}
	}

	// Gone the way Core's editor deletes: the entity goes with it.
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/get_entries"] = gone
	r.home.Mu.Unlock()
	if got := r.forgettable(t); got[newer] != "offered" || got[older] != "-" {
		t.Fatalf("the gone object: %v, want offered at its standing change only", got)
	}
	if got := r.forget(t, newer); got.status != http.StatusOK || !strings.Contains(got.body, `"forgotten":["`+newer+`","`+older+`"]`) {
		t.Fatalf("forget: status %d: %s", got.status, got.body)
	}
	// Announced before the journal is marked (ADR 0012): the intent, then
	// the outcome that names it.
	forgets := r.auditEvents(t, "change_forgotten")
	if len(forgets) != 2 || string(forgets[0]["phase"]) != `"intent"` || forgets[1]["phase"] != nil ||
		string(forgets[1]["intent"]) != string(forgets[0]["seq"]) {
		t.Fatalf("forget recorded as %s, want its intent and the outcome naming it", forgets)
	}

	// Back in Home Assistant: no longer listed, not offered, not undone.
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/get_entries"] = entries
	r.home.Mu.Unlock()
	r.putAutomation(stored)
	if items := r.written(t); len(items) != 0 {
		t.Fatalf("a forgotten object is listed: %+v", items)
	}
	if got := r.forgettable(t); got[newer] != "forgotten by admin-user-id" || got[older] != "forgotten by admin-user-id" {
		t.Fatalf("after the forget: %v", got)
	}
	refusedWith(t, "forgotten again", r.forget(t, newer), "error.forget.forgotten")
	refusedWith(t, "undo of a forgotten change", r.undo(t, newer), "error.changes.forgotten")
	if r.storedAutomations()[automationKey] != stored {
		t.Fatal("the refused undo wrote to Home Assistant")
	}
}

// Undo and forget of one object do not interleave: an undo reads the
// object and then writes it, and a forget that read it in between could
// mark its changes forgotten while the undo's write lands and makes the
// object stand again. On the server as main builds it, the stand-in holds
// the undo's write until a read of the object arrives or 200 ms pass, and
// an administrator asks to forget the object meanwhile: no read of the
// object lies between the undo's read and its write, and the change ends
// undone or forgotten, never both.
func TestServedUndoAndForgetOfOneObjectDoNotInterleave(t *testing.T) {
	t.Parallel()
	r, accessToken := startAutomationServer(t, map[string]string{automationKey: allowedAutomation(t)}, nil)
	if text, isError := r.writeServed(t, accessToken, "automation_update", map[string]any{"entity_id": "automation.evening", "name": "Late"}); isError {
		t.Fatalf("write: %s", text)
	}
	journal := r.journal(t)
	id := journal[len(journal)-1].ID
	path := "/api/config/automation/config/" + automationKey

	writing := make(chan struct{})
	readMeanwhile := make(chan struct{})
	var once, readOnce sync.Once
	var inWrite atomic.Bool
	r.home.Mu.Lock()
	r.home.Hold = func(request string) {
		switch request {
		case "POST " + path:
			inWrite.Store(true)
			once.Do(func() { close(writing) })
			select {
			case <-readMeanwhile:
			case <-time.After(200 * time.Millisecond):
			}
			inWrite.Store(false)
		case "GET " + path:
			if inWrite.Load() {
				readOnce.Do(func() { close(readMeanwhile) })
			}
		}
	}
	before := len(r.home.CoreRequests)
	r.home.Mu.Unlock()

	token := r.pageToken(t)
	undone := make(chan page, 1)
	go func() {
		undone <- r.apiSend(t, http.MethodPost, "/api/v1/changes/undo", `{"id":"`+id+`"}`, "admin-user-id", "system-admin", token)
	}()
	<-writing
	forgot := r.apiSend(t, http.MethodPost, "/api/v1/changes/forget", `{"id":"`+id+`"}`, "admin-user-id", "system-admin", token)
	if got := <-undone; got.status != http.StatusOK {
		t.Fatalf("undo: status %d: %s", got.status, got.body)
	}

	r.home.Mu.Lock()
	requests := slices.Clone(r.home.CoreRequests[before:])
	r.home.Mu.Unlock()
	write := slices.Index(requests, "POST "+path)
	reads := 0
	for _, request := range requests[:max(write, 0)] {
		if request == "GET "+path {
			reads++
		}
	}
	if write < 0 || reads != 1 {
		t.Errorf("between the undo's read and its write the object was read %d more times; forget answered %d: %s; requests %v",
			reads-1, forgot.status, forgot.body, requests)
	}
	for _, c := range r.journal(t) {
		if c.ID == id && (c.Undone == nil || c.Forgotten != nil) {
			t.Errorf("change %s: undone %v, forgotten %v; want undone and not forgotten", id, c.Undone, c.Forgotten)
		}
	}
}

// undoWith asks the page's API, as the administrator, to undo a change,
// on a request that ends with ctx.
func (r *running) undoWith(ctx context.Context, t *testing.T, id, token string) (page, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.ingress+"/api/v1/changes/undo", strings.NewReader(`{"id":"`+id+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Remote-User-Id", "admin-user-id")
	req.Header.Set("X-Remote-User-Display-Name", "Ada Admin")
	req.Header.Set("X-Remote-User-Groups", "system-admin")
	req.Header.Set("X-Airlock-Token", token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return page{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	return page{status: resp.StatusCode, body: string(data)}, err
}

// An undo or a forget waits for its turn for one timeout at most, and not
// at all once its request has gone. On the server as main builds it, with
// a tool timeout of 400 ms, the stand-in holds every request for the
// automation once the first undo writes. That undo holds the turn until
// its own timeout; a second undo, queued behind it, gets the turn and is
// held in turn; a third, queued behind both, answers busy after one
// timeout, has asked Home Assistant nothing and left no audit record. A
// fourth whose request ends while the turn is taken is never made and
// leaves no record, though the hold is then released and the turn frees. The control is a
// hold shorter than the timeout: the third undo then waits for its turn
// and is answered by the undo itself.
func TestServedUndoDoesNotWaitBehindAnotherBeyondOneTimeout(t *testing.T) {
	t.Parallel()
	const timeout = 400 * time.Millisecond
	for _, c := range []struct {
		name string
		hold time.Duration
		busy bool
	}{
		{"held beyond the timeout", 4 * timeout, true},
		{"control: held shorter", timeout / 8, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startAutomationServer(t, map[string]string{automationKey: allowedAutomation(t)},
				func(env *environment) { env.toolTimeout = timeout })
			for _, name := range []string{"Late", "Later", "Latest"} {
				if text, isError := r.writeServed(t, accessToken, "automation_update", map[string]any{"entity_id": "automation.evening", "name": name}); isError {
					t.Fatalf("write %s: %s", name, text)
				}
			}
			journal := r.journal(t)
			first, second, third := journal[len(journal)-1].ID, journal[len(journal)-2].ID, journal[len(journal)-3].ID
			path := "/api/config/automation/config/" + automationKey

			// The first undo's read is held a quarter of the timeout: the
			// second undo then starts that much after the first undo's
			// work timeout, and gets the turn when that frees it, whatever
			// the first's audit record takes.
			writing, release := make(chan struct{}), make(chan struct{})
			var once, firstRead sync.Once
			var holding atomic.Bool
			r.home.Mu.Lock()
			r.home.Hold = func(request string) {
				if request == "GET "+path {
					firstRead.Do(func() { time.Sleep(timeout / 4) })
				}
				if request == "POST "+path {
					once.Do(func() { holding.Store(true); close(writing) })
				}
				if holding.Load() && strings.HasSuffix(request, " "+path) {
					select {
					case <-release:
					case <-time.After(c.hold):
					}
				}
			}
			r.home.Mu.Unlock()
			reads := func() int {
				r.home.Mu.Lock()
				defer r.home.Mu.Unlock()
				n := 0
				for _, request := range r.home.CoreRequests {
					if request == "GET "+path {
						n++
					}
				}
				return n
			}
			undo := func(id string) page {
				return r.apiSend(t, http.MethodPost, "/api/v1/changes/undo", `{"id":"`+id+`"}`, "admin-user-id", "system-admin", r.pageToken(t))
			}

			answered := make(chan page, 2)
			go func() { answered <- undo(first) }()
			<-writing
			go func() { answered <- undo(second) }()
			time.Sleep(timeout / 8) // the second is queued before the third
			readsBefore, recordsBefore := reads(), strings.Count(r.auditText(t), third)

			start := time.Now()
			got := undo(third)
			took := time.Since(start)
			if !c.busy {
				var answer struct {
					Key string `json:"key"`
				}
				_ = json.Unmarshal([]byte(got.body), &answer)
				if answer.Key == "error.changes.busy" || reads() == readsBefore {
					t.Errorf("third undo: status %d: %s, after %d reads; want it made", got.status, got.body, reads()-readsBefore)
				}
				<-answered
				<-answered
				return
			}
			refusedWith(t, "third undo", got, "error.changes.busy")
			if took < timeout || took > 2*timeout {
				t.Errorf("the third undo answered after %v; want one timeout of %v", took, timeout)
			}
			// The second undo read the object once, while the third waited;
			// the third read nothing.
			if n := reads() - readsBefore; n > 1 {
				t.Errorf("the object was read %d times while the third undo waited; want the second's one read", n)
			}
			if n := strings.Count(r.auditText(t), third) - recordsBefore; n != 0 {
				t.Errorf("the busy undo left %d audit records", n)
			}

			// A request that has gone does not take the turn once it frees.
			ctx, cancel := context.WithTimeout(context.Background(), timeout/8)
			_, err := r.undoWith(ctx, t, third, r.pageToken(t))
			cancel()
			if err == nil {
				t.Fatal("the fourth undo answered before its request ended")
			}
			// The server learns that the request has gone only when it reads
			// the closed connection, after the client has returned. The turn
			// is freed once the server has said so: freed earlier, the
			// fourth could take it before it knew, which is not the case
			// this test is about.
			gone := regexp.MustCompile(`msg="undo: the request went away" change=` + regexp.QuoteMeta(third) + `\b`)
			for deadline := time.Now().Add(4 * timeout); !gone.MatchString(r.log.String()); {
				if time.Now().After(deadline) {
					t.Fatalf("the server did not see the fourth undo's request go; log:\n%s", r.log.String())
				}
				time.Sleep(timeout / 40)
			}
			close(release)
			<-answered
			<-answered
			time.Sleep(timeout / 2)
			if n := strings.Count(r.auditText(t), third) - recordsBefore; n != 0 {
				t.Errorf("the request that had gone left %d audit records", n)
			}
		})
	}
}
