// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/content"
	"github.com/SukramJ/ha-airlock/internal/redact"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// The bound of what one decision reads through calls (ADR 0029): a callee
// deeper than maxCallDepth, or one past maxCalled callees, is not read,
// and what calls it is then not read whole. A configuration's own calls
// are at depth 1.
const (
	maxCallDepth = 4
	maxCalled    = 16
)

// called is what the scenes, scripts and automations a configuration calls
// do, read through each call as Home Assistant runs them (ADR 0029).
type called struct {
	// named are the entities the callees act on and read, each at the
	// place of the configuration's own call it is reached through, so that
	// a refusal names a place of the configuration decided.
	named content.Named
	// facts are the callees read, each once, sorted by entity.
	facts []catalog.Called
	// asked are the sources the callees select on a media player (ADR
	// 0030), and the options and select states their scenes set (ADR
	// 0032), each once, at the place of the configuration's own call it is
	// reached through, sorted (mergeAsked): answered by whoever decides
	// the configuration, as its own are.
	asked content.Named
	// sets are the states the called scenes set on a lock, a cover or an
	// alarm panel.
	sets []catalog.SetState
	// unshown is the first reason a called scene's states could not be
	// read for the owner to be shown (catalog.ContentFact.Unshown).
	unshown string
	// never is the first service of the Never list a callee calls, unread
	// the first reason a callee is not read whole, each with the callee;
	// place is the configuration's own call the one that decides was
	// reached through. Once never is set nothing further is read; after
	// unread the other callees are still read, so that a callee that
	// cannot be read whole hides neither a service of the Never list nor
	// an entity the rules refuse in one read after it.
	never, unread, place string
}

// unreadAt notes why a callee is not read whole, the first reason only.
func (c *called) unreadAt(why, place string) {
	if c.unread == "" && c.never == "" {
		c.unread, c.place = why, place
	}
}

// follow reads what the calls of the configuration of root do, depth
// first: each callee once, its own calls in turn. A callee is decided by
// its content as Home Assistant runs it, the content the run tools read
// (readScene, readOwnRun): a scene's file for its names, and for its
// entries where one decides the scene (ADR 0031, ADR 0032), and then only
// as loaded. A call back to a
// configuration on the path that reaches it is a cycle: it is not read,
// so what calls it is not read whole. So is a callee past the bound.
// Through script.turn_on Core runs a cycle without bound: each start gets
// a new script stack, on which the restart and queued modes no longer
// stop it (components/script/services.py:38-40, components/script/
// entity.py:375-378, helpers/script.py:2207-2228 @4bd327bcfb7), and so
// does automation.trigger (components/automation/entity.py:574-580).
// The rule is stricter than Core for automation.turn_on and turn_off,
// which run no action (components/automation/entity.py:453-456,
// :725-762): an automation that turns itself off is refused as a cycle
// (ADR 0029, decision 5). An automation turned on or off is still decided by its
// content, as its own tool decides it (ADR 0026, decision 11). root is
// the entity of the configuration decided, empty where it has none yet; a
// configuration written that calls itself is a cycle too. An error is a
// read Home Assistant did not answer, such as a callee it does not know.
func follow(ctx context.Context, core catalog.Core, root string, calls []content.Call) (*called, error) {
	f := follower{core: core, seen: map[string]bool{}, behind: newBehind(core), out: &called{named: content.Named{
		Control: []string{}, Read: []string{}, Places: content.Places{Control: map[string]string{}, Read: map[string]string{}},
	}}}
	var path []string
	if root != "" {
		path = []string{root}
	}
	for _, c := range calls {
		if err := f.visit(ctx, c, c.Place, path, 1); err != nil {
			return nil, err
		}
	}
	out := f.out
	slices.Sort(out.named.Control)
	out.named.Control = slices.Compact(out.named.Control)
	slices.Sort(out.named.Read)
	out.named.Read = slices.Compact(out.named.Read)
	slices.SortFunc(out.facts, func(a, b catalog.Called) int { return strings.Compare(a.Entity, b.Entity) })
	out.asked = mergeAsked(out.asked, content.Named{})
	return out, nil
}

// follower is one reading through calls.
type follower struct {
	core catalog.Core
	// seen are the callees read or being read.
	seen map[string]bool
	out  *called
	// behind searches what the callees not read whole name.
	behind *behind
}

// visit reads one call at depth, reached through the configuration's own
// call at place, with the configurations that called it on path.
func (f *follower) visit(ctx context.Context, c content.Call, place string, path []string, depth int) error {
	switch {
	case f.out.never != "":
		return nil
	case slices.Contains(path, c.Entity):
		f.out.unreadAt(strings.Join(append(slices.Clone(path), c.Entity), " calls ")+", a cycle", place)
		return nil
	case f.seen[c.Entity]:
		// Read already through another call: what it does is merged once.
		return nil
	case depth > maxCallDepth:
		f.out.unreadAt(c.Entity+" is called deeper than "+strconv.Itoa(maxCallDepth)+" calls", place)
		return nil
	case len(f.seen) >= maxCalled:
		f.out.unreadAt(c.Entity+" is called past "+strconv.Itoa(maxCalled)+" called scenes, scripts and automations", place)
		return nil
	}
	f.seen[c.Entity] = true
	fact, calls, named, err := readCallee(ctx, f.core, c.Entity)
	if err == nil && fact.Unread != "" {
		fact.Never, err = f.behind.never(ctx, named, depth+1)
	}
	if err != nil {
		return fmt.Errorf("%s, which it calls: %w", c.Entity, err)
	}
	f.out.facts = append(f.out.facts, catalog.Called{Entity: c.Entity, Hash: fact.Hash})
	switch {
	case fact.Never != "":
		f.out.never, f.out.place = c.Entity+": "+fact.Never, place
		return nil
	case fact.Unread != "":
		// What it does is not read; its entities a scene names are kept
		// with the rest, its calls are not known.
		f.out.unreadAt(c.Entity+": "+fact.Unread, place)
	}
	for _, id := range fact.Members {
		f.out.named.Control = append(f.out.named.Control, id)
		if _, ok := f.out.named.Places.Control[id]; !ok {
			f.out.named.Places.Control[id] = place
		}
	}
	for _, id := range fact.Reads {
		f.out.named.Read = append(f.out.named.Read, id)
		if _, ok := f.out.named.Places.Read[id]; !ok {
			f.out.named.Places.Read[id] = place
		}
	}
	for _, s := range fact.Sources {
		f.out.asked.Sources = append(f.out.asked.Sources, content.Source{Entity: s.Entity, Of: s.Of, Source: s.Source, Place: place})
	}
	for _, e := range fact.Entries {
		one := entryAsked(e)
		for i := range one {
			one[i].Place = place
		}
		f.out.asked.Options = append(f.out.asked.Options, one...)
	}
	f.out.sets = append(f.out.sets, fact.Sets...)
	if fact.Unshown != "" && f.out.unshown == "" {
		f.out.unshown = c.Entity + ": " + fact.Unshown
	}
	next := append(slices.Clone(path), c.Entity)
	for _, call := range calls {
		if err := f.visit(ctx, call, place, next, depth+1); err != nil {
			return err
		}
	}
	return nil
}

// readCallee reads one callee without following its calls: a scene as
// readScene does, with its entities hashed, and the hash of its entries
// where readScene read them (ADR 0031, ADR 0032): with its sources, its
// options and its select states, which the caller answers, that is all
// the gate reads of it. A script or
// an automation as readOwnRun does.
func readCallee(ctx context.Context, core catalog.Core, id string) (*catalog.ContentFact, []content.Call, []content.Callee, error) {
	if domain, _, _ := strings.Cut(id, "."); domain != "scene" {
		return readOwnRun(ctx, core, id)
	}
	fact, err := readScene(ctx, core, id)
	if err != nil {
		return nil, nil, nil, err
	}
	raw, _ := json.Marshal(fact.Members)
	if fact.Hash != "" {
		raw = append(raw, fact.Hash...)
	}
	sum := sha256.Sum256(raw)
	fact.Hash = hex.EncodeToString(sum[:])
	return fact, nil, nil, nil
}

// merge adds what the callees do to the run's own content: their
// entities, the callees with their hashes, which bind an approval, the
// sources they select, still to be answered, and the first reason they
// cannot run or be read whole.
func (c *called) merge(fact *catalog.ContentFact) {
	merged := mergeAsked(factAsked(fact), c.asked)
	fact.Sources, fact.Entries = unanswered(merged.Sources), unansweredEntries(merged)
	fact.Members = union(fact.Members, c.named.Control)
	fact.Reads = union(fact.Reads, c.named.Read)
	if fact.Members == nil {
		fact.Members = []string{}
	}
	if fact.Reads == nil {
		fact.Reads = []string{}
	}
	fact.Called = c.facts
	fact.Sets = append(fact.Sets, c.sets...)
	slices.SortFunc(fact.Sets, func(a, b catalog.SetState) int {
		return cmp.Or(strings.Compare(a.Entity, b.Entity), strings.Compare(a.To.State, b.To.State),
			strings.Compare(a.To.Position, b.To.Position), strings.Compare(a.To.Tilt, b.To.Tilt))
	})
	fact.Sets, fact.Unshown = slices.Compact(fact.Sets), c.unshown
	switch {
	case c.never != "":
		fact.Never = c.never
	case c.unread != "":
		fact.Unread = c.unread
	}
}

// calledRefused is what the client is told when what a written
// configuration calls stops the write: it may not read the callee, so the
// reason stays in the audit record.
const calledRefused = "it calls a scene, a script or an automation that ha-airlock cannot read whole or never runs; " +
	"the owner can read why in the audit log"

// decideCalled decides what the calls of configuration written or listed
// do (ADR 0029, decision 7): a callee that cannot run or cannot be read
// whole refuses it with content_refused, as configuration the check cannot
// read does; then every entity the callees act on or read is decided as
// the configuration's own are (judgeNamed), at the place of the call it is
// reached through. The callees themselves were decided for control with
// the configuration's own entities, before their content is read. The
// sources the callees select are returned for the caller to answer with
// its own (ADR 0030).
func (g *Gate) decideCalled(ctx context.Context, core catalog.Core, set []rules.Rule, caller rules.Caller, root string, calls []content.Call,
) (entities []approval.Entity, answered content.Named, place string, refusal *Verdict, err error) {
	c, err := follow(ctx, core, root, calls)
	if err != nil {
		return nil, content.Named{}, "", nil, err
	}
	if v := c.refusal(); v != nil {
		return nil, content.Named{}, c.place, v, nil
	}
	snap, err := resolve.ReadActing(ctx, core, g.app, c.named.Control, c.named.Read)
	if err != nil {
		return nil, content.Named{}, "", nil, err
	}
	if entities, place, refusal = judgeNamed(snap, set, caller, c.named); refusal != nil {
		return nil, content.Named{}, place, refusal, nil
	}
	nameEntities(ctx, core, entities)
	return entities, c.asked, "", nil, nil
}

// refusal is the verdict on a callee that cannot run or cannot be read
// whole, nil where every callee was read.
func (c *called) refusal() *Verdict {
	switch {
	case c.never != "":
		shown, _ := redact.String(c.never)
		v := stop("content_refused", "it calls "+shown+", a service ha-airlock never calls", "")
		return &v
	case c.unread != "":
		shown, _ := redact.String(c.unread)
		v := stop("content_refused", "what it calls cannot be read whole: "+shown, "")
		return &v
	}
	return nil
}
