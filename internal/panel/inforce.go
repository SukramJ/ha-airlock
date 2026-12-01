// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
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
// it names no limit; inForcePageMax bounds the limit it may name.
const (
	inForcePageSize = 50
	inForcePageMax  = 200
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
	EntityID string               `json:"entity_id"`
	Area     string               `json:"area"`
	AreaName string               `json:"area_name,omitempty"`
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
	r := row{EntityID: t.ID, Area: t.Area, Domain: t.Domain(), Classes: map[rules.Class]cell{}}
	r.AreaName, _ = snap.AreaName(t.Area)
	for _, class := range classesOf(r.Domain) {
		var v gate.Verdict
		if class == rules.Read {
			v = gate.DecideItem(set, caller, class, t, false)
		} else {
			v = gate.DecideEntity(set, caller, class, a.app, snap, t.ID, locate)
		}
		r.Classes[class] = cellOf(v)
	}
	return r
}

type clientShown struct {
	ID      string `json:"id"`
	Profile string `json:"profile"`
}

// inForce shows, for one client, what the gate decides for every entity
// Home Assistant knows, by the rules in force and the registries as they
// are now: nothing is cached. The query may narrow it to one area, one
// domain and the ids that contain a text; the filters apply to the whole
// list, so the total and an empty page speak of every entity, and only
// the rows of the page asked for are decided. A page follows the entity
// id named by after, in the order of the ids. A read that fails answers
// with an error and no rows.
func (a *API) inForce(w http.ResponseWriter, r *http.Request, _ string) {
	q := r.URL.Query()
	limit, ok := pageLimit(q.Get("limit"), inForcePageSize, inForcePageMax)
	if !ok {
		writeError(w, http.StatusBadRequest, KeyPageLimit)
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
	ids, err := resolve.Entities(ctx, a.core)
	if err != nil {
		a.unreadable(w, r, err)
		return
	}
	if domain := q.Get("domain"); domain != "" {
		ids = slices.DeleteFunc(ids, func(id string) bool { return !strings.HasPrefix(id, domain+".") })
	}
	if text := strings.ToLower(q.Get("q")); text != "" {
		ids = slices.DeleteFunc(ids, func(id string) bool { return !strings.Contains(strings.ToLower(id), text) })
	}
	snap, err := resolve.ReadSnapshot(ctx, a.core, a.app, ids)
	if err != nil {
		a.unreadable(w, r, err)
		return
	}
	area := q.Get("area")
	matching := make([]rules.Target, 0, len(ids))
	for _, id := range ids {
		t, err := snap.Entity(id)
		if err != nil {
			a.unreadable(w, r, err)
			return
		}
		if area != "" && t.Area != area {
			continue
		}
		matching = append(matching, t)
	}
	// The ids come sorted from resolve.Entities, so the page after an id
	// starts at the first id above it.
	after := q.Get("after")
	start := 0
	if after != "" {
		// The first id above after: the ids are sorted.
		start, _ = slices.BinarySearchFunc(matching, after, func(t rules.Target, id string) int {
			if t.ID <= id {
				return -1
			}
			return 1
		})
	}
	end := min(start+limit, len(matching))
	rows := make([]row, 0, end-start)
	for i := start; i < end; i++ {
		rows = append(rows, a.decideRow(set, caller, snap, matching[i]))
	}
	next := ""
	if end < len(matching) && end > start {
		next = matching[end-1].ID
	}
	areas := snap.Areas()
	if areas == nil {
		areas = []resolve.AreaName{}
	}
	listRuns := cellOf(gate.DecideList(set, caller, rules.Read))
	writeJSON(w, struct {
		RulesHash string             `json:"rules_hash"`
		Client    clientShown        `json:"client"`
		ListRuns  cell               `json:"list_runs"`
		Rows      []row              `json:"rows"`
		Total     int                `json:"total"`
		Next      string             `json:"next"`
		Areas     []resolve.AreaName `json:"areas"`
	}{hash, clientShown{caller.Client, caller.Profile}, listRuns, rows, len(matching), next, areas})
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
