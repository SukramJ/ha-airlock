// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"cmp"
	"context"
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

// Client is an approved MCP client as the page offers it: the id the
// rules select on, the name it gave itself, and the profile its grant
// was approved with. Name is the client's own text and untrusted.
type Client struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Profile string `json:"profile"`
}

// clientsOf lists the approved clients, one entry per id and profile,
// ordered by id.
func (a *API) clientsOf() []Client {
	var out []Client
	for _, c := range a.clients() {
		if !slices.ContainsFunc(out, func(o Client) bool { return o.ID == c.ID && o.Profile == c.Profile }) {
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(x, y Client) int { return cmp.Or(cmp.Compare(x.ID, y.ID), cmp.Compare(x.Profile, y.Profile)) })
	return out
}

func (a *API) clientList(w http.ResponseWriter, _ *http.Request, _ string) {
	out := a.clientsOf()
	if out == nil {
		out = []Client{}
	}
	writeJSON(w, struct {
		Clients []Client `json:"clients"`
	}{out})
}

// caller is the caller a view is decided for: the client the query names,
// with the profile of its grant. The browser names the client only; the
// profile is the grant's, never the browser's. A client whose grants
// differ in profile is refused: the page could show only one of them.
func (a *API) caller(w http.ResponseWriter, id string) (rules.Caller, bool) {
	if id == "" {
		writeError(w, http.StatusBadRequest, "Name the client to show the rules for.")
		return rules.Caller{}, false
	}
	var profiles []string
	for _, c := range a.clientsOf() {
		if c.ID == id {
			profiles = append(profiles, c.Profile)
		}
	}
	switch len(profiles) {
	case 0:
		writeError(w, http.StatusNotFound, "No approved client has that id.")
		return rules.Caller{}, false
	case 1:
		return rules.Caller{Profile: profiles[0], Client: id}, true
	}
	writeError(w, http.StatusConflict, "The client holds grants of different profiles; revoke all but one.")
	return rules.Caller{}, false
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
// that can name it. It carries ids only.
type row struct {
	EntityID string               `json:"entity_id"`
	Area     string               `json:"area"`
	Domain   string               `json:"domain"`
	Classes  map[rules.Class]cell `json:"classes"`
}

// classesOf are the classes of call that can name an entity of the
// domain: every entity is read, controlled and configured as an entity;
// a helper's entity is configured as a helper as well.
func classesOf(domain string) []rules.Class {
	out := []rules.Class{rules.Read, rules.Control, rules.Configure(string(catalog.KindEntity))}
	if slices.Contains(catalog.HelperDomains(), domain) {
		out = append(out, rules.Configure(string(catalog.KindHelper)))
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
// are now: nothing is cached. The query may narrow it to one area and one
// domain. A read that fails answers with an error and no rows.
func (a *API) inForce(w http.ResponseWriter, r *http.Request, _ string) {
	q := r.URL.Query()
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
	snap, err := resolve.ReadSnapshot(ctx, a.core, a.app, ids)
	if err != nil {
		a.unreadable(w, r, err)
		return
	}
	area := q.Get("area")
	rows := make([]row, 0, len(ids))
	for _, id := range ids {
		t, err := snap.Entity(id)
		if err != nil {
			a.unreadable(w, r, err)
			return
		}
		if area != "" && t.Area != area {
			continue
		}
		rows = append(rows, a.decideRow(set, caller, snap, t))
	}
	listRuns := cellOf(gate.DecideList(set, caller, rules.Read))
	writeJSON(w, struct {
		RulesHash string      `json:"rules_hash"`
		Client    clientShown `json:"client"`
		ListRuns  cell        `json:"list_runs"`
		Rows      []row       `json:"rows"`
	}{hash, clientShown{caller.Client, caller.Profile}, listRuns, rows})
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
		writeError(w, http.StatusBadRequest, "That is not an entity id.")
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
		writeError(w, http.StatusNotFound, "Home Assistant does not know that entity.")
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
		EntityID: t.ID, InRegistry: t.InRegistry, Devices: nonNil(t.Devices), Area: t.Area, Floor: t.Floor,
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
		writeError(w, http.StatusServiceUnavailable, "ha-airlock refuses every call: its rules are not the ones last recorded.")
		return nil, "", false
	}
	return set, hash, true
}

// unreadable answers a failed read of Home Assistant. The error passes
// redaction before it is logged or shown.
func (a *API) unreadable(w http.ResponseWriter, r *http.Request, err error) {
	message, _ := redact.String(err.Error())
	a.logger.WarnContext(r.Context(), "home assistant could not be read for the page", slog.String("error", message))
	writeError(w, http.StatusBadGateway, "Home Assistant could not be read: "+message)
}
