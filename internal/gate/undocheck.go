// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/redact"
)

var (
	// ErrGone reports that Home Assistant no longer holds the object of
	// the change: there is nothing left to take back.
	ErrGone = errors.New("home assistant does not find the object any more; nothing was undone")
	// ErrInUse reports an object that is still referred to: taking it
	// back would take the references with it.
	ErrInUse = errors.New("the object is still in use; nothing was undone")
	// ErrRevertRefused reports that the tool will not take the object
	// back as Home Assistant holds it now, for a reason of its own.
	ErrRevertRefused = errors.New("the object cannot be taken back as it is now; nothing was undone")
	// ErrRulesUnread reports that the owner's rules cannot be read, so no
	// label is changed back.
	ErrRulesUnread = errors.New("the owner's rules cannot be read, so no label is changed back; nothing was undone")
	// ErrExpired reports a deletion older than what Home Assistant keeps of
	// the deleted object: an undo would not give it back as it was.
	ErrExpired = errors.New("home assistant no longer keeps what belonged to the deleted object; nothing was undone")
	// ErrUnchecked reports that what Home Assistant holds of the object
	// could not be read, so it is not known whether it is as left.
	ErrUnchecked = errors.New("the object could not be read from home assistant; nothing was undone")
	// ErrCodeBefore reports a change whose state before holds a code: its
	// undo would write it, and ha-airlock writes no code (ADR 0027,
	// decision 4).
	ErrCodeBefore = fmt.Errorf("%w: its state before holds a code", ErrRevertRefused)
)

// UndoState is what an undo of a change would find now.
type UndoState string

// What an undo would find. Only UndoAsLeft and UndoUnchecked are offered:
// the undo reads again, so an object that could not be read is refused
// when it is asked for, never written blind.
const (
	UndoAsLeft       UndoState = "as_left"
	UndoChangedSince UndoState = "changed_since"
	UndoGone         UndoState = "gone"
	UndoInUse        UndoState = "in_use"
	UndoRuleLabel    UndoState = "rule_label"
	UndoRulesUnread  UndoState = "rules_unread"
	UndoNotUndoable  UndoState = "not_undoable"
	UndoExpired      UndoState = "expired"
	UndoNotMade      UndoState = "not_made"
	UndoUndone       UndoState = "undone"
	UndoForgotten    UndoState = "forgotten"
	UndoUnchecked    UndoState = "unchecked"
)

// UndoCheck is the state an undo would find and, where it is not as left,
// why, redacted; and whether the page offers to forget the object.
type UndoCheck struct {
	State  UndoState
	Detail string
	// Forgettable says the page offers to forget the object, by the checks
	// Forget makes of the journal and of Home Assistant: the change
	// stands, the editor no longer holds the object and its entity is gone
	// too. Whether a write of the object is still running is checked by
	// the journal only when it forgets.
	Forgettable bool
}

// Offered says whether the page offers the undo.
func (c UndoCheck) Offered() bool {
	return c.State == UndoAsLeft || c.State == UndoUnchecked
}

// CheckUndo reads what an undo of each named change would find now, by
// the check Undo makes before it writes, through a Core that passes
// reading commands only, and for an object the undo finds gone, whether
// Forget would forget it, by Forget's own checks. It writes nothing and
// records nothing. Each change has the gate's timeout, for both checks
// together; once Home Assistant has not answered in it, the rest are not
// asked, are unchecked and are not forgettable, so that a page waits for
// one timeout, not one per change. A change the journal no longer holds
// is not offered.
func (g *Gate) CheckUndo(ctx context.Context, ids []string) map[string]UndoCheck {
	out := make(map[string]UndoCheck, len(ids))
	if g.journal == nil {
		for _, id := range ids {
			out[id] = UndoCheck{State: UndoNotUndoable}
		}
		return out
	}
	core := readOnly{core: g.core}
	var late error
	for _, id := range ids {
		change, ok := g.journal.Get(id)
		switch {
		case !ok:
			out[id] = UndoCheck{State: UndoNotUndoable, Detail: changes.ErrUnknown.Error()}
			continue
		case late != nil:
			out[id] = UndoCheck{State: UndoUnchecked, Detail: late.Error()}
			continue
		}
		runCtx, cancel := context.WithTimeout(ctx, g.timeout)
		_, _, err := g.undoablePlan(runCtx, core, &change)
		check := checkOf(err)
		if goneBy(err) == nil && g.forgetStanding(&change) == nil {
			check.Forgettable = g.entityHalf(runCtx, core, &change) == nil
		}
		if runCtx.Err() != nil && ctx.Err() == nil {
			late = fmt.Errorf("%w: home assistant did not answer in time", ErrUnchecked)
		}
		cancel()
		out[id] = check
	}
	return out
}

// checkOf names what an error of undoPlan says an undo would find.
func checkOf(err error) UndoCheck {
	if err == nil {
		return UndoCheck{State: UndoAsLeft}
	}
	state := UndoUnchecked
	for _, s := range []struct {
		err   error
		state UndoState
	}{
		{ErrNotMade, UndoNotMade},
		{changes.ErrUndone, UndoUndone},
		{changes.ErrForgotten, UndoForgotten},
		{ErrNoUndo, UndoNotUndoable},
		{ErrRevertRefused, UndoNotUndoable},
		{ErrRuleLabel, UndoRuleLabel},
		{ErrRulesUnread, UndoRulesUnread},
		{ErrGone, UndoGone},
		{ErrInUse, UndoInUse},
		{ErrChangedSince, UndoChangedSince},
		{ErrExpired, UndoExpired},
	} {
		if errors.Is(err, s.err) {
			state = s.state
			break
		}
	}
	var refused *UndeclaredError
	if errors.As(err, &refused) {
		state = UndoNotUndoable
	}
	return UndoCheck{State: state, Detail: err.Error()}
}

// undoablePlan is undoPlan for an undo that would write: a change whose
// state before holds a code is refused once the object was read as the
// change left it, so that one Home Assistant no longer holds is still
// found gone and can be forgotten. Such a change is refused when it is
// made; one a version before that refusal journalled is not taken back.
// What reads the object without writing (the written view, a forget)
// calls undoPlan.
func (g *Gate) undoablePlan(ctx context.Context, core catalog.Core, change *changes.Change) (catalog.Change, string, error) {
	plan, rulesHash, err := g.undoPlan(ctx, core, change)
	if err == nil && catalog.Kind(change.Kind).HoldsCodes() && holdsCode(change.Before) {
		return catalog.Change{}, rulesHash, ErrCodeBefore
	}
	return plan, rulesHash, err
}

// undoPlan is the check an undo makes before it writes, and the only one:
// the change was made and neither taken back nor forgotten, its tool can take it back, a
// label is not one the owner's rules name, and Home Assistant holds the
// object as the change left it. It returns the tool's plan, which holds
// the present state, and the hash of the rules it read; the error names
// why the undo would be refused, its plan still set where the object was
// read but has changed since. core is the connection the Revert reads
// through, confined here to the tool's reading endpoints.
func (g *Gate) undoPlan(ctx context.Context, core catalog.Core, change *changes.Change) (plan catalog.Change, rulesHash string, err error) {
	switch {
	case change.Failed != "":
		return catalog.Change{}, "", ErrNotMade
	case change.Undone != nil:
		return catalog.Change{}, "", changes.ErrUndone
	case change.Forgotten != nil:
		// Forgotten because Home Assistant no longer held the object: the
		// journal no longer vouches for it, so nothing is written by it.
		return catalog.Change{}, "", changes.ErrForgotten
	}
	tool, ok := g.tools[change.Tool]
	if !ok || tool.Revert == nil {
		return catalog.Change{}, "", ErrNoUndo
	}
	// The rules are read now: the owner may have named the label in a
	// rule since. While they are broken, no label is changed back.
	if tool.Kind == catalog.KindLabel {
		set, hash, err := g.rules.InForce()
		if err != nil {
			return catalog.Change{}, hash, ErrRulesUnread
		}
		if slices.Contains(labelsNamed(set), change.Object) {
			return catalog.Change{}, hash, ErrRuleLabel
		}
		rulesHash = hash
	}
	conn := confine(answering{core: core}, &tool, back, reads, g.app)
	plan, err = tool.Revert(ctx, conn, catalog.Recorded{
		Object: change.Object, Key: change.Key, Identity: change.Identity, Before: change.Before, Held: change.Held(), Attached: change.Attached,
		Age: g.now().Sub(change.Time),
	})
	conn.end()
	if v := conn.violation(); v != nil {
		return catalog.Change{}, rulesHash, v
	}
	if err != nil {
		return catalog.Change{}, rulesHash, revertRefusal(err)
	}
	present, errPresent := changes.Hash(plan.Before)
	left, errLeft := changes.Hash(change.Held())
	if errPresent != nil || errLeft != nil || plan.Apply == nil || (present != left && !g.undoneSince(change, left, present)) {
		return plan, rulesHash, ErrChangedSince
	}
	return plan, rulesHash, nil
}

// undoneSince says whether present is a state ha-airlock's own undo of a
// later change of the same object left, where that later change started
// from the state change left (held, its hash), directly or through
// another such undo. An undo need not restore its state before exactly:
// the undo of a dashboard's first save leaves an empty configuration
// where Home Assistant held none (catalog.UndoEmpties). What the undo
// left is read back from Home Assistant and kept by the journal
// (changes.Undo.Left), so the object is still compared against a state
// the journal read, never one the gate composes. A later change that is
// still standing ends the search: the older change waits for its undo,
// as it would if the later one had left a state of the chain. One that
// started from another state, and an undo whose
// result was not read add nothing: the change stays refused. The last is
// skipped explicitly: an empty state hashes as absent, and an undo that
// read nothing must not vouch for an object that is gone.
func (g *Gate) undoneSince(change *changes.Change, held, present string) bool {
	if g.journal == nil {
		return false
	}
	// The journal lists newest first: what comes before change is later.
	list := g.journal.List()
	var later []*changes.Change
	for i := range list {
		c := &list[i]
		if c.ID == change.ID {
			break
		}
		if c.Of() != change.Of() || c.Failed != "" || c.Forgotten != nil {
			continue
		}
		if c.Undone == nil {
			// A later change still stands: its undo comes first, and
			// a state it happens to share with an undo is no link.
			return false
		}
		if len(c.Undone.Left) != 0 {
			later = append(later, c)
		}
	}
	reached := map[string]bool{held: true}
	for grew := true; grew; {
		grew = false
		for _, c := range later {
			before, errBefore := changes.Hash(c.Before)
			after, errAfter := changes.Hash(c.Undone.Left)
			if errBefore != nil || errAfter != nil || !reached[before] || reached[after] {
				continue
			}
			reached[after], grew = true, true
		}
	}
	return reached[present]
}

// revertRefusal names why a Revert did not plan the undo. Gone where Home
// Assistant answered that it does not find the object: a 404 of a
// configuration editor (components/config/view.py:98-99 @cb180946f06), a
// not_found of a WebSocket command, as config/entity_registry/get sends
// for an entity it does not hold (components/config/entity_registry.py:
// 140-144, websocket_api/const.py:38 @cb180946f06), or a Revert's own
// ErrGone. In use where the Revert found references. Unchecked where a
// request to Home Assistant failed otherwise, which says nothing about
// the object. Anything else is the Revert's own refusal, which reading
// again does not change: not undoable. The cause is redacted: it carries
// Home Assistant's words.
func revertRefusal(err error) error {
	message, _ := redact.String(err.Error())
	var status *hacore.StatusError
	var command *hacore.CommandError
	var failed *requestFailed
	switch {
	case errors.Is(err, catalog.ErrGone),
		errors.As(err, &status) && status.Status == http.StatusNotFound,
		errors.As(err, &command) && command.Code == "not_found":
		return fmt.Errorf("%w: %s", ErrGone, message)
	case errors.Is(err, catalog.ErrExpired):
		return fmt.Errorf("%w: %s", ErrExpired, message)
	case errors.Is(err, catalog.ErrInUse):
		return fmt.Errorf("%w: %s", ErrInUse, message)
	case errors.As(err, &failed):
		return fmt.Errorf("%w: %s", ErrUnchecked, message)
	}
	return fmt.Errorf("%w: %s", ErrRevertRefused, message)
}

// requestFailed marks an error a request to Home Assistant returned, as
// against one a Revert made itself; it reads as the error it carries.
type requestFailed struct{ err error }

func (e *requestFailed) Error() string { return e.err.Error() }
func (e *requestFailed) Unwrap() error { return e.err }

// answering passes every request to core and marks the errors they
// return, so that the check tells a failed reading from a refusal.
type answering struct{ core catalog.Core }

func (a answering) Call(ctx context.Context, command string, params, out any) error { //nolint:revive // command-specific JSON: any is the encoding/json contract
	return marked(a.core.Call(ctx, command, params, out))
}

func (a answering) Do(ctx context.Context, method, path, key string, body, out any) error { //nolint:revive // endpoint-specific JSON: any is the encoding/json contract
	return marked(a.core.Do(ctx, method, path, key, body, out))
}

func (a answering) Text(ctx context.Context, path, key string, query catalog.Query) (catalog.Text, error) {
	text, err := a.core.Text(ctx, path, key, query)
	return text, marked(err)
}

func marked(err error) error {
	if err == nil {
		return nil
	}
	return &requestFailed{err: err}
}
