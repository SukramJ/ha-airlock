// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"slices"
	"strconv"

	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
)

// maxExamples bounds the entities one line of the effect difference names.
const maxExamples = 10

// draftAsked is a draft as the page sends it: the hash of the set it was
// made from and the text. The text travels as a string; the server is the
// only parser of a rule set.
type draftAsked struct {
	Base  string `json:"base"`
	Rules string `json:"rules"`
}

// ruleShown is a rule of the difference; Loosens says the change of this
// rule can let a call run that ran before not at all, or without asking.
type ruleShown struct {
	Rule    rules.Rule `json:"rule"`
	Loosens bool       `json:"loosens"`
}

// changedShown is a rule kept under its id with another content.
type changedShown struct {
	Before  rules.Rule `json:"before"`
	After   rules.Rule `json:"after"`
	Loosens bool       `json:"loosens"`
}

// ruleDiff is the difference at the level of rules: by id, since an id is
// what a rule is known by in the audit log and on the page.
type ruleDiff struct {
	Added   []ruleShown    `json:"added"`
	Removed []ruleShown    `json:"removed"`
	Changed []changedShown `json:"changed"`
}

// effectShown is one line of the difference in effect: for one approved
// client and one class of call, the entities whose decision moves from
// one effect to another, counted, with up to maxExamples of them.
type effectShown struct {
	Client   clientShown  `json:"client"`
	Class    rules.Class  `json:"class"`
	From     rules.Effect `json:"from"`
	To       rules.Effect `json:"to"`
	Count    int          `json:"count"`
	Examples []string     `json:"examples"`
	Loosens  bool         `json:"loosens"`
}

// checkShown is what a draft would change. Hash is the hash the set would
// be recorded with. Shown binds that draft to the set in force it was
// compared against; an apply of a loosening draft names it, so that a
// difference shown against one set does not apply over another.
// InForce is the hash of the set the difference is taken against: the
// set in force, which Apply replaces. Stale says the draft was made from
// another one. Unread says why the difference in effect could not be
// read; the difference of rules is shown all the same. Written are the
// items of what ha-airlock wrote that acts whose decision the draft
// changes, WrittenUnread why they could not be read; both are shown only:
// Apply reads nothing from Home Assistant and asks for no second press
// for them.
type checkShown struct {
	Valid   bool           `json:"valid"`
	Error   string         `json:"error,omitempty"`
	Hash    string         `json:"hash,omitempty"`
	Shown   string         `json:"shown,omitempty"`
	InForce string         `json:"in_force"`
	Stale   bool           `json:"stale"`
	Count   int            `json:"count"`
	Rules   ruleDiff       `json:"rules"`
	Loosens bool           `json:"loosens"`
	Effects []effectShown  `json:"effects"`
	Unread  string         `json:"unread,omitempty"`
	Written []writtenWould `json:"written"`
	// WrittenUnread is never left empty beside an empty Written that
	// could not be read.
	WrittenUnread string `json:"written_unread,omitempty"`
}

// checkRules says what the draft would change and writes nothing: whether
// the store would take it, the difference of rules against the set in
// force, and the difference in effect for every approved client over one
// reading of Home Assistant, decided as the gate decides (ADR 0007, "Where
// the rules live": the draft shows what it changes in effect, Apply is the
// recorded act). A draft the store would refuse answers 200 with valid
// false: the check is a question, not a change.
func (a *API) checkRules(w http.ResponseWriter, r *http.Request, _ string) {
	var asked draftAsked
	if !readBody(w, r, &asked) {
		return
	}
	set, hash, ok := a.ruleSetInForce(w)
	if !ok {
		return
	}
	out := checkShown{InForce: hash, Stale: asked.Base != hash, Effects: []effectShown{}, Written: []writtenWould{}, Rules: emptyDiff()}
	draft, draftHash, err := rulestore.Check([]byte(asked.Rules))
	switch {
	case errors.Is(err, rulestore.ErrTooLarge):
		writeErrorWith(w, http.StatusRequestEntityTooLarge, KeyRulesTooLong, rulesLimit(), "")
		return
	case err != nil:
		out.Error = legible(err.Error())
		writeJSON(w, out)
		return
	}
	out.Valid, out.Hash, out.Shown, out.Count = true, draftHash, shownHash(hash, draftHash), len(draft)
	out.Rules, out.Loosens = diffRules(set, draft)
	effects, unread := a.diffEffects(r.Context(), set, draft)
	if unread != nil {
		out.Unread = a.unreadText(r, unread)
	} else {
		out.Effects = effects
	}
	for i := range effects {
		out.Loosens = out.Loosens || effects[i].Loosens
	}
	if written, err := a.writtenWouldOf(r.Context(), set, draft); err != nil {
		out.WrittenUnread = a.unreadText(r, err)
	} else {
		out.Written = written
	}
	writeJSON(w, out)
}

// applyAsked is an apply: a draft, and the shown value check answered for
// it. A draft that loosens the rules is applied only with the value for
// exactly that draft against exactly the set in force: the administrator
// saw what it opens over the set it replaces.
type applyAsked struct {
	Base  string `json:"base"`
	Rules string `json:"rules"`
	Shown string `json:"shown"`
}

// applyRules puts the draft in force for the administrator the guard
// names. The store records it first and writes it second; the answer
// names the hash recorded.
func (a *API) applyRules(w http.ResponseWriter, r *http.Request, userID string) {
	var asked applyAsked
	if !readBody(w, r, &asked) {
		return
	}
	set, hash, ok := a.ruleSetInForce(w)
	if !ok {
		return
	}
	if asked.Base != hash {
		writeError(w, http.StatusConflict, KeyRulesStaleDraft)
		return
	}
	draft, draftHash, err := rulestore.Check([]byte(asked.Rules))
	switch {
	case errors.Is(err, rulestore.ErrTooLarge):
		writeErrorWith(w, http.StatusRequestEntityTooLarge, KeyRulesTooLong, rulesLimit(), "")
		return
	case err != nil:
		writeErrorWith(w, http.StatusBadRequest, KeyRulesInvalid, nil, beyond(err, rules.ErrInvalid))
		return
	}
	// The difference of rules alone decides whether the draft loosens:
	// every change in effect comes from a change of a rule, and the rule
	// level counts every change that can loosen, so it needs no reading of
	// Home Assistant that could fail here.
	_, loosens := diffRules(set, draft)
	switch {
	case asked.Shown != "" && asked.Shown != shownHash(hash, draftHash):
		writeError(w, http.StatusConflict, KeyRulesNotChecked)
		return
	case loosens && asked.Shown == "":
		writeError(w, http.StatusConflict, KeyRulesLoosen)
		return
	}
	err = a.rules.Apply(r.Context(), asked.Base, []byte(asked.Rules), rulestore.Administrator(userID))
	if err == nil {
		view := a.rules.View()
		writeJSON(w, struct {
			Hash  string `json:"hash"`
			Count int    `json:"count"`
		}{view.Hash, view.Rules})
		return
	}
	a.refusedRules(w, r, "apply", userID, err)
}

// acceptRules takes a broken store's file as the set in force, for the
// administrator the guard names. Shown is the hash of the file whose set
// the page showed: a file changed since is refused.
func (a *API) acceptRules(w http.ResponseWriter, r *http.Request, userID string) {
	var asked struct {
		Shown string `json:"shown"`
	}
	if !readBody(w, r, &asked) {
		return
	}
	if asked.Shown == "" {
		writeError(w, http.StatusBadRequest, KeyRulesShownUnnamed)
		return
	}
	if err := a.rules.Accept(r.Context(), asked.Shown, rulestore.Administrator(userID)); err != nil {
		a.refusedRules(w, r, "accept", userID, err)
		return
	}
	a.writeRuleCount(w)
}

// resetRules replaces a broken store's set by the preset, for the
// administrator the guard names.
func (a *API) resetRules(w http.ResponseWriter, r *http.Request, userID string) {
	var asked struct{}
	if !readBody(w, r, &asked) {
		return
	}
	if err := a.rules.Reset(r.Context(), rulestore.Administrator(userID)); err != nil {
		a.refusedRules(w, r, "reset", userID, err)
		return
	}
	a.writeRuleCount(w)
}

func (a *API) writeRuleCount(w http.ResponseWriter) {
	view := a.rules.View()
	writeJSON(w, struct {
		Hash  string `json:"hash"`
		Count int    `json:"count"`
	}{view.Hash, view.Rules})
}

// refusedRules answers a change the store refused. Only the last case
// is unexpected and logged as an error; the others are what the store
// says of the request.
func (a *API) refusedRules(w http.ResponseWriter, r *http.Request, act, userID string, err error) {
	switch {
	case errors.Is(err, rulestore.ErrStale):
		writeErrorWith(w, http.StatusConflict, KeyRulesStale, nil, beyond(err, rulestore.ErrStale))
	case errors.Is(err, rulestore.ErrInOrder):
		writeErrorWith(w, http.StatusConflict, KeyRulesInOrder, nil, beyond(err, rulestore.ErrInOrder))
	case errors.Is(err, rulestore.ErrBroken):
		writeErrorWith(w, http.StatusServiceUnavailable, KeyRulesBroken, nil, beyond(err, rulestore.ErrBroken))
	case errors.Is(err, rules.ErrInvalid):
		writeErrorWith(w, http.StatusBadRequest, KeyRulesInvalid, nil, beyond(err, rules.ErrInvalid))
	default:
		a.logger.ErrorContext(r.Context(), "rules", slog.String("act", act), slog.String("user", userID), slog.Any("error", err))
		writeErrorWith(w, http.StatusInternalServerError, KeyRulesFailed, nil, err.Error())
		return
	}
	a.logger.WarnContext(r.Context(), "rules", slog.String("act", act), slog.String("user", userID), slog.Any("error", err))
}

type presetShown struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Rules       []rules.Rule `json:"rules"`
}

// presetList lists the presets the page offers to add to a draft.
func (a *API) presetList(w http.ResponseWriter, _ *http.Request, _ string) {
	presets := rulestore.Presets()
	out := make([]presetShown, 0, len(presets))
	for _, p := range presets {
		out = append(out, presetShown{p.ID, p.Name, p.Description, p.Rules})
	}
	writeJSON(w, struct {
		Presets []presetShown `json:"presets"`
	}{out})
}

// shownHash binds a draft's hash to the hash of the set in force it was
// compared against.
func shownHash(inForce, draft string) string {
	sum := sha256.Sum256([]byte(inForce + "\n" + draft))
	return hex.EncodeToString(sum[:])
}

func emptyDiff() ruleDiff {
	return ruleDiff{Added: []ruleShown{}, Removed: []ruleShown{}, Changed: []changedShown{}}
}

// diffRules compares two sets by rule id, in the order of the draft and
// then of the set in force, and says whether any change loosens.
func diffRules(base, draft []rules.Rule) (ruleDiff, bool) {
	d, loosens := emptyDiff(), false
	byID := func(set []rules.Rule, id string) (rules.Rule, bool) {
		i := slices.IndexFunc(set, func(r rules.Rule) bool { return r.ID == id })
		if i < 0 {
			return rules.Rule{}, false
		}
		return set[i], true
	}
	for i := range draft {
		after := draft[i]
		before, kept := byID(base, after.ID)
		switch {
		case !kept:
			l := grants(after)
			d.Added, loosens = append(d.Added, ruleShown{after, l}), loosens || l
		case !reflect.DeepEqual(normal(before), normal(after)):
			l := loosensChange(before, after)
			d.Changed, loosens = append(d.Changed, changedShown{before, after, l}), loosens || l
		}
	}
	for i := range base {
		before := base[i]
		if _, kept := byID(draft, before.ID); !kept {
			l := restricts(before)
			d.Removed, loosens = append(d.Removed, ruleShown{before, l}), loosens || l
		}
	}
	// The gate refuses a change of every label a rule names, enabled or
	// not, whatever its effect (internal/gate, ruleLabelUntouched). A
	// label no rule of the draft names any more loses that guard: the
	// rules that named it loosen.
	freed := slices.DeleteFunc(labelsNamed(base), func(l string) bool { return slices.Contains(labelsNamed(draft), l) })
	names := func(r rules.Rule) bool {
		return slices.ContainsFunc(freed, func(l string) bool {
			return slices.Contains(r.Subject.Labels, l) || slices.Contains(r.Except.Labels, l)
		})
	}
	for i := range d.Removed {
		if names(d.Removed[i].Rule) {
			d.Removed[i].Loosens, loosens = true, true
		}
	}
	for i := range d.Changed {
		if names(d.Changed[i].Before) {
			d.Changed[i].Loosens, loosens = true, true
		}
	}
	return d, loosens || len(freed) > 0
}

// labelsNamed is every label a rule of the set names, as the gate reads
// them for its label guard.
func labelsNamed(set []rules.Rule) []string {
	var out []string
	for i := range set {
		out = append(out, set[i].Subject.Labels...)
		out = append(out, set[i].Except.Labels...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// normal is a rule with its empty lists as nil, so that a list written
// as [] and one left out compare equal: the engine reads both as empty.
func normal(r rules.Rule) rules.Rule {
	r.Classes = slices.Clip(nilIfEmpty(r.Classes))
	r.Subject, r.Except = normalSelector(r.Subject), normalSelector(r.Except)
	return r
}

func normalSelector(s rules.Selector) rules.Selector {
	s.Entities, s.Domains, s.Devices = nilIfEmpty(s.Entities), nilIfEmpty(s.Domains), nilIfEmpty(s.Devices)
	s.Areas, s.Floors, s.Labels = nilIfEmpty(s.Areas), nilIfEmpty(s.Floors), nilIfEmpty(s.Labels)
	s.DeviceClasses, s.Integrations = nilIfEmpty(s.DeviceClasses), nilIfEmpty(s.Integrations)
	s.EntityCategories, s.Statistics = nilIfEmpty(s.EntityCategories), nilIfEmpty(s.Statistics)
	return s
}

func nilIfEmpty[T any](s []T) []T {
	if len(s) == 0 {
		return nil
	}
	return s
}

// grants says whether a rule, present, can let a call run that would not
// run without it: an enabled rule that allows or asks. Where no rule
// matches the call is denied, so an ask opens what was shut.
func grants(r rules.Rule) bool { return r.Enabled && r.Effect != rules.Deny }

// restricts says whether a rule, present, can hold back a call that would
// run without it: an enabled rule that denies or asks. The strictest
// effect wins, so only these hold anything back.
func restricts(r rules.Rule) bool { return r.Enabled && r.Effect != rules.Allow }

// loosensChange says whether replacing before by after can loosen. It
// errs towards yes: only a change that provably opens nothing is no
// loosening — a new name; a rule that neither grants nor restricts
// before or after; a granting rule taken away; a restricting rule
// added; or the same rule with a stricter effect.
func loosensChange(before, after rules.Rule) bool {
	b, a := normal(before), normal(after)
	switch {
	case !grants(a) && !restricts(b):
		// After neither allows nor asks, before held nothing back: what
		// it opens is nothing, what it takes away holds nothing back.
		return false
	case !b.Enabled || !a.Enabled:
		// Enabled on one side only (or both off, handled above): a rule
		// switched on loosens if it grants, one switched off if it
		// restricted.
		return (!b.Enabled && grants(a)) || (!a.Enabled && restricts(b))
	}
	same := b
	same.Name, same.Effect = a.Name, a.Effect
	if !reflect.DeepEqual(same, a) {
		// What it matches changed, for a rule that grants or restricts.
		return true
	}
	return looser(b.Effect, a.Effect)
}

// strictness orders the effects as the engine does (internal/rules: the
// strictest wins, an unknown effect is the strictest).
func strictness(e rules.Effect) int {
	switch e {
	case rules.Allow:
		return 0
	case rules.Ask:
		return 1
	case rules.Deny:
		return 2
	}
	return 2
}

// looser says whether to lets through what from held back.
func looser(from, to rules.Effect) bool { return strictness(to) < strictness(from) }

// diffEffects decides every entity Home Assistant knows for every
// approved client, by the set in force and by the draft, over one reading
// of the registries, as the in-force view decides them. A failed read
// returns the error and no lines.
func (a *API) diffEffects(ctx context.Context, base, draft []rules.Rule) ([]effectShown, error) {
	out := []effectShown{}
	clients := a.clientsOf()
	if len(clients) == 0 {
		return out, nil
	}
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	ids, err := resolve.Entities(ctx, a.core)
	if err != nil {
		return nil, err
	}
	snap, err := resolve.ReadActing(ctx, a.core, a.app, ids, nil)
	if err != nil {
		return nil, err
	}
	type key struct {
		client   clientShown
		class    rules.Class
		from, to rules.Effect
	}
	index := map[key]int{}
	for _, c := range clients {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		caller := rules.Caller{Profile: c.Profile, Client: c.ID}
		for _, id := range ids {
			t, err := snap.Entity(id)
			if err != nil {
				return nil, err
			}
			before, after := a.decideRow(base, caller, snap, t), a.decideRow(draft, caller, snap, t)
			for _, class := range gate.ClassesOf(before.Domain) {
				from, to := before.Classes[class].Effect, after.Classes[class].Effect
				if from == to {
					continue
				}
				k := key{clientShown{c.ID, c.Profile}, class, from, to}
				i, seen := index[k]
				if !seen {
					i = len(out)
					index[k] = i
					out = append(out, effectShown{Client: k.client, Class: class, From: from, To: to, Examples: []string{}, Loosens: looser(from, to)})
				}
				out[i].Count++
				if len(out[i].Examples) < maxExamples {
					out[i].Examples = append(out[i].Examples, id)
				}
			}
		}
	}
	return out, nil
}

// rulesLimit is the parameter of KeyRulesTooLong: the most bytes the store
// takes.
func rulesLimit() map[string]string {
	return map[string]string{"limit": strconv.Itoa(rulestore.MaxFile)}
}
