// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/SukramJ/ha-airlock/internal/oauth"
)

// answer is what a held call returned to its client.
type answer struct {
	text    string
	isError bool
	err     error
}

// heldScript is a call that waits for the owner: a new script.
var heldScript = map[string]any{"object_id": "night", "name": "Night", "sequence": []any{turnOn("light.allowed")}}

// startHolding starts the script server with calls held for the time.
func startHolding(t *testing.T, held time.Duration) (r *running, token string) {
	t.Helper()
	return startScriptServer(t, map[string]string{"evening": scriptConfig(t, turnOn("light.allowed"))}, func(env *environment) {
		env.holdFor = held
	})
}

// heldCall makes one call and returns what the client got.
func (r *running) heldCall(ctx context.Context, token, tool string, args any) answer {
	client := mcp.NewClient(&mcp.Implementation{Name: "wiring-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:             publicURL + oauth.PathMCP,
		HTTPClient:           &http.Client{Transport: throughProxy{addr: r.public, bearer: token}},
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		return answer{err: err}
	}
	defer func() { _ = session.Close() }()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		return answer{err: err}
	}
	content, _ := result.Content[0].(*mcp.TextContent)
	return answer{text: content.Text, isError: result.IsError}
}

// callHeld makes the call heldScript on a goroutine of its own, which ends
// when the call is answered or ctx ends, and waits until the owner is asked.
func (r *running) callHeld(ctx context.Context, t *testing.T, token string) (answered <-chan answer, id string) {
	t.Helper()
	before := r.asked(t)
	out := make(chan answer, 1)
	go func() { out <- r.heldCall(ctx, token, "script_create", heldScript) }()
	r.untilAsked(t, before+1)
	waiting := r.approvals(t)
	if len(waiting) != 1 {
		t.Fatalf("%d calls wait, want 1", len(waiting))
	}
	return out, waiting[0].ID
}

// untilAsked waits until n calls were put before the owner.
func (r *running) untilAsked(t *testing.T, n int) {
	t.Helper()
	for range 500 {
		if r.asked(t) >= n {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("%d calls were put before the owner, want %d; log:\n%s", r.asked(t), n, r.log.String())
}

// asked counts the calls that were put before the owner, by their records.
func (r *running) asked(t *testing.T) int {
	t.Helper()
	return strings.Count(r.auditText(t), `"result":"waiting for approval"`)
}

// within waits for the answer of a held call; a call still held then fails
// the test.
func within(t *testing.T, answered <-chan answer, d time.Duration) answer {
	t.Helper()
	select {
	case a := <-answered:
		return a
	case <-time.After(d):
		t.Fatalf("the call was not answered within %s", d)
		return answer{}
	}
}

// approve decides the waiting call for the owner.
func (r *running) approve(t *testing.T, id string) {
	t.Helper()
	if got := r.decide(t, id, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
}

// A call that waits for the owner stays on the line and runs, once, when it
// is approved; denied, it is answered at once. Neither is repeated by the
// client (ADR 0056).
func TestServedHeldCallIsAnsweredWhenTheOwnerDecides(t *testing.T) {
	t.Parallel()
	for name, approve := range map[string]bool{"approved": true, "denied": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, token := startHolding(t, 15*time.Second)
			answered, id := r.callHeld(t.Context(), t, token)
			if n := len(r.scriptPosts()); n != 0 {
				t.Fatalf("%d scripts were written before the decision", n)
			}
			select {
			case a := <-answered:
				t.Fatalf("the call was answered before the decision: %+v", a)
			case <-time.After(200 * time.Millisecond):
			}
			if got := r.decide(t, id, approve); got.status != http.StatusOK {
				t.Fatalf("decide: status %d: %s", got.status, got.body)
			}
			a, posts := within(t, answered, 8*time.Second), len(r.scriptPosts())
			if approve && (a.err != nil || a.isError || strings.HasPrefix(a.text, "NOT RUN YET") || posts != 1) {
				t.Fatalf("approved: %d scripts written, answer %+v", posts, a)
			}
			if !approve && (!a.isError || !strings.Contains(a.text, "denied") || posts != 0) {
				t.Fatalf("denied: %d scripts written, answer %+v", posts, a)
			}
			if waiting := r.approvals(t); len(waiting) != 0 {
				t.Errorf("the owner is asked again: %+v", waiting)
			}
		})
	}
}

// What changes while a call is held counts: the approved call goes through
// the whole chain again. The control is the test above.
func TestServedHeldCallIsDecidedAfreshAfterTheApproval(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		change func(t *testing.T, r *running)
		// withdrawn is what the client is told where the change takes the
		// request back before the owner can approve it.
		withdrawn string
	}{
		"kill switch": {withdrawn: "halted by its kill switch", change: func(t *testing.T, r *running) {
			t.Helper()
			if got := r.setHalt(t, true); got.status != http.StatusOK {
				t.Fatalf("halt: status %d: %s", got.status, got.body)
			}
		}},
		"rule": {change: func(t *testing.T, r *running) {
			t.Helper()
			r.setRules(t, append([]string{rule("deny-scripts", `{}`, `{"all":true}`, "configure:script", "deny")}, scriptRules...)...)
		}},
		"client revoked": {withdrawn: "access to ha-airlock has ended", change: func(t *testing.T, r *running) {
			t.Helper()
			var listed struct {
				Clients []struct {
					Grant string `json:"grant"`
				} `json:"clients"`
			}
			r.listed(t, "/api/v1/clients", &listed)
			for _, c := range listed.Clients {
				if got := r.revoke(t, c.Grant); got.status != http.StatusOK {
					t.Fatalf("revoke: status %d: %s", got.status, got.body)
				}
			}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, token := startHolding(t, 15*time.Second)
			answered, id := r.callHeld(t.Context(), t, token)
			c.change(t, r)
			if c.withdrawn == "" {
				r.approve(t, id)
			} else if got := r.decide(t, id, true); got.status != http.StatusNotFound {
				t.Fatalf("the withdrawn request is approved: status %d: %s", got.status, got.body)
			}
			a := within(t, answered, 8*time.Second)
			if c.withdrawn != "" && (!a.isError || !strings.Contains(a.text, c.withdrawn) || !strings.Contains(r.auditText(t), `"event":"action_withdrawn"`)) {
				t.Fatalf("withdrawn: answer %+v", a)
			}
			if n := len(r.scriptPosts()); n != 0 || (!a.isError && !strings.HasPrefix(a.text, "NOT RUN YET")) {
				t.Fatalf("%d scripts written, answer %+v", n, a)
			}
		})
	}
}

// An approval given and not yet used is gone with a halt: after the release
// the repetition waits anew.
func TestServedApprovalDoesNotOutliveAHalt(t *testing.T) {
	t.Parallel()
	r, token := startHolding(t, 0)
	if text, _ := r.callToolWith(t, token, "script_create", heldScript); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("does not wait: %s", text)
	}
	r.approve(t, r.approvals(t)[0].ID)
	for _, halted := range []bool{true, false} {
		if got := r.setHalt(t, halted); got.status != http.StatusOK {
			t.Fatalf("halt %t: status %d: %s", halted, got.status, got.body)
		}
	}
	text, _ := r.callToolWith(t, token, "script_create", heldScript)
	if n := len(r.scriptPosts()); n != 0 || !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("%d scripts written after the release: %s", n, text)
	}
}

// Where the owner does not decide in time the call is answered as one that
// is not held, and the approval that comes later is for its repetition.
func TestServedHeldCallIsAnsweredAsWaitingWhenItsTimeIsUp(t *testing.T) {
	t.Parallel()
	r, token := startHolding(t, 300*time.Millisecond)
	answered, id := r.callHeld(t.Context(), t, token)
	if a := within(t, answered, 8*time.Second); a.isError || !strings.HasPrefix(a.text, "NOT RUN YET") {
		t.Fatalf("answer %+v", a)
	}
	r.approve(t, id)
	time.Sleep(300 * time.Millisecond)
	if n := len(r.scriptPosts()); n != 0 {
		t.Fatalf("%d scripts written without a repetition", n)
	}
	if text, isError := r.callToolWith(t, token, "script_create", heldScript); isError || len(r.scriptPosts()) != 1 {
		t.Fatalf("the repetition did not run: %s", text)
	}
}

// A client that is gone gets nothing run: the approval waits for its
// repetition, as if the call had not been held.
func TestServedHeldCallOfAClientThatLeftDoesNotRun(t *testing.T) {
	t.Parallel()
	r, token := startHolding(t, 15*time.Second)
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	answered, id := r.callHeld(ctx, t, token)
	leave()
	if a := within(t, answered, 8*time.Second); a.err == nil {
		t.Fatalf("the client did not leave: %+v", a)
	}
	time.Sleep(500 * time.Millisecond)
	r.approve(t, id)
	time.Sleep(500 * time.Millisecond)
	if n := len(r.scriptPosts()); n != 0 {
		t.Fatalf("%d scripts written for a client that left", n)
	}
	if text, isError := r.callToolWith(t, token, "script_create", heldScript); isError || len(r.scriptPosts()) != 1 {
		t.Fatalf("the repetition did not run: %s", text)
	}
}

// The same call made again takes the wait over: the owner is asked once and
// one of the two runs.
func TestServedHeldCallMadeAgainRunsOnce(t *testing.T) {
	t.Parallel()
	r, token := startHolding(t, 15*time.Second)
	first, _ := r.callHeld(t.Context(), t, token)
	second, id := r.callHeld(t.Context(), t, token)
	if a := within(t, first, 8*time.Second); !strings.HasPrefix(a.text, "NOT RUN YET") {
		t.Fatalf("the first call is still held: %+v", a)
	}
	r.approve(t, id)
	if a := within(t, second, 8*time.Second); a.isError || strings.HasPrefix(a.text, "NOT RUN YET") {
		t.Fatalf("the second call did not run: %+v", a)
	}
	if n := len(r.scriptPosts()); n != 1 {
		t.Fatalf("%d scripts written, want 1", n)
	}
}

// A stop answers the held calls at once: they run nothing that would need
// the grace, and do not run into the cut (ADR 0015).
func TestAStopEndsTheHeldCalls(t *testing.T) {
	t.Parallel()
	r, token := startHolding(t, 15*time.Second)
	answered, _ := r.callHeld(t.Context(), t, token)
	r.stop()
	if a := within(t, answered, time.Second); a.err != nil || !strings.HasPrefix(a.text, "NOT RUN YET") {
		t.Errorf("answer %+v", a)
	}
	if log := r.log.String(); strings.Contains(log, "requests still ran after the shutdown grace") {
		t.Errorf("the held call ran into the cut; log:\n%s", log)
	}
}

// A change the owner was shown against a state that is gone is not made:
// the held call is put before the owner again, against the state there is
// now, and stays on the line for that.
func TestServedHeldCallWaitsAgainWhereTheStateChanged(t *testing.T) {
	t.Parallel()
	r, token := startHolding(t, 15*time.Second)
	args := map[string]any{"entity_id": "script.evening", "sequence": []any{turnOn("light.allowed"), turnOn("light.allowed")}}
	done := make(chan answer, 1)
	ctx := t.Context()
	go func() { done <- r.heldCall(ctx, token, "script_update", args) }()
	r.untilAsked(t, 1)
	first := r.approvals(t)[0].ID
	r.putScript("evening", strings.Replace(scriptConfig(t, turnOn("light.allowed")), "{", `{"icon":"mdi:lamp",`, 1))
	r.approve(t, first)
	r.untilAsked(t, 2)
	waiting := r.approvals(t)
	if n := len(r.scriptPosts()); n != 0 || len(waiting) != 1 || waiting[0].ID == first {
		t.Fatalf("%d scripts written, waiting %+v", n, waiting)
	}
	r.approve(t, waiting[0].ID)
	if a := within(t, done, 8*time.Second); a.err != nil || a.isError || len(r.scriptPosts()) != 1 {
		t.Fatalf("%d scripts written, answer %+v", len(r.scriptPosts()), a)
	}
}
