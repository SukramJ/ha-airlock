// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/redact"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// filtered is what the filter made of a listed read's result.
type filtered struct {
	result json.RawMessage
	// omitted counts the items left out by why each was (an item cause);
	// deciding are the rules that decided the items, kept and omitted.
	omitted  map[string]int
	deciding []string
}

// The causes an item of a list is left out for, as the audit record counts
// them (ADR 0036): never which item, only why and how many.
const (
	// causeRules: the owner's rules do not allow it.
	causeRules = "rules"
	// causeRemoved: read from the entity registry, the entity has no entry
	// now: removed in between.
	causeRemoved = "removed"
	// causeSecretState: it carries the state of a text in password mode, or
	// not known to be in text mode (ADR 0033, ADR 0049).
	causeSecretState = "secret_state"
	// causePresence: it tells where someone is, for a client of the remote
	// profile (ADR 0023).
	causePresence = "presence"
	// causeUnregistered: an entity the registry does not hold, for a
	// client of the remote profile; a text, for every client.
	causeUnregistered = "unregistered"
	// causeNoEntity: about no entity, for a client of the remote profile.
	causeNoEntity = "no_entity"
	// causeCut: a recorded item from before the id's cut, which may be a
	// removed entity's or a text's former password (ADR 0036, ADR 0049).
	causeCut = "cut"
	// causeOwnApp: ha-airlock's own App.
	causeOwnApp = "own_app"
	// causeUnplaced: the entity registry names an area or a device for it
	// that Home Assistant does not hold, so no rule over where it lies can
	// be decided.
	causeUnplaced = "unplaced"
)

// omit counts an item left out for cause.
func (f *filtered) omit(cause string) {
	if f.omitted == nil {
		f.omitted = map[string]int{}
	}
	f.omitted[cause]++
}

// total is the number of items left out.
func (f *filtered) total() int {
	n := 0
	for _, c := range f.omitted {
		n += c
	}
	return n
}

// errOwnApp says an item is ha-airlock's own App, which no list holds.
var errOwnApp = errors.New("ha-airlock's own App")

// refusal is why the filter withheld a result.
type refusal struct {
	decision, reason, message string
}

func (r *refusal) Error() string { return r.reason }

// filter leaves out of a listed read's result every item the owner's
// rules do not allow the caller to read (ADR 0007, Deciding a read). It
// runs after the tool and before redaction: what it leaves out is never
// redacted, recorded or returned. Each item is decided over its own
// subject, as Home Assistant's registries place it now, read once for the
// call. An item without a subject is kept only where nothing could be
// left out. Then the list is cut to the call's limit: a cut before the
// filter would let the flag that says items were cut tell of a denied one.
//
// A result outside the shape the tool declares is withheld, as is one
// whose subjects cannot be read: what cannot be decided is not returned.
// Where the registries cannot place one entity, that item alone is left out.
func (g *Gate) filter(ctx context.Context, set []rules.Rule, caller rules.Caller, tool *catalog.Tool, args, result json.RawMessage) (filtered, error) {
	shape := tool.Result
	if err := shape.Check(result); err != nil {
		message, _ := redact.String(err.Error())
		return filtered{}, &refusal{
			decision: "shape_mismatch", reason: "the result does not have the declared shape: " + message,
			message: "the result does not have the shape the tool declares and was withheld",
		}
	}
	// The logbook's entries are not one subject each: the rules decided the
	// whole list before it ran. A client of the remote profile is given
	// each entry rebuilt, and none that tells where someone is.
	limit, err := limitOf(shape.Limit, args)
	if err != nil {
		message, _ := redact.String(err.Error())
		return filtered{}, &refusal{decision: "invalid_arguments", reason: message, message: message}
	}
	if shape.Whole {
		return g.whole(ctx, shape, caller, result, limit)
	}

	top, items, ids, err := split(shape, result)
	if err != nil {
		return filtered{}, withheld(err)
	}
	subjects, err := g.subjects(ctx, tool.Subjects.Of, ids)
	if err != nil {
		return filtered{}, err
	}

	var (
		out    filtered
		kept   = []json.RawMessage{}
		denied []string
		// nothingLeftOut is the decision for an item about no subject,
		// taken once when the first such item comes.
		nothingLeftOut *rules.Decision
	)
	for i, item := range items {
		var d rules.Decision
		cause := causeRules
		if ids[i] == "" {
			// Check admits an empty id only where the shape allows one: a
			// helper whose entity is not registered is about no entity a
			// rule could select, so it is shown only where no rule could
			// leave anything out.
			if nothingLeftOut == nil {
				u := rules.Unfiltered(set, caller, tool.Class)
				nothingLeftOut = &u
			}
			d = *nothingLeftOut
		} else {
			target, err := subjects(ids[i])
			switch {
			case errors.Is(err, errOwnApp):
				d, cause = rules.Decision{Effect: rules.Deny}, causeOwnApp
			case errors.As(err, new(*resolve.Unplaced)):
				d, cause = rules.Decision{Effect: rules.Deny}, causeUnplaced
			case err != nil:
				return filtered{}, unresolvedItems(err)
			case target.Kind == rules.TargetApp:
				// An App's item says what entities on its device say, its
				// update entity and its running sensor, which a rule can
				// hide; and no selector reaches an App, so an exception
				// would not leave one out. It is returned only where
				// nothing could be left out.
				d = rules.Unfiltered(set, caller, tool.Class)
			default:
				d, cause = itemDecision(set, caller, tool.Class, target, shape.Registered, shape.States)
				// The item's own mode, beside the entity's: a scene keeps
				// what it captured when the text may have been in password
				// mode, and a state may be read before its mode changed.
				if d.Effect == rules.Allow && shape.States && itemSecret(ids[i], item) {
					d, cause = rules.Decision{Effect: rules.Deny}, causeSecretState
				}
			}
		}
		for _, id := range d.Deciding {
			if !slices.Contains(out.deciding, id) {
				out.deciding = append(out.deciding, id)
			}
		}
		if d.Effect != rules.Allow {
			out.omit(cause)
			if ids[i] != "" {
				denied = append(denied, ids[i])
			}
			continue
		}
		kept = append(kept, item)
	}
	slices.Sort(out.deciding)
	if out.result, err = join(shape, top, kept, denied, limit); err != nil {
		return filtered{}, withheld(err)
	}
	return out, nil
}

// askedAway answers a listed read that names the entities it asks Home
// Assistant about (catalog.Subjects.Asked) where one of them is not there or
// the rules do not allow it: with all of them missing, before the tool runs.
// Both are found by the same reads, so neither the time nor an error of the
// question tells one from the other. Nil where the tool is to run; its
// result then passes the filter like any other.
func (g *Gate) askedAway(ctx context.Context, set []rules.Rule, caller rules.Caller, tool *catalog.Tool, args json.RawMessage, entry *audit.Entry) *Outcome {
	if tool.Subjects.Asked == nil {
		return nil
	}
	ids, err := tool.Subjects.Asked(args)
	if err != nil {
		return nil // the tool refuses its arguments, and sends nothing
	}
	snapshot, err := resolve.ReadListing(ctx, g.core, g.app, ids)
	if err != nil {
		r := unresolvedItems(err)
		entry.Decision, entry.Rules, entry.Result = r.decision, nil, "withheld: "+r.reason
		return &Outcome{Allowed: true, Message: r.message}
	}
	var out filtered
	gone := false
	for _, id := range ids {
		gone = gone || !snapshot.Exists(id)
		d, cause := rules.Decision{Effect: rules.Deny}, causeUnplaced
		target, err := snapshot.Entity(id)
		switch {
		case err == nil:
			d, cause = itemDecision(set, caller, tool.Class, target, tool.Result.Registered, tool.Result.States)
		case !errors.As(err, new(*resolve.Unplaced)):
			r := unresolvedItems(err)
			entry.Decision, entry.Rules, entry.Result = r.decision, nil, "withheld: "+r.reason
			return &Outcome{Allowed: true, Message: r.message}
		}
		out.deciding = union(out.deciding, d.Deciding)
		if d.Effect != rules.Allow {
			out.omit(cause)
		}
	}
	if !gone && out.total() == 0 {
		return nil
	}
	result, err := join(tool.Result, map[string]json.RawMessage{tool.Result.Absent: json.RawMessage("[]")}, []json.RawMessage{}, ids, 0)
	if err != nil {
		entry.Result = "error: the result could not be encoded"
		return &Outcome{Allowed: true, Message: "the result could not be encoded"}
	}
	entry.Rules, entry.Omitted, entry.OmittedBy = out.deciding, out.total(), out.omitted
	if out.total() > 0 {
		entry.Decision = "filtered"
	}
	outcome := finishCleaned(tool, result, withheldKeys(caller, tool), entry)
	return &outcome
}

// itemSecret says whether an item of a list that carries states holds a
// text's state without the mode text beside it.
func itemSecret(id string, item json.RawMessage) bool {
	var held struct {
		Attributes json.RawMessage `json:"attributes"`
	}
	return json.Unmarshal(item, &held) != nil || capturedSecret(id, held.Attributes)
}

// split takes apart a result Check has accepted: an object, its items
// objects, each with a string id.
func split(shape catalog.Shape, result json.RawMessage) (top map[string]json.RawMessage, items []json.RawMessage, ids []string, err error) {
	if err := json.Unmarshal(result, &top); err != nil {
		return nil, nil, nil, err
	}
	if err := json.Unmarshal(top[shape.Items], &items); err != nil {
		return nil, nil, nil, err
	}
	ids = make([]string, len(items))
	for i, item := range items {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(item, &fields); err != nil {
			return nil, nil, nil, err
		}
		if err := json.Unmarshal(fields[shape.ID], &ids[i]); err != nil {
			return nil, nil, nil, err
		}
	}
	return top, items, ids, nil
}

// join puts the result together again from the items kept, cut to the
// limit, with the denied ids among the absent ones.
func join(shape catalog.Shape, top map[string]json.RawMessage, kept []json.RawMessage, denied []string, limit int) (json.RawMessage, error) {
	var err error
	if shape.Limit.Arg != "" {
		cut := len(kept) > limit
		if cut {
			kept = kept[:limit]
		}
		// The flag is the gate's: a tool that cut its list itself would
		// have cut before the filter.
		if top[shape.Limit.Flag], err = json.Marshal(cut); err != nil {
			return nil, err
		}
	}
	if top[shape.Items], err = json.Marshal(kept); err != nil {
		return nil, err
	}
	// An id asked for and denied is listed with the ones that do not
	// exist: the client cannot tell the two apart.
	if shape.Absent != "" {
		var given []string
		if err := json.Unmarshal(top[shape.Absent], &given); err != nil {
			return nil, err
		}
		// Concat of two empty lists is nil, which would encode as null.
		absent := append([]string{}, slices.Concat(given, denied)...)
		slices.Sort(absent)
		if top[shape.Absent], err = json.Marshal(slices.Compact(absent)); err != nil {
			return nil, err
		}
	}
	return json.Marshal(top)
}

// subjects returns how the items' subjects resolve, read once for the
// call. Labels, floors, dashboards and external statistics are selected
// by their id alone, and need no read.
func (g *Gate) subjects(ctx context.Context, of rules.TargetKind, ids []string) (func(string) (rules.Target, error), error) {
	switch of {
	case rules.TargetLabel:
		return func(id string) (rules.Target, error) { return resolve.Label(id), nil }, nil
	case rules.TargetFloor:
		return func(id string) (rules.Target, error) { return resolve.Floor(id), nil }, nil
	case rules.TargetDashboard:
		return func(id string) (rules.Target, error) { return resolve.Dashboard(id), nil }, nil
	case rules.TargetStatistic:
		return resolve.Statistic, nil
	case rules.TargetEntity, rules.TargetArea, rules.TargetApp:
	default:
		return nil, &refusal{
			decision: "undeclared_subjects", reason: fmt.Sprintf("the items are subjects of kind %d, which cannot be listed", of),
			message: "the tool does not declare what it is about",
		}
	}
	var entities []string
	if of == rules.TargetEntity {
		for _, id := range ids {
			if id != "" {
				entities = append(entities, id)
			}
		}
	}
	snapshot, err := resolve.ReadListing(ctx, g.core, g.app, entities)
	if err != nil {
		return nil, unresolvedItems(err)
	}
	if of == rules.TargetArea {
		return snapshot.Area, nil
	}
	if of == rules.TargetApp {
		return func(slug string) (rules.Target, error) {
			// ha-airlock's own App is listed to no one, as no rule opens
			// it to any call (ADR 0019, decision 6); while its slug is
			// unknown no App is listed. An App the registry no longer
			// holds was removed in between and cannot be decided.
			own, err := snapshot.OwnApp(rules.Target{Kind: rules.TargetApp, ID: slug})
			switch {
			case err != nil:
				return rules.Target{}, err
			case own:
				return rules.Target{}, errOwnApp
			}
			return snapshot.App(slug)
		}, nil
	}
	return snapshot.Entity, nil
}

// limitOf returns the bound of a list: its argument, or the default when
// it is left out. A list without a bound has none.
func limitOf(l catalog.Limit, args json.RawMessage) (int, error) {
	if l.Arg == "" {
		return 0, nil
	}
	var in map[string]json.RawMessage
	if len(args) > 0 {
		if err := json.Unmarshal(args, &in); err != nil {
			return 0, errors.New("the arguments are not a JSON object")
		}
	}
	// The tool decodes its arguments into a struct, which takes a key in
	// any case; another spelling would let it check one bound while the
	// gate cuts at another.
	for key := range in {
		if key != l.Arg && strings.EqualFold(key, l.Arg) {
			return 0, fmt.Errorf("%s must be spelled %s", key, l.Arg)
		}
	}
	raw, ok := in[l.Arg]
	if !ok {
		return l.Default, nil
	}
	var n int
	if err := json.Unmarshal(raw, &n); err != nil || n < 1 {
		return 0, fmt.Errorf("%s must be a positive whole number", l.Arg)
	}
	return n, nil
}

func unresolvedItems(err error) *refusal {
	message, _ := redact.String(err.Error())
	return &refusal{
		decision: "unresolved", reason: "the items could not be read: " + message,
		message: "what the items of this list are could not be read in Home Assistant, so the list was withheld",
	}
}

// withheld reports a result Check accepted and the filter still could
// not take apart.
func withheld(err error) *refusal {
	message, _ := redact.String(err.Error())
	return &refusal{
		decision: "shape_mismatch", reason: "the result could not be taken apart: " + message,
		message: "the result does not have the shape the tool declares and was withheld",
	}
}

// whole returns a Whole list: for a client of the local profile as it
// came but for the items about a text in password mode, or caused by one
// (ADR 0033); rebuilt for any other (ADR 0023, decision 3): each item from
// the keys its Rows keeps, and none whose subjects tell where someone is,
// that Home Assistant's entity registry does not hold, or which is about
// no entity. Then the list is cut to the call's limit, so that the flag
// that says items were cut tells of no item left out. A list without
// Rows never reaches here for a remote client: profileFloor refuses it
// before it runs, and so does this, should it come.
func (g *Gate) whole(ctx context.Context, shape catalog.Shape, caller rules.Caller, result json.RawMessage, limit int) (filtered, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(result, &top); err != nil {
		return filtered{}, withheld(err)
	}
	var items []map[string]json.RawMessage
	if err := json.Unmarshal(top[shape.Items], &items); err != nil {
		return filtered{}, withheld(err)
	}
	out := filtered{}
	var err error
	if items, out.omitted, err = g.rows(ctx, shape, items, caller); err != nil {
		return filtered{}, err
	}
	if shape.Limit.Arg != "" {
		cut := len(items) > limit
		if cut {
			items = items[:limit]
		}
		if top[shape.Limit.Flag], err = json.Marshal(cut); err != nil {
			return filtered{}, withheld(err)
		}
	}
	if top[shape.Items], err = json.Marshal(items); err != nil {
		return filtered{}, withheld(err)
	}
	if out.result, err = json.Marshal(top); err != nil {
		return filtered{}, withheld(err)
	}
	return out, nil
}

// rows reads the items of a Whole list by their subjects and counts those
// it left out. For every profile it leaves out an item about a text in
// password mode, or caused by one, whose state is the secret (ADR 0033);
// the other items of a client of the local profile come as they came. For
// a client of the remote profile it rebuilds every item from what Rows
// keeps, and leaves out one without a subject, one that tells where
// someone is and one of an entity the registry does not hold.
func (g *Gate) rows(ctx context.Context, shape catalog.Shape, items []map[string]json.RawMessage, caller rules.Caller) (kept []map[string]json.RawMessage, omitted map[string]int, err error) {
	remote := caller.Profile != rules.ProfileLocal
	if shape.Rows == nil || len(shape.Rows.Subjects) == 0 {
		if !remote {
			return nil, nil, &refusal{
				decision: "undeclared_subjects", reason: "refused: the list does not declare whose state its items carry",
				message: "the tool does not declare what it is about",
			}
		}
		return nil, nil, &refusal{
			decision: "remote_profile", reason: "refused: the list does not declare what of an item a remote client is given",
			message: "this list is open to a client of the local profile only",
		}
	}
	// subjectsOf are the entity ids of each item, by the keys Rows
	// declares; an empty string where an item has none.
	subjectsOf := make([][]string, len(items))
	var ids []string
	for i, item := range items {
		for _, key := range shape.Rows.Subjects {
			id := ""
			if raw, ok := item[key]; ok && string(raw) != "null" {
				if err := json.Unmarshal(raw, &id); err != nil {
					return nil, nil, withheld(fmt.Errorf("%s of an item is not an entity id: %w", key, err))
				}
			}
			subjectsOf[i] = append(subjectsOf[i], id)
			if id != "" {
				ids = append(ids, id)
			}
		}
	}
	place, err := g.subjects(ctx, rules.TargetEntity, ids)
	if err != nil {
		return nil, nil, err
	}
	// The rows are the recorder's, as the history's are: what is before an
	// id's cut may be another entity's or a text's former password.
	var cuts map[string]time.Time
	if shape.Rows.When != "" {
		if g.lineage == nil {
			return nil, nil, &refusal{
				decision: "lineage_unknown", reason: "refused: no record of removed entities is kept, so a removed entity's entries cannot be told apart",
				message: "ha-airlock cannot tell a removed entity's entries from those of the one there now, so it reads none",
			}
		}
		cuts = g.cutsOf(caller, ids)
	}
	kept = []map[string]json.RawMessage{}
	omitted = map[string]int{}
	for i, item := range items {
		cause, err := rowCause(place, subjectsOf[i], remote)
		if err != nil {
			return nil, nil, err
		}
		if cut, ok := cuts[subjectsOf[i][0]]; cause == "" && ok && !recordedAfter(item[shape.Rows.When], cut) {
			cause = causeCut
		}
		if cause != "" {
			omitted[cause]++
			continue
		}
		dropUndated(item, shape.Rows.Undated, cuts)
		if !remote {
			kept = append(kept, item)
			continue
		}
		rebuilt := map[string]json.RawMessage{}
		for _, key := range shape.Rows.Keep {
			if raw, ok := item[key]; ok {
				rebuilt[key] = raw
			}
		}
		kept = append(kept, rebuilt)
	}
	return kept, omitted, nil
}

// rowCause is why an item of a Whole list about the subjects, the first
// the one it is about, is left out: the first cause found, empty for one
// that is kept.
func rowCause(place func(string) (rules.Target, error), subjects []string, remote bool) (string, error) {
	if remote && subjects[0] == "" {
		return causeNoEntity, nil
	}
	for _, id := range subjects {
		if id == "" {
			continue
		}
		t, err := place(id)
		if errors.As(err, new(*resolve.Unplaced)) {
			return causeUnplaced, nil
		}
		if err != nil {
			return "", unresolvedItems(err)
		}
		// An entity the registry does not hold has no platform to read: a
		// proximity sensor whose entry was removed, which the recorder
		// still serves, would not be told apart.
		switch {
		case secretState(t):
			return causeSecretState, nil
		case remote && presence(t):
			return causePresence, nil
		case !t.InRegistry && (remote || rules.IsText(id)):
			// No event names a change of a text without an entry, so a
			// password mode between two passes would go unseen; its
			// history is refused for every profile as well (ADR 0049).
			return causeUnregistered, nil
		}
	}
	return "", nil
}

// dropUndated takes out of an item the state of the entity that caused it
// where that entity has a cut: the state has no time of its own in the
// answer and may lie before it. A cause that cannot be read loses it too.
func dropUndated(item map[string]json.RawMessage, undated map[string]string, cuts map[string]time.Time) {
	for key, subject := range undated {
		var id string
		if raw, ok := item[subject]; ok && json.Unmarshal(raw, &id) != nil {
			id = ""
		}
		if _, ok := cuts[id]; ok || id == "" {
			delete(item, key)
		}
	}
}

// recordedAfter says whether an item's time, seconds since the epoch, lies
// after the cut. A time that cannot be read does not.
func recordedAfter(raw json.RawMessage, cut time.Time) bool {
	var at *float64
	if len(raw) == 0 || json.Unmarshal(raw, &at) != nil || at == nil {
		return false
	}
	return *at > float64(cut.Unix())+float64(cut.Nanosecond())/1e9
}
