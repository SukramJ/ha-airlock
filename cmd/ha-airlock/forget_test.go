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
// object but the undo's own lies before its write, and the change ends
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
	// The undo's own two: what it plans on, and the one directly before the
	// write.
	if write < 0 || reads != 2 {
		t.Errorf("between the undo's read and its write the object was read %d more times; forget answered %d: %s; requests %v",
			reads-2, forgot.status, forgot.body, requests)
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

// turnHold is a server's clock that holds one undo in the administrator's
// turn. UndoReport reads the clock once it has the turn and before it
// asks Home Assistant anything; armed, the hold keeps the first undo to
// read it there until the test lets it go. No timeout ends that, so the
// order of what waits behind it rests on no span of time. Were the clock
// read before the turn is taken, nothing would wait and the test below
// would fail.
type turnHold struct {
	armed   atomic.Bool
	holding chan struct{}
	let     chan struct{}
	once    sync.Once
}

func newTurnHold() *turnHold {
	return &turnHold{holding: make(chan struct{}), let: make(chan struct{})}
}

func (h *turnHold) now() time.Time {
	if h.armed.Load() && calledByUndo() && h.armed.CompareAndSwap(true, false) {
		close(h.holding)
		<-h.let
	}
	return time.Now()
}

func (h *turnHold) release() { h.once.Do(func() { close(h.let) }) }

// calledByUndo says whether the gate's undo is among the callers.
func calledByUndo() bool {
	pcs := make([]uintptr, 32)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
	for {
		frame, more := frames.Next()
		if strings.HasSuffix(frame.Function, "/internal/gate.(*Gate).UndoReport") {
			return true
		}
		if !more {
			return false
		}
	}
}

// patience is how long the test below waits for what must come: longer
// than any load delays it, and shorter than the server's own tool timeout,
// so that a wait only that timeout ends is a failure.
const patience = toolTimeout / 2

// An undo waits for its turn for one timeout at most, and not at all once
// its request has gone. On the server as main builds it, the first undo is
// held in its turn (turnHold). Behind it, under a tool timeout of 400 ms,
// a second answers busy after one timeout, has asked Home Assistant
// nothing and left no audit record. Under the server's own timeout, a
// second and a third wait; the third's request ends, and it is let go
// while the turn is still held, never made and without a record. The
// control is the second, which is made once the first is released.
//
// The three changes are written by a server with its own timeout: a write
// under 400 ms fails where a loaded machine takes longer. The test counts
// parked goroutines and is therefore not parallel.
func TestServedUndoDoesNotWaitBehindAnotherBeyondOneTimeout(t *testing.T) {
	path := "/api/config/automation/config/" + automationKey

	// start writes three changes, restarts the server with the tool
	// timeout (0: its own) and returns with the newest change's undo held
	// in its turn; undone receives its answer. The other two are waiting's.
	start := func(t *testing.T, timeout time.Duration) (r *running, hold *turnHold, undone chan page, waiting [2]string) {
		t.Helper()
		writer, accessToken := startAutomationServer(t, map[string]string{automationKey: allowedAutomation(t)}, nil)
		for _, name := range []string{"Late", "Later", "Latest"} {
			if text, isError := writer.writeServed(t, accessToken, "automation_update", map[string]any{"entity_id": "automation.evening", "name": name}); isError {
				t.Fatalf("write %s: %s", name, text)
			}
		}
		journal := writer.journal(t)
		writer.stop()

		hold = newTurnHold()
		r = launch(t, launchSpec{home: writer.home, dataDir: writer.dataDir, change: func(env *environment) {
			env.now, env.toolTimeout = hold.now, timeout
		}})
		t.Cleanup(hold.release) // before the server stops, also where the test fails
		undone = make(chan page, 1)
		hold.armed.Store(true)
		go func() { undone <- r.undo(t, journal[len(journal)-1].ID) }()
		select {
		case <-hold.holding:
		case got := <-undone:
			t.Fatalf("the first undo was not held in its turn: status %d: %s", got.status, got.body)
		case <-time.After(patience):
			t.Fatal("the first undo did not get the turn")
		}
		return r, hold, undone, [2]string{journal[len(journal)-2].ID, journal[len(journal)-3].ID}
	}
	reads := func(r *running) int {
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
	answer := func(t *testing.T, what string, from <-chan page) page {
		t.Helper()
		select {
		case got := <-from:
			return got
		case <-time.After(patience):
			t.Fatalf("%s was not answered", what)
			return page{}
		}
	}

	t.Run("held beyond the timeout", func(t *testing.T) {
		const timeout = 400 * time.Millisecond
		r, hold, undone, waiting := start(t, timeout)
		second := waiting[0]
		readsBefore, recordsBefore := reads(r), strings.Count(r.auditText(t), second)

		answered := make(chan page, 1)
		began := time.Now()
		go func() { answered <- r.undo(t, second) }()
		got := answer(t, "the second undo, while the first holds the turn,", answered)
		refusedWith(t, "second undo", got, "error.changes.busy")
		if took := time.Since(began); took < timeout {
			t.Errorf("the second undo answered after %v; want one timeout of %v", took, timeout)
		}
		if n := reads(r) - readsBefore; n != 0 {
			t.Errorf("the busy undo read the object %d times", n)
		}
		hold.release()
		answer(t, "the first undo, released,", undone)
		if n := strings.Count(r.auditText(t), second) - recordsBefore; n != 0 {
			t.Errorf("the busy undo left %d audit records", n)
		}
	})

	t.Run("a request that has gone; control: released while the other waits", func(t *testing.T) {
		r, hold, undone, waiting := start(t, 0)
		second, third := waiting[0], waiting[1]
		audited := r.auditText(t)
		secondBefore, thirdBefore := strings.Count(audited, second), strings.Count(audited, third)

		answered := make(chan page, 1)
		go func() { answered <- r.undo(t, second) }()
		waitParked(t, 1, patience, "the second undo")
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		gone := make(chan error, 1)
		go func() {
			_, err := r.undoWith(ctx, t, third, r.pageToken(t))
			gone <- err
		}()
		waitParked(t, 2, patience, "the third undo")
		cancel()
		if err := <-gone; err == nil {
			t.Fatal("the third undo answered before its request ended")
		}
		// The server learns that the request has gone only when it reads
		// the closed connection, after the client has returned. The line
		// comes after the gate's answer: nothing of the undo follows it.
		line := regexp.MustCompile(`msg="undo: the request went away" change=` + regexp.QuoteMeta(third) + `\b`)
		for deadline := time.Now().Add(patience); !line.MatchString(r.log.String()); {
			if time.Now().After(deadline) {
				t.Fatalf("the third undo, whose request went, still waits for the held turn; log:\n%s", r.log.String())
			}
			time.Sleep(time.Millisecond)
		}

		hold.release()
		answer(t, "the first undo, released,", undone)
		got := answer(t, "the second undo, once the turn was free,", answered)
		audited = r.auditText(t)
		if strings.Contains(got.body, "error.changes.busy") || strings.Count(audited, second) == secondBefore {
			t.Errorf("second undo: status %d: %s; want it made and recorded", got.status, got.body)
		}
		if n := strings.Count(audited, third) - thirdBefore; n != 0 {
			t.Errorf("the undo whose request went left %d audit records", n)
		}
	})
}
