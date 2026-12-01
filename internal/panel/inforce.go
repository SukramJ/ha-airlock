// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/redact"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// readTimeout bounds what one request reads from Home Assistant, as the
// gate bounds a tool call: a Core that never answers does not hold the
// request.
const readTimeout = 30 * time.Second

// inForcePageSize is the number of rows an in-force request returns when
// it names no limit; pageMax bounds every list.
const (
	inForcePageSize = 50
)

// caller is the caller a view is decided for: the client the query names,
// with the profile of its grant. The browser names the client only; the
// profile is the grant's, never the browser's. A client whose grants
// differ in profile is refused: the page could show only one of them.
func (a *API) caller(w http.ResponseWriter, id string) (rules.Caller, bool) {
	if id == "" {
		writeError(w, http.StatusBadRequest, KeyClientUnnamed)
		return rules.Caller{}, false
	}
	caller, err := callerIn(a.clientsOf(), id)
	switch {
	case errors.Is(err, gate.ErrClientUnknown):
		writeError(w, http.StatusNotFound, KeyClientUnknown)
		return rules.Caller{}, false
	case err != nil:
		writeError(w, http.StatusConflict, KeyClientProfiles)
		return rules.Caller{}, false
	}
	return caller, true
}

// cell is what the gate decides for one class of call on one entity.
// Stop names the reason a call stops before the rules, as the audit
// record's decision names it; empty where the rules decided.
type cell struct {
	Effect  rules.Effect `json:"effect"`
	Rules   []string     `json:"rules"`
	NoMatch bool         `json:"no_match"`
	Raised  bool         `json:"raised"`
	Stop    string       `json:"stop,omitempty"`
}

func cellOf(v gate.Verdict) cell {
	c := cell{Effect: v.Effect, Rules: v.Deciding, NoMatch: v.NoMatch, Raised: v.Raised}
	if c.Rules == nil {
		c.Rules = []string{}
	}
	if v.Decision != string(v.Effect) {
		c.Stop = v.Decision
	}
	return c
}

// row is one entity with what the gate decides for each class of call
// that can name it. AreaName is shown beside the area's id; every rule
// decides on the id.
type row struct {
	EntityID string `json:"entity_id"`
	// Name is what Home Assistant calls the entity: shown, never decided on.
	Name     string               `json:"name,omitempty"`
	Area     string               `json:"area"`
	AreaName string               `json:"area_name,omitempty"`
	Floor    string               `json:"floor,omitempty"`
	Labels   []string             `json:"labels"`
	Domain   string               `json:"domain"`
	Classes  map[rules.Class]cell `json:"classes"`
}

// classesOf are the classes of call that can name an entity of the
// domain: every entity is read, controlled and configured as an entity;
// a helper's entity is configured as a helper as well, a scene's as a
// scene, a script's as a script, an automation's as an automation. A
// scene, script or automation of another integration
// has no configuration a tool changes; the row shows what the rules decide
// all the same.
func classesOf(domain string) []rules.Class {
	out := []rules.Class{rules.Read, rules.Control, rules.Configure(string(catalog.KindEntity))}
	if slices.Contains(catalog.HelperDomains(), domain) {
		out = append(out, rules.Configure(string(catalog.KindHelper)))
	}
	switch domain {
	case "scene":
		out = append(out, rules.Configure(string(catalog.KindScene)))
	case "script":
		out = append(out, rules.Configure(string(catalog.KindScript)))
	case "automation":
		out = append(out, rules.Configure(string(catalog.KindAutomation)))
	}
	return out
}

// decideRow decides every class for the entity, through the gate's own
// decisions: a read as the filter decides an item of the states list,
// which is not read from the entity registry, and every other class as
// the gate decides a tool that names the entity.
func (a *API) decideRow(set []rules.Rule, caller rules.Caller, snap *resolve.Snapshot, t rules.Target) row {
	locate := func(id string) (rules.Target, *rules.Target, error) {
		now, err := snap.Entity(id)
		return now, nil, err
	}
	r := row{
		EntityID: t.ID, Name: snap.Name(t.ID), Area: t.Area, Floor: t.Floor, Labels: slices.Clone(t.Labels),
		Domain: t.Domain(), Classes: map[rules.Class]cell{},
	}
	if r.Labels == nil {
		r.Labels = []string{}
	}
	r.AreaName, _ = snap.AreaName(t.Area)
	for _, class := range classesOf(r.Domain) {
		r.Classes[class] = cellOf(a.decideClass(set, caller, snap, t, class, locate))
	}
	return r
}

// decideClass decides one class for the entity, through the gate's own
// decisions: a read as the filter decides an item of the states list, which
// is not read from the entity registry, and every other class as the gate
// decides a tool that names the entity.
func (a *API) decideClass(set []rules.Rule, caller rules.Caller, snap *resolve.Snapshot, t rules.Target, class rules.Class,
	locate func(string) (rules.Target, *rules.Target, error),
) gate.Verdict {
	if class == rules.Read {
		return gate.DecideItem(set, caller, class, t, false)
	}
	return gate.DecideEntity(set, caller, class, a.app, snap, t.ID, locate)
}

// inForceClasses are the classes the in-force view can be asked about:
// every class some entity can be named in.
func inForceClasses() []rules.Class {
	return []rules.Class{
		rules.Read, rules.Control,
		rules.Configure(string(catalog.KindEntity)), rules.Configure(string(catalog.KindHelper)),
		rules.Configure(string(catalog.KindScene)), rules.Configure(string(catalog.KindScript)),
		rules.Configure(string(catalog.KindAutomation)),
	}
}

// placed is one entity of the in-force list before its row is built: what
// the facets and the search read, and the effect of the class asked for
// ("" where the class cannot name the entity).
type placed struct {
	target rules.Target
	name   string
	effect string
}

// inForceLister cuts the in-force list: facets effect, area, floor, domain
// and label; the search reads the entity id and its name.
func inForceLister(names func(facet, value string) string) lister[placed] {
	return lister[placed]{
		facets: []string{"effect", "area", "floor", "domain", "label"},
		values: func(p *placed, facet string) []string {
			switch facet {
			case "effect":
				return []string{p.effect}
			case "area":
				return []string{p.target.Area}
			case "floor":
				return []string{p.target.Floor}
			case "domain":
				return []string{p.target.Domain()}
			case "label":
				return p.target.Labels
			}
			return nil
		},
		text: func(p *placed) []string { return []string{p.target.ID, p.name} },
		key:  func(p *placed) string { return p.target.ID },
		name: names,
	}
}

type clientShown struct {
	ID      string `json:"id"`
	Profile string `json:"profile"`
}

// inForce shows, for one client, what the gate decides for every entity
// Home Assistant knows, by the rules in force and the registries as they
// are now: nothing is cached. class (control when it names none) is the
// class the effect facet decides; every entity is decided for it, so the
// counts speak of the whole list. The facets effect, area, floor, domain
// and label each take several values, q searches the entity id and its
// name; group (area or domain) orders the list by that value first. A page
// follows the entity named by after. Only the rows of the page are decided
// for every class. A read that fails answers with an error and no rows.
func (a *API) inForce(w http.ResponseWriter, r *http.Request, _ string) {
	q := r.URL.Query()
	limit, ok := pageLimit(q.Get("limit"), inForcePageSize)
	if !ok {
		writeError(w, http.StatusBadRequest, KeyPageLimit)
		return
	}
	class := rules.Control
	if raw := q.Get("class"); raw != "" {
		class = rules.Class(raw)
	}
	if !slices.Contains(inForceClasses(), class) {
		writeError(w, http.StatusBadRequest, KeyInForceClass)
		return
	}
	group := q.Get("group")
	if group != "" && group != "area" && group != "domain" {
		writeError(w, http.StatusBadRequest, KeyInForceGroup)
		return
	}
	caller, ok := a.caller(w, q.Get("client"))
	if !ok {
		return
	}
	set, hash, ok := a.ruleSetInForce(w)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), readTimeout)
	defer cancel()
	all, snap, names, err := a.placeAll(ctx, set, caller, class)
	if err != nil {
		a.unreadable(w, r, err)
		return
	}
	if group != "" {
		groupBy(all, group, snap)
	}
	page, ok := inForceLister(names).cut(all, q, limit)
	if !ok {
		writeError(w, http.StatusBadRequest, KeyChangeCursor)
		return
	}
	rows := list[row]{Items: make([]row, 0, len(page.Items)), Total: page.Total, Next: page.Next, Facets: page.Facets}
	for i := range page.Items {
		rows.Items = append(rows.Items, a.decideRow(set, caller, snap, page.Items[i].target))
	}
	areas := snap.Areas()
	if areas == nil {
		areas = []resolve.AreaName{}
	}
	listRuns := cellOf(gate.DecideList(set, caller, rules.Read))
	writeJSON(w, struct {
		list[row]
		RulesHash string             `json:"rules_hash"`
		Client    clientShown        `json:"client"`
		Class     rules.Class        `json:"class"`
		ListRuns  cell               `json:"list_runs"`
		Areas     []resolve.AreaName `json:"areas"`
	}{rows, hash, clientShown{caller.Client, caller.Profile}, class, listRuns, areas})
}

// entityShape is an entity id in the form Core keeps it
// (helpers/config_validation.py:343 @78677c03648): a snapshot finds an
// entity only under that id.
var entityShape = regexp.MustCompile(`^[a-z0-9_]+\.[a-z0-9_]+$`)

type match struct {
	Rule   string       `json:"rule"`
	Effect rules.Effect `json:"effect"`
}

type targetShown struct {
	EntityID       string   `json:"entity_id"`
	InRegistry     bool     `json:"in_registry"`
	Devices        []string `json:"devices"`
	Area           string   `json:"area"`
	AreaName       string   `json:"area_name,omitempty"`
	Floor          string   `json:"floor"`
	Labels         []string `json:"labels"`
	DeviceClass    string   `json:"device_class"`
	Integration    string   `json:"integration"`
	EntityCategory string   `json:"entity_category"`
}

// explain shows, for one client and one entity, the row in-force shows,
// every rule that counts for each class, and what the rules select on.
func (a *API) explain(w http.ResponseWriter, r *http.Request, _ string) {
	q := r.URL.Query()
	id := q.Get("entity")
	if len(id) > 255 || !entityShape.MatchString(id) {
		writeError(w, http.StatusBadRequest, KeyEntityShape)
		return
	}
	caller, ok := a.caller(w, q.Get("client"))
	if !ok {
		return
	}
	set, hash, ok := a.ruleSetInForce(w)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), readTimeout)
	defer cancel()
	snap, err := resolve.ReadSnapshot(ctx, a.core, a.app, []string{id})
	if err != nil {
		a.unreadable(w, r, err)
		return
	}
	if !snap.Exists(id) {
		writeError(w, http.StatusNotFound, KeyEntityUnknown)
		return
	}
	t, err := snap.Entity(id)
	if err != nil {
		a.unreadable(w, r, err)
		return
	}
	shown := a.decideRow(set, caller, snap, t)
	matches := map[rules.Class][]match{}
	for class := range shown.Classes {
		matches[class] = []match{}
		for _, m := range rules.Explain(set, caller, class, t) {
			matches[class] = append(matches[class], match{m.Rule, m.Effect})
		}
	}
	writeJSON(w, struct {
		RulesHash string                  `json:"rules_hash"`
		Client    clientShown             `json:"client"`
		Row       row                     `json:"row"`
		Matches   map[rules.Class][]match `json:"matches"`
		Target    targetShown             `json:"target"`
	}{hash, clientShown{caller.Client, caller.Profile}, shown, matches, targetShown{
		EntityID: t.ID, InRegistry: t.InRegistry, Devices: nonNil(t.Devices), Area: t.Area, AreaName: shown.AreaName, Floor: t.Floor,
		Labels: nonNil(t.Labels), DeviceClass: t.DeviceClass, Integration: t.Integration, EntityCategory: t.EntityCategory,
	}})
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// ruleSetInForce reads the rule set and its hash. A broken set answers an
// error: the gate refuses every call then, and the page shows no rows.
func (a *API) ruleSetInForce(w http.ResponseWriter) ([]rules.Rule, string, bool) {
	set, hash, err := a.rules.InForce()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, KeyRulesNotInForce)
		return nil, "", false
	}
	return set, hash, true
}

// unreadable answers a failed read of Home Assistant. The error passes
// redaction before it is logged or shown.
func (a *API) unreadable(w http.ResponseWriter, r *http.Request, err error) {
	writeErrorWith(w, http.StatusBadGateway, KeyHomeAssistantUnread, nil, a.unreadText(r, err))
}

// unreadText logs a failed read of Home Assistant and returns its
// message, redacted.
func (a *API) unreadText(r *http.Request, err error) string {
	message, _ := redact.String(err.Error())
	a.logger.WarnContext(r.Context(), "home assistant could not be read for the page", slog.String("error", message))
	return message
}

// empty orders an empty group value after every other.
func empty(v string) int {
	if v == "" {
		return 1
	}
	return 0
}

// placeAll reads every entity Home Assistant knows and decides each for the
// class, with what the facets name areas, floors and labels by. A read that
// fails, or an entity that cannot be placed, fails the whole list.
func (a *API) placeAll(ctx context.Context, set []rules.Rule, caller rules.Caller, class rules.Class) (
	[]placed, *resolve.Snapshot, func(facet, value string) string, error,
) {
	ids, err := resolve.Entities(ctx, a.core)
	if err != nil {
		return nil, nil, nil, err
	}
	snap, err := resolve.ReadSnapshot(ctx, a.core, a.app, ids)
	if err != nil {
		return nil, nil, nil, err
	}
	floors, err := resolve.ReadRegistryNames(ctx, a.core, resolve.NameFloors)
	if err != nil {
		return nil, nil, nil, err
	}
	labels, err := resolve.ReadRegistryNames(ctx, a.core, resolve.NameLabels)
	if err != nil {
		return nil, nil, nil, err
	}
	locate := func(id string) (rules.Target, *rules.Target, error) {
		now, err := snap.Entity(id)
		return now, nil, err
	}
	all := make([]placed, 0, len(ids))
	for _, id := range ids {
		t, err := snap.Entity(id)
		if err != nil {
			return nil, nil, nil, err
		}
		p := placed{target: t, name: snap.Name(id)}
		if slices.Contains(classesOf(t.Domain()), class) {
			p.effect = string(a.decideClass(set, caller, snap, t, class, locate).Effect)
		}
		all = append(all, p)
	}
	names := func(facet, value string) string {
		switch facet {
		case "area":
			name, _ := snap.AreaName(value)
			return name
		case "floor":
			return floors[value]
		case "label":
			return labels[value]
		}
		return ""
	}
	return all, snap, names, nil
}

// groupBy orders the list by the group's value, the area by its name or the
// domain; entities without an area come last, and ties keep the order of
// the ids.
func groupBy(all []placed, group string, snap *resolve.Snapshot) {
	value := func(p *placed) string {
		if group == "domain" {
			return p.target.Domain()
		}
		name, _ := snap.AreaName(p.target.Area)
		return strings.ToLower(cmp.Or(name, p.target.Area))
	}
	slices.SortStableFunc(all, func(x, y placed) int {
		vx, vy := value(&x), value(&y)
		return cmp.Or(cmp.Compare(empty(vx), empty(vy)), cmp.Compare(vx, vy))
	})
}
