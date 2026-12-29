// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/worksession"
)

// Sessions is the work session as the gate uses it (ADR 0057): it asks
// whether a call runs in the open one and tells it what became of calls. It
// cannot open, end or acknowledge one.
type Sessions interface {
	Take(ctx context.Context, call *worksession.Call) (worksession.Cover, bool)
	Covers(ctx context.Context, call *worksession.Call) bool
	Holds(ctx context.Context, session string) bool
	Left(session string, class rules.Class, object, state string, created bool)
	Disown(class rules.Class, object string)
	Refused(ctx context.Context, client string)
}

// takeSession asks the open session for the call; nil is a call no session
// covers.
func (g *Gate) takeSession(ctx context.Context, call *worksession.Call) (worksession.Cover, bool) {
	if g.session == nil || call == nil {
		return worksession.Cover{}, false
	}
	return g.session.Take(ctx, call)
}

// sessionCall is the cleared call as a work session is asked for it, or nil
// where none covers it (ADR 0057, decision 5): what is not on the list of
// covered tools, and of those what only the owner's eye can answer for.
// The store then decides by the scope, the numbers and the object.
func (c *cleared) sessionCall(caller rules.Caller, set []rules.Rule, rulesHash string, args json.RawMessage) *worksession.Call {
	tool, plan := &c.tool, &c.plan
	if !tool.InSession {
		return nil
	}
	if tool.Tier != catalog.R2 {
		return c.sessionAct(caller, rulesHash)
	}
	creation := len(plan.Before) == 0
	change := !creation && len(plan.After) != 0
	switch {
	case c.verdict.guarded:
		// What the lock minimum guards is not changed, its name included.
		return nil
	case c.asked:
		// The configuration outlives the session: an entity the owner
		// wants to be asked about would be acted on unasked from then on.
		return nil
	case c.messages:
		// A message leaves the house, and only a reader can judge its text
		// (ADR 0055, decision 2), also where a script it calls sends it.
		return nil
	case change && moves(tool, args):
		// A place is what the rules select by.
		return nil
	case change && c.verdict.shownToOwner && renames(plan):
		// The next approval card would show a name the client chose.
		return nil
	case change && tool.Kind == catalog.KindEntity && renames(plan) && slices.Contains(runsConfiguration, domainOf(plan.Object)):
		// Whether its run waits is known only once its content is read, so
		// its name on that card is left to the owner.
		return nil
	case change && tool.Kind == catalog.KindArea && renames(plan) && slices.ContainsFunc(set, func(r rules.Rule) bool {
		return slices.Contains(r.Subject.Areas, plan.Object) || slices.Contains(r.Except.Areas, plan.Object)
	}):
		// The rules select by the area's id and the page shows its name: the
		// owner would read a rule as one for another room.
		return nil
	}
	call := &worksession.Call{
		Client: caller.Client, Profile: caller.Profile, RulesHash: rulesHash, Class: tool.Class,
		Action: worksession.Create,
	}
	if !creation {
		call.Action, call.Object, call.State = worksession.Delete, plan.Object, c.before
	}
	if change {
		call.Action = worksession.Change
		// A helper's settings move its value: a number is cut to a new
		// minimum and maximum (components/input_number/entity.py:130-135
		// @357c709e39a), so the change would do what the rules do not allow
		// this client. One the session created it could as well create again.
		call.OwnOnly = tool.Kind == catalog.KindHelper && c.verdict.restricted
	}
	return call
}

// sessionAct is sessionCall for a call that is no change of configuration:
// an App's action or a backup, and the control of the one entity it names
// where a rule asks for it.
func (c *cleared) sessionAct(caller rules.Caller, rulesHash string) *worksession.Call {
	switch tier, class := c.tool.Tier, c.tool.Class; {
	case c.verdict.guarded:
		return nil
	case tier == catalog.R1 && class == rules.Control && len(c.verdict.named) == 1:
	case tier == catalog.R3 && class == rules.SystemApp && len(c.verdict.named) == 1:
	case tier == catalog.R3 && class == rules.SystemBackup:
	default:
		return nil
	}
	call := &worksession.Call{
		Client: caller.Client, Profile: caller.Profile, RulesHash: rulesHash, Class: c.tool.Class, Action: worksession.Act,
	}
	if len(c.verdict.named) == 1 {
		call.Object = c.verdict.named[0]
	}
	return call
}

func domainOf(entityID string) string {
	domain, _, _ := strings.Cut(entityID, ".")
	return domain
}

// moves says whether the arguments set a place, also the one the object has:
// between the read and the write it may have been moved. Arguments that
// cannot be read for one set it.
func moves(tool *catalog.Tool, args json.RawMessage) bool {
	if tool.Subjects.Places == nil {
		return false
	}
	place, err := tool.Subjects.Places(args)
	return err != nil || place != resolve.Placement{}
}

// renames says whether a change gives its object another name; states that
// cannot be read for one do. A script and an automation hold theirs as the
// alias, everything else as the name.
func renames(plan *catalog.Change) bool {
	type names struct {
		Name  *string `json:"name"`
		Alias *string `json:"alias"`
	}
	var before, after names
	if json.Unmarshal(plan.Before, &before) != nil || json.Unmarshal(plan.After, &after) != nil {
		return true
	}
	other := func(a, b *string) bool {
		if a == nil || b == nil {
			return a != b
		}
		return *a != *b
	}
	return other(before.Name, after.Name) || other(before.Alias, after.Alias)
}

// sessionHolds is what a write that runs in the session asks before it is
// sent, or nil for one that runs with an approval of its own.
func (g *Gate) sessionHolds(ctx context.Context, session string) func() bool {
	if session == "" {
		return nil
	}
	return func() bool { return g.session != nil && g.session.Holds(ctx, session) }
}

// leftInSession tells the session a change ran in, if any, how the object
// was left. What could not be read back is not told: the object is then not
// known as the session's own, and its deletion waits.
func (g *Gate) leftInSession(session string, tool *catalog.Tool, plan *catalog.Change, object string, left json.RawMessage) {
	if g.session == nil || session == "" || len(left) == 0 {
		return
	}
	state, err := changes.Hash(left)
	if err != nil {
		return
	}
	g.session.Left(session, tool.Class, object, state, len(plan.Before) == 0)
}

// disown tells the session that a change of the object was undone.
func (g *Gate) disown(class rules.Class, object string) {
	if g.session != nil {
		g.session.Disown(class, object)
	}
}

// mistakes are the decisions of a stopped call that no rule and no check
// took: arguments that are none, Home Assistant not read, and a tool's own
// error, which leaves what the rules decided.
var mistakes = []string{string(rules.Allow), string(rules.Ask), "invalid_arguments", "unresolved", "own_app_unknown"}

// countRefused tells the session of a call above reading that the rules or a
// check refused: enough of them end it.
func (g *Gate) countRefused(ctx context.Context, caller rules.Caller, tool *catalog.Tool, decision string) {
	writes := tool.Tier == catalog.R1 || tool.Tier == catalog.R2 || tool.Tier == catalog.R3
	if g.session == nil || !writes || slices.Contains(mistakes, decision) {
		return
	}
	g.session.Refused(ctx, caller.Client)
}
