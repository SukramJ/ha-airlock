// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"runtime"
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

// parkedInTurn counts the goroutines parked in the gate's wait for the
// administrator's turn. It reads every goroutine of the process, so a test
// that counts with it runs alone: not in parallel, nor beside a parallel
// test (Go starts those only after the sequential tests have finished).
func parkedInTurn() int {
	buf := make([]byte, 1<<20)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			buf = buf[:n]
			break
		}
		buf = make([]byte, 2*len(buf))
	}
	parked := 0
	for _, g := range strings.Split(string(buf), "\n\n") {
		header, _, _ := strings.Cut(g, "\n")
		if strings.Contains(header, "[select") && strings.Contains(g, "/internal/gate.(*Gate).turn(") {
			parked++
		}
	}
	return parked
}

// waitParked waits until want undos are parked in the wait for the turn;
// within, it fails the test with what. Every step of the test below that
// needs an order waits for it here, never for a span of time.
func waitParked(t *testing.T, want int, within time.Duration, what string) {
	t.Helper()
	for deadline := time.Now().Add(within); parkedInTurn() != want; {
		if time.Now().After(deadline) {
			t.Fatalf("%s: %d undos parked for the turn; want %d", what, parkedInTurn(), want)
		}
		time.Sleep(time.Millisecond)
	}
}

// An undo or a forget waits for its turn for one timeout at most, and not
// at all once its request has gone. On the server as main builds it, with
// a tool timeout of 400 ms, the stand-in holds every request for the
// automation once the first undo writes. That undo holds the turn until
// its own timeout. A second undo, a third and a fourth queue behind it, in
// that order, each parked before the next is sent: the second gets the
// turn and is held in turn; the third answers busy after one timeout, has
// asked Home Assistant nothing and left no audit record; the fourth, whose
// request ends while it waits, is never made and leaves no record. The
// control is a hold the test releases once the second and the third wait:
// the third then gets its turn and is answered by the undo itself.
//
// The order rests on the parked goroutines, not on a span of time; the
// test is therefore not parallel. What still rests on time is that the
// three are parked before the first undo's timeout frees the turn, and
// that the first undo's record takes less than the quarter timeout its
// read is held: each of these is checked, and fails with its reason.
func TestServedUndoDoesNotWaitBehindAnotherBeyondOneTimeout(t *testing.T) {
	const timeout = 400 * time.Millisecond
	for _, c := range []struct {
		name string
		busy bool
	}{
		{"held beyond the timeout", true},
		{"control: released once both wait", false},
	} {
		t.Run(c.name, func(t *testing.T) {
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
					case <-time.After(4 * timeout):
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
			type answer struct {
				page
				took time.Duration
			}

			answered := make(chan page, 2)
			go func() { answered <- undo(first) }()
			<-writing
			if n := parkedInTurn(); n != 0 {
				t.Fatalf("%d undos parked for the turn before the second was sent", n)
			}
			go func() { answered <- undo(second) }()
			waitParked(t, 1, timeout, "the second undo")
			readsBefore, recordsBefore := reads(), strings.Count(r.auditText(t), third)
			thirds := make(chan answer, 1)
			go func() {
				start := time.Now()
				got := undo(third)
				thirds <- answer{got, time.Since(start)}
			}()
			// Two parked means the turn is still the first undo's: the
			// third waits behind the second, not behind an undo that took
			// the turn after it.
			waitParked(t, 2, timeout, "the third undo, while the first holds the turn")

			if !c.busy {
				close(release)
				got := <-thirds
				var body struct {
					Key string `json:"key"`
				}
				_ = json.Unmarshal([]byte(got.body), &body)
				if body.Key == "error.changes.busy" || reads() == readsBefore {
					t.Errorf("third undo: status %d: %s, after %d reads; want it made", got.status, got.body, reads()-readsBefore)
				}
				<-answered
				<-answered
				return
			}

			// A request that has gone does not take the turn once it
			// frees: the fourth is sent for the third's change, parked
			// behind the third, and its request ended there.
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			fourth := make(chan error, 1)
			go func() {
				_, err := r.undoWith(ctx, t, third, r.pageToken(t))
				fourth <- err
			}()
			waitParked(t, 3, timeout, "the fourth undo, while the first holds the turn")
			cancel()
			if err := <-fourth; err == nil {
				t.Fatal("the fourth undo answered before its request ended")
			}
			// The server learns that the request has gone only when it reads
			// the closed connection, after the client has returned.
			gone := regexp.MustCompile(`msg="undo: the request went away" change=` + regexp.QuoteMeta(third) + `\b`)
			for deadline := time.Now().Add(4 * timeout); !gone.MatchString(r.log.String()); {
				if time.Now().After(deadline) {
					t.Fatalf("the server did not see the fourth undo's request go; log:\n%s", r.log.String())
				}
				time.Sleep(timeout / 40)
			}

			got := <-thirds
			refusedWith(t, "third undo", got.page, "error.changes.busy")
			if got.took < timeout {
				t.Errorf("the third undo answered after %v; want one timeout of %v", got.took, timeout)
			}
			// The second undo read the object once, while the third waited;
			// the third read nothing.
			if n := reads() - readsBefore; n > 1 {
				t.Errorf("the object was read %d times while the third undo waited; want the second's one read", n)
			}
			if n := strings.Count(r.auditText(t), third) - recordsBefore; n != 0 {
				t.Errorf("the busy undo and the one whose request went left %d audit records", n)
			}

			close(release)
			<-answered
			<-answered
			time.Sleep(timeout / 2)
			if n := strings.Count(r.auditText(t), third) - recordsBefore; n != 0 {
				t.Errorf("the request that had gone left %d audit records once the turn freed", n)
			}
		})
	}
}
