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
	ErrGone = errors.New("the object is no longer in home assistant; nothing was undone")
	// ErrInUse reports an object that is still referred to: taking it
	// back would take the references with it.
	ErrInUse = errors.New("the object is still in use; nothing was undone")
	// ErrUnchecked reports that what Home Assistant holds of the object
	// could not be read, so it is not known whether it is as left.
	ErrUnchecked = errors.New("the object could not be read from home assistant; nothing was undone")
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
	UndoNotUndoable  UndoState = "not_undoable"
	UndoNotMade      UndoState = "not_made"
	UndoUndone       UndoState = "undone"
	UndoUnchecked    UndoState = "unchecked"
)

// UndoCheck is the state an undo would find and, where it is not as left,
// why, redacted.
type UndoCheck struct {
	State  UndoState
	Detail string
}

// Offered says whether the page offers the undo.
func (c UndoCheck) Offered() bool {
	return c.State == UndoAsLeft || c.State == UndoUnchecked
}

// CheckUndo reads what an undo of each named change would find now, by
// the check Undo makes before it writes, through a Core that passes
// reading commands only. It writes nothing and records nothing. The
// changes share one deadline: once it has passed, the rest are unchecked.
func (g *Gate) CheckUndo(ctx context.Context, ids []string) map[string]UndoCheck {
	out := make(map[string]UndoCheck, len(ids))
	if g.journal == nil {
		for _, id := range ids {
			out[id] = UndoCheck{State: UndoNotUndoable}
		}
		return out
	}
	runCtx, cancel := context.WithTimeout(ctx, g.timeout)
	defer cancel()
	core := readOnly{core: g.core}
	for _, id := range ids {
		change, ok := g.journal.Get(id)
		if !ok {
			continue
		}
		_, _, err := g.undoPlan(runCtx, core, &change)
		out[id] = checkOf(err)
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
		{ErrNoUndo, UndoNotUndoable},
		{ErrRuleLabel, UndoRuleLabel},
		{ErrGone, UndoGone},
		{ErrInUse, UndoInUse},
		{ErrChangedSince, UndoChangedSince},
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

// undoPlan is the check an undo makes before it writes, and the only one:
// the change was made and not taken back, its tool can take it back, a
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
			return catalog.Change{}, hash, fmt.Errorf("%w: the owner's rules cannot be read, so no label is changed back", ErrRuleLabel)
		}
		if slices.Contains(labelsNamed(set), change.Object) {
			return catalog.Change{}, hash, ErrRuleLabel
		}
		rulesHash = hash
	}
	conn := confine(core, &tool, back, reads)
	plan, err = tool.Revert(ctx, conn, catalog.Recorded{Object: change.Object, Key: change.Key, Before: change.Before, Held: change.Held()})
	conn.end()
	if v := conn.violation(); v != nil {
		return catalog.Change{}, rulesHash, v
	}
	if err != nil {
		return catalog.Change{}, rulesHash, revertRefusal(err)
	}
	present, errPresent := changes.Hash(plan.Before)
	left, errLeft := changes.Hash(change.Held())
	if errPresent != nil || errLeft != nil || present != left || plan.Apply == nil {
		return plan, rulesHash, ErrChangedSince
	}
	return plan, rulesHash, nil
}

// revertRefusal names why a Revert did not plan the undo. Gone where Home
// Assistant answered that it does not hold the object: a 404 of a
// configuration editor (components/config/view.py:98-99 @cb180946f06), a
// not_found of a WebSocket command, as config/entity_registry/get sends
// for an entity it does not hold (components/config/entity_registry.py:
// 139-143, websocket_api/const.py:38 @cb180946f06), or a Revert's own
// ErrGone. In use
// where the Revert found references. Otherwise the object could not be
// read, which says nothing about whether it is as left. The cause is
// redacted: it carries Home Assistant's words.
func revertRefusal(err error) error {
	message, _ := redact.String(err.Error())
	var status *hacore.StatusError
	var command *hacore.CommandError
	switch {
	case errors.Is(err, catalog.ErrGone),
		errors.As(err, &status) && status.Status == http.StatusNotFound,
		errors.As(err, &command) && command.Code == "not_found":
		return fmt.Errorf("%w: %s", ErrGone, message)
	case errors.Is(err, catalog.ErrInUse):
		return fmt.Errorf("%w: %s", ErrInUse, message)
	}
	return fmt.Errorf("%w: %s", ErrUnchecked, message)
}
