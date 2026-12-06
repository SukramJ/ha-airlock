// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/redact"
	"github.com/SukramJ/ha-airlock/internal/resolve"
)

var (
	// ErrNotForgettable reports a change that is not the standing change of
	// a scene, script or automation ha-airlock wrote: only those are kept
	// in the journal for ever, so only they are forgotten.
	ErrNotForgettable = errors.New("only the standing change of a scene, script or automation can be forgotten; nothing was forgotten")
	// ErrNotGone reports an object Home Assistant still holds, or may: it
	// is listed and decided, so it is not forgotten.
	ErrNotGone = errors.New("home assistant still holds the object; nothing was forgotten")
	// ErrForgetUnchecked reports that what Home Assistant holds of the
	// object could not be read, so it is not known whether it is gone.
	ErrForgetUnchecked = errors.New("the object could not be read from home assistant; nothing was forgotten")
)

// Forget forgets, for the administrator by, the object of the change id,
// which Home Assistant no longer holds: its changes no longer stand, the
// card of what ha-airlock wrote no longer reads it, and the journal cuts
// them like any other (ADR 0008, step 7, decision 5). It is not a tool
// call: no client can reach it, and it asks neither the rules nor for an
// approval. It forgets only an object the card leaves out as gone, by the
// card's own test, read now: nothing is forgotten that Home Assistant
// runs. It returns the ids of the changes forgotten, and what it did, or
// why it did not after reading Home Assistant, is an audit record.
func (g *Gate) Forget(ctx context.Context, id string, by changes.Admin) ([]string, error) {
	if g.journal == nil {
		return nil, ErrNotForgettable
	}
	release, err := g.turn(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	change, ok := g.journal.Get(id)
	if !ok {
		return nil, changes.ErrUnknown
	}
	if err := g.forgetStanding(&change); err != nil {
		// Known from the journal alone: nothing was asked of Home
		// Assistant, so there is no attempt to record.
		return nil, err
	}
	// Refused after reading, the attempt is one record; once the forget is
	// announced, what fail appends is the outcome that closes the intent.
	entry := audit.Entry{Event: "change_forgotten", Client: change.Client, Tool: change.Tool, Decision: "forget", Approver: by.ID}
	began := g.now()
	fail := func(err error) ([]string, error) {
		message, _ := redact.String(err.Error())
		entry.Event, entry.Result = "change_not_forgotten", bounded("not forgotten: change "+change.ID+": "+message)
		if entry.Intent != 0 {
			entry.DurationMS = g.now().Sub(began).Milliseconds()
		}
		if _, auditErr := g.audit.Append(context.WithoutCancel(ctx), entry); auditErr != nil {
			return nil, fmt.Errorf("%w; and the attempt could not be recorded: %w", err, auditErr)
		}
		return nil, err
	}
	runCtx, cancel := context.WithTimeout(ctx, g.timeout)
	defer cancel()
	core := readOnly{core: g.core}
	_, _, err = g.undoPlan(runCtx, core, &change)
	if err = goneBy(err); err == nil {
		err = g.entityHalf(runCtx, core, &change)
	}
	if err != nil {
		return fail(err)
	}
	// A forget sends nothing to Home Assistant, but it marks the journal:
	// it is announced before it is marked (ADR 0012), under the request,
	// so that a request gone by now forgets nothing.
	if entry.Arguments, err = actsOn(change.ID); err == nil {
		err = g.announce(runCtx, &entry)
	}
	if err != nil {
		entry.Arguments = nil
		return fail(fmt.Errorf("%w: %w", ErrNotAnnounced, err))
	}
	ids, err := g.journal.Forget(context.WithoutCancel(ctx), id, by, entry.Intent)
	if err != nil {
		return fail(err)
	}
	entry.DurationMS = g.now().Sub(began).Milliseconds()
	entry.Result = bounded("ok: object " + change.Object + " forgotten, changes " + strings.Join(ids, ", "))
	if _, err := g.audit.Append(context.WithoutCancel(ctx), entry); err != nil {
		return ids, fmt.Errorf("the object was forgotten, but that could not be recorded: %w", err)
	}
	return ids, nil
}

// forgetStanding is the half of Forget's check the journal answers alone:
// the change is the standing change of an object of a kind that acts. The
// journal checks it once more under its lock when it forgets.
func (g *Gate) forgetStanding(change *changes.Change) error {
	switch {
	case change.Undone != nil:
		return changes.ErrUndone
	case change.Forgotten != nil:
		return changes.ErrForgotten
	case !catalog.Kind(change.Kind).Acts() || change.Failed != "" || change.Deletion():
		return ErrNotForgettable
	}
	list := g.journal.List()
	slices.Reverse(list) // oldest first, as Standing reads it
	standing := changes.Standing(list, func(c *changes.Change) bool { return c.Of() == change.Of() })
	if len(standing) != 1 || standing[0].ID != change.ID {
		return ErrNotForgettable
	}
	return nil
}

// The card's test that the object is gone has the same two halves Written
// runs: the undo's own reading finds the editor no longer holds it
// (goneBy, over undoPlan's error), and the registries say its entity is
// gone too (entityHalf, by entityGone). Forget and CheckUndo run both,
// each over one undoPlan.

// goneBy says what undoPlan's error says of whether the editor still holds
// the object: nil where it does not.
func goneBy(err error) error {
	switch {
	case errors.Is(err, ErrGone):
		return nil
	case err == nil, errors.Is(err, ErrChangedSince):
		return ErrNotGone
	case errors.Is(err, ErrUnchecked):
		return unread(err)
	default:
		return fmt.Errorf("%w (%s)", ErrNotGone, redacted(err))
	}
}

// entityHalf is the second half: the registries say the entity of an
// object the editor no longer holds is gone too. The caller bounds ctx by
// the gate's timeout.
func (g *Gate) entityHalf(ctx context.Context, core catalog.Core, change *changes.Change) error {
	// A dashboard has no entity: the list that no longer holds it is the
	// whole test.
	if catalog.Kind(change.Kind) == catalog.KindDashboard {
		return nil
	}
	item := Written{Kind: change.Kind, Object: change.Object, Key: change.Key}
	read := &writtenRead{core: core}
	if err := read.locate(ctx, &item); err != nil {
		return unread(err)
	}
	var ids []string
	if item.Object != "" {
		ids = append(ids, item.Object)
	}
	snap, err := resolve.ReadSnapshot(ctx, core, g.app, ids)
	if err != nil {
		return unread(err)
	}
	if !entityGone(&item, snap) {
		return fmt.Errorf("%w: its entity %s is still there", ErrNotGone, item.Object)
	}
	return nil
}

// unread is ErrForgetUnchecked with why, redacted: the cause carries what
// Home Assistant answered.
func unread(err error) error {
	return fmt.Errorf("%w: %s", ErrForgetUnchecked, redacted(err))
}

// redacted is an error's text with credentials removed.
func redacted(err error) string {
	message, _ := redact.String(err.Error())
	return message
}
