// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/confinement"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/restored"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
	"github.com/SukramJ/ha-airlock/internal/watch"
)

// auditPageSize is the number of records an audit request returns when it
// names no limit; pageMax bounds every list.
const (
	auditPageSize = 25
)

// Rules is the owner's rule set as the API shows and changes it, and the
// set in force with its hash, as the gate decides by it. The page is the
// only place the rules are changed (ADR 0007, "Where the rules live"); the
// write methods take a rulestore.Administrator, so this interface reaches
// them, and a repository guard lets only the composition root import this
// package.
type Rules interface {
	View() rulestore.View
	InForce() ([]rules.Rule, string, error)
	Apply(ctx context.Context, base string, text []byte, by rulestore.Administrator) error
	Accept(ctx context.Context, shown string, by rulestore.Administrator) error
	Reset(ctx context.Context, by rulestore.Administrator) error
}

// Journal is the audit log the API shows.
type Journal interface {
	Read(ctx context.Context, before uint64, limit int, filter audit.Filter) (audit.Page, error)
	Segments() ([]audit.SegmentInfo, error)
	RemoveSegments(ctx context.Context, through uint64, by string) error
}

// Config is what the API is built from. Every field is required but App,
// which is empty while the slug of ha-airlock's own App is unknown: the
// gate then controls and configures nothing, and the page shows that.
type Config struct {
	Guard   *Guard
	Version string
	// Halt is the kill switch the page shows and operates.
	Halt  KillSwitch
	Rules Rules
	Audit Journal
	// Core is what the rules in force are shown against; App is the slug
	// the gate is given.
	Core resolve.Core
	App  string
	// Clients are the approved and the waiting clients, with decide and
	// revoke.
	Clients Clients
	// Changes is the journal of configuration changes, with undo.
	Changes Changes
	// Approvals are the calls that wait for an administrator's decision.
	Approvals Approvals
	// Forecaster foresees a call for the what-if; Tools are the tools the
	// gate is given, which the page offers for it.
	Forecaster Forecaster
	Tools      []catalog.Tool
	// Writer lists what ha-airlock wrote that acts, against the rules of
	// today.
	Writer Writer
	// Notices are what the owner must know about the App's files, such as
	// a policy file an earlier version read; the status carries them.
	// None is the usual case.
	Notices []Notice
	// Standing are the notices that come and go while the server runs
	// (Room), asked for at every status; nil has none.
	Standing func() []Notice
	// Prefs is what each administrator chose for the page, such as its
	// language.
	Prefs Preferences
	// Watcher is the watch over the registries: what a change in Home
	// Assistant opened.
	Watcher Watcher
	// Restores says whether the data came from a backup no administrator
	// has acknowledged; the status carries it.
	Restores Restores
	// Sessions is the work session, which only the page opens, ends and
	// acknowledges.
	Sessions Sessions
	// Confinement is what the kernel confines the process to, read at
	// start (ADR 0038); the status carries it. The zero value is an
	// unknown confinement, which the page shows as such.
	Confinement confinement.State
	Logger      *slog.Logger
}

// API is the sidebar page's JSON interface under api/v1.
type API struct {
	guard   *Guard
	version string
	halt    KillSwitch
	rules   Rules
	audit   Journal
	core    resolve.Core
	app     string
	clients Clients
	changes Changes
	// approvals are the waiting calls; their entities' states are read
	// from core.
	approvals Approvals
	// forecaster and tools serve the what-if.
	forecaster Forecaster
	tools      []catalog.Tool
	writer     Writer
	notices    []Notice
	standing   func() []Notice
	restores   Restores
	sessions   Sessions
	prefs      Preferences
	watcher    Watcher
	confined   confinement.State
	// prefsMu orders the read, change and store of one administrator's
	// choices, so that a language saved beside a filter loses neither.
	prefsMu sync.Mutex
	logger  *slog.Logger
	bundle  *bundle
}

// New returns the API. A missing collaborator is an error: a route never
// answers without what it shows.
func New(cfg Config) (*API, error) {
	switch {
	case cfg.Guard == nil:
		return nil, errors.New("panel: no guard")
	case cfg.Halt == nil:
		return nil, errors.New("panel: no kill switch")
	case cfg.Rules == nil:
		return nil, errors.New("panel: no rule set")
	case cfg.Audit == nil:
		return nil, errors.New("panel: no audit log")
	case cfg.Core == nil:
		return nil, errors.New("panel: no Home Assistant")
	case cfg.Clients == nil:
		return nil, errors.New("panel: no clients")
	case cfg.Changes == nil:
		return nil, errors.New("panel: no journal of changes")
	case cfg.Approvals == nil:
		return nil, errors.New("panel: no waiting calls")
	case cfg.Forecaster == nil:
		return nil, errors.New("panel: no forecaster")
	case cfg.Writer == nil:
		return nil, errors.New("panel: no listing of what was written")
	case len(cfg.Tools) == 0:
		return nil, errors.New("panel: no tools")
	case cfg.Prefs == nil:
		return nil, errors.New("panel: no preferences")
	case cfg.Watcher == nil:
		return nil, errors.New("panel: no watch over the registries")
	case cfg.Restores == nil:
		return nil, errors.New("panel: no restores")
	case cfg.Sessions == nil:
		return nil, errors.New("panel: no work session")
	case cfg.Logger == nil:
		return nil, errors.New("panel: no logger")
	}
	b, err := embedded()
	if err != nil {
		return nil, err
	}
	return &API{
		guard: cfg.Guard, version: cfg.Version, halt: cfg.Halt, rules: cfg.Rules, audit: cfg.Audit,
		core: cfg.Core, app: cfg.App, clients: shownClients{cfg.Clients}, changes: cfg.Changes, approvals: cfg.Approvals, forecaster: cfg.Forecaster, tools: cfg.Tools, writer: cfg.Writer,
		notices: append([]Notice{}, cfg.Notices...), standing: cfg.Standing, restores: cfg.Restores, sessions: cfg.Sessions, prefs: cfg.Prefs, watcher: cfg.Watcher, confined: cfg.Confinement, logger: cfg.Logger, bundle: b,
	}, nil
}

// Route is a method and a path the API answers. The paths are relative to
// the address Ingress gives the App.
type Route struct {
	Method, Path string
}

type route struct {
	Route
	handle func(a *API, w http.ResponseWriter, r *http.Request, userID string)
	// limit bounds the body of a route that is not a GET; zero is
	// BodyLimit.
	limit int64
}

// table is every route of the API. Register mounts exactly these, each
// behind the guard, and Routes lists them, so a test that walks Routes
// reaches every route there is.
func table() []route {
	return []route{
		{Route{http.MethodGet, "/api/v1/status"}, (*API).status, 0},
		{Route{http.MethodGet, "/api/v1/rules"}, (*API).ruleSet, 0},
		{Route{http.MethodPost, "/api/v1/rules/check"}, (*API).checkRules, RulesBodyLimit},
		{Route{http.MethodPost, "/api/v1/rules"}, (*API).applyRules, RulesBodyLimit},
		{Route{http.MethodPost, "/api/v1/rules/accept"}, (*API).acceptRules, 0},
		{Route{http.MethodPost, "/api/v1/rules/reset"}, (*API).resetRules, 0},
		{Route{http.MethodGet, "/api/v1/presets"}, (*API).presetList, 0},
		{Route{http.MethodGet, "/api/v1/audit"}, (*API).auditLog, 0},
		{Route{http.MethodGet, "/api/v1/clients"}, (*API).clientList, 0},
		{Route{http.MethodGet, "/api/v1/clients/waiting"}, (*API).waitingClients, 0},
		{Route{http.MethodPost, "/api/v1/clients/decide"}, (*API).decideClient, 0},
		{Route{http.MethodPost, "/api/v1/clients/revoke"}, (*API).revoke, 0},
		{Route{http.MethodGet, "/api/v1/in-force"}, (*API).inForce, 0},
		{Route{http.MethodGet, "/api/v1/explain"}, (*API).explain, 0},
		{Route{http.MethodGet, "/api/v1/names"}, (*API).names, 0},
		{Route{http.MethodGet, "/api/v1/tools"}, (*API).toolList, 0},
		{Route{http.MethodPost, "/api/v1/what-if"}, (*API).whatIf, 0},
		{Route{http.MethodGet, "/api/v1/changes"}, (*API).changeList, 0},
		{Route{http.MethodPost, "/api/v1/changes/undo"}, (*API).undo, 0},
		{Route{http.MethodPost, "/api/v1/changes/forget"}, (*API).forget, 0},
		{Route{http.MethodGet, "/api/v1/written"}, (*API).written, 0},
		{Route{http.MethodGet, "/api/v1/opened"}, (*API).opened, 0},
		{Route{http.MethodPost, "/api/v1/opened/acknowledge"}, (*API).acknowledgeOpened, 0},
		{Route{http.MethodGet, "/api/v1/approvals"}, (*API).approvalList, 0},
		{Route{http.MethodPost, "/api/v1/approvals/decide"}, (*API).decide, 0},
		{Route{http.MethodGet, "/api/v1/session"}, (*API).session, 0},
		{Route{http.MethodGet, "/api/v1/session/apps"}, (*API).sessionApps, 0},
		{Route{http.MethodGet, "/api/v1/session/acts"}, (*API).sessionActs, 0},
		{Route{http.MethodPost, "/api/v1/session/open"}, (*API).openWorkSession, 0},
		{Route{http.MethodPost, "/api/v1/session/end"}, (*API).endSession, 0},
		{Route{http.MethodPost, "/api/v1/session/undo"}, (*API).undoSession, 0},
		{Route{http.MethodPost, "/api/v1/session/acknowledge"}, (*API).acknowledgeSession, 0},
		{Route{http.MethodPost, "/api/v1/halt"}, (*API).setHalt, 0},
		{Route{http.MethodPost, "/api/v1/restore/acknowledge"}, (*API).acknowledgeRestore, 0},
		{Route{http.MethodPost, "/api/v1/audit/remove"}, (*API).removeSegments, 0},
		{Route{http.MethodGet, "/api/v1/preferences"}, (*API).preferences, 0},
		{Route{http.MethodPost, "/api/v1/preferences"}, (*API).setPreferences, 0},
		{Route{http.MethodGet, "/api/v1/filters"}, (*API).savedFilters, 0},
		{Route{http.MethodPost, "/api/v1/filters"}, (*API).saveFilter, 0},
		{Route{http.MethodPost, "/api/v1/filters/delete"}, (*API).deleteFilter, 0},
	}
}

// Routes lists the routes Register mounts.
func Routes() []Route {
	t := table()
	out := make([]Route, len(t))
	for i := range t {
		out[i] = t[i].Route
	}
	return out
}

// Register mounts every route on mux, behind the guard, and the
// application's shell and files behind the administrator check.
func (a *API) Register(mux *http.ServeMux) {
	a.registerApp(mux)
	for _, rt := range table() {
		handle, limit := rt.handle, rt.limit
		if limit == 0 {
			limit = BodyLimit
		}
		mux.Handle(rt.Method+" "+rt.Path, a.guard.ProtectWithin(limit, func(w http.ResponseWriter, r *http.Request, userID string) {
			handle(a, w, r, userID)
		}))
	}
}

func (a *API) status(w http.ResponseWriter, _ *http.Request, _ string) {
	view := a.rules.View()
	notices := a.notices
	if a.standing != nil {
		notices = append(slices.Clone(notices), a.standing()...)
	}
	watching := a.watcher.State()
	watching.Error = legible(watching.Error)
	writeJSON(w, struct {
		Version     string `json:"version"`
		Halted      bool   `json:"halted"`
		RulesHash   string `json:"rules_hash"`
		RulesBroken string `json:"rules_broken,omitempty"`
		BundleHash  string `json:"bundle_hash"`
		// Notices is never null, so the page need not tell null from none.
		Notices []Notice `json:"notices"`
		// Restored is the restore that waits to be acknowledged.
		Restored *restored.Pending `json:"restored,omitempty"`
		// Watch is the watch over the registries, from memory: a poll of
		// the status reads nothing of Home Assistant.
		Watch watch.State `json:"watch"`
		// Confinement is the process's AppArmor label as read at start.
		Confinement confinement.State `json:"confinement"`
	}{a.version, a.halt.Engaged(), view.Hash, legible(view.Broken), a.bundle.hash, notices, a.restores.Pending(), watching, a.confined})
}

func (a *API) ruleSet(w http.ResponseWriter, _ *http.Request, _ string) {
	view := a.rules.View()
	writeJSON(w, struct {
		Text       string         `json:"text"`
		Hash       string         `json:"hash"`
		Count      int            `json:"count"`
		Broken     string         `json:"broken"`
		Acceptable bool           `json:"acceptable"`
		Classes    []classOffered `json:"classes"`
	}{view.Text, view.Hash, view.Rules, legible(view.Broken), view.Acceptable, classesOffered(a.tools)})
}

// classOffered is a class of call a rule can govern, with the effects a
// rule governing it may have, for the rule editor's form. Whole says a
// rule over the class must select all with no exception: a system action
// has no subject to select (ADR 0018, decision 3). LocalOnly says the
// class is closed to the remote profile before the rules, so that the form
// says a rule naming that profile decides nothing for it (ADR 0023). The
// rule set itself is still judged by the server when it is checked.
type classOffered struct {
	Class     rules.Class    `json:"class"`
	Effects   []rules.Effect `json:"effects"`
	Whole     bool           `json:"whole"`
	LocalOnly bool           `json:"local_only"`
}

// classesOffered lists every class: read, diagnose, files, control, the
// configuration of each kind of the catalogue and each system action a
// served tool is.
func classesOffered(tools []catalog.Tool) []classOffered {
	all := make([]rules.Class, 0, 4+len(catalog.Kinds()))
	all = append(all, rules.Read, rules.Diagnose, rules.Files, rules.Control)
	for _, kind := range catalog.Kinds() {
		all = append(all, rules.Configure(string(kind)))
	}
	for i := range tools {
		class := tools[i].Class
		if _, ok := class.SystemKind(); ok && !slices.Contains(all, class) {
			all = append(all, class)
		}
	}
	out := make([]classOffered, 0, len(all))
	for _, c := range all {
		_, system := c.SystemKind()
		offered := classOffered{Class: c, Effects: []rules.Effect{}, Whole: system, LocalOnly: c.LocalOnly()}
		for _, e := range []rules.Effect{rules.Allow, rules.Ask, rules.Deny} {
			if c.Accepts(e) {
				offered.Effects = append(offered.Effects, e)
			}
		}
		out = append(out, offered)
	}
	return out
}

// record is an audit record, with its number, time and hash, and, where it
// is half of a write, the other half. Its arguments are as the log file
// holds them, and Shown the text the page shows of them: decoded in the
// browser, a number beyond 2^53 would be shown rounded. Every other text a
// client or Home Assistant wrote is as the page shows it.
type record struct {
	Seq  uint64    `json:"seq"`
	Time time.Time `json:"time"`
	Hash string    `json:"hash"`
	audit.Entry
	Shown string `json:"arguments_shown,omitempty"`
	Pair  *pair  `json:"pair,omitempty"`
	// Carried is, on a line that repeats a record of an earlier segment of
	// the log, that record.
	Carried *record `json:"carried,omitempty"`
}

// pair is the other half of a write (ADR 0012): an outcome's intent, with
// the arguments only the intent holds, or an intent's outcome.
type pair struct {
	Seq       uint64          `json:"seq"`
	Time      time.Time       `json:"time"`
	Event     string          `json:"event"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
	Shown     string          `json:"arguments_shown,omitempty"`
}

// recordOf is a record of the log as the page shows it.
func recordOf(rec *audit.Record) record {
	out := record{Seq: rec.Seq, Time: rec.Time.UTC(), Hash: rec.Hash, Entry: rec.Entry, Shown: string(readable(rec.Arguments))}
	out.Tool, out.Result, out.Diff, out.Facts = legible(rec.Tool), legible(rec.Result), legible(rec.Diff), legible(rec.Facts)
	out.Files = slices.Clone(rec.Files)
	for i := range out.Files {
		out.Files[i].Path = legible(out.Files[i].Path)
	}
	return out
}

// openIntent is a write announced in the log that no record closes yet.
type openIntent struct {
	Seq    uint64    `json:"seq"`
	Time   time.Time `json:"time"`
	Event  string    `json:"event"`
	Client string    `json:"client,omitempty"`
	Tool   string    `json:"tool,omitempty"`
}

// auditLog returns up to limit records older than after that the filter
// selects, newest first, in the page's list shape. The facets decision,
// client, tool, event and rule each take several values (any of them
// selects a record), q searches the records' text, arguments included.
// Total and the facets count the records first to last, the segments of
// the log that were read for the page (ADR 0054): the one that takes the
// lines now, and older ones as far as the page needs. Next is the after of
// the next page, empty when there is none; a page can be empty and have
// one, where an older segment may hold a match. Segments lists the log's
// segments where it has more than one, with those that are broken or gone.
// A log whose chain
// breaks returns the records before the break and says where it broke,
// whatever the filter. Announcements=hide leaves out the records that
// announce a write, so each write is listed and counted once, by its
// outcome. Open and unknown name, for the whole log, the writes announced
// and not closed, and those closed as outcome_unknown.
func (a *API) auditLog(w http.ResponseWriter, r *http.Request, _ string) {
	query := r.URL.Query()
	var after uint64
	if raw := query.Get("after"); raw != "" {
		n, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, KeyAuditRecordNumber)
			return
		}
		after = n
	}
	limit, ok := pageLimit(query.Get("limit"), auditPageSize)
	if !ok {
		writeError(w, http.StatusBadRequest, KeyPageLimit)
		return
	}
	hide := false
	switch announcements := query["announcements"]; {
	case len(announcements) > 1:
		writeError(w, http.StatusBadRequest, KeyAuditAnnouncements)
		return
	case len(announcements) == 0 || announcements[0] == "":
	case announcements[0] == "hide":
		hide = true
	default:
		writeError(w, http.StatusBadRequest, KeyAuditAnnouncements)
		return
	}
	filter := audit.Filter{
		HideAnnouncements: hide,
		Decision:          selected(query, string(audit.FacetDecision)), Client: selected(query, string(audit.FacetClient)),
		Tool: selected(query, string(audit.FacetTool)), Event: selected(query, string(audit.FacetEvent)),
		Rule: selected(query, string(audit.FacetRule)), Query: query.Get("q"),
	}
	page, err := a.audit.Read(r.Context(), after, limit, filter)
	out := struct {
		list[record]
		Verified uint64       `json:"verified"`
		First    uint64       `json:"first,omitempty"`
		Last     uint64       `json:"last,omitempty"`
		Broken   string       `json:"broken,omitempty"`
		Open     []openIntent `json:"open,omitempty"`
		Unknown  []uint64     `json:"unknown,omitempty"`

		Segments []audit.SegmentInfo `json:"segments,omitempty"`
	}{list: list[record]{Items: make([]record, 0, len(page.Records)), Total: page.Total, Facets: map[string][]facetValue{}}, Verified: page.Verified, First: page.First, Last: page.Last}
	switch {
	case errors.Is(err, audit.ErrBroken):
		out.Broken = legible(err.Error())
	case err != nil:
		a.logger.ErrorContext(r.Context(), "audit log could not be read", slog.Any("error", err))
		writeError(w, http.StatusInternalServerError, KeyAuditUnread)
		return
	}
	for i := range page.Records {
		rec := &page.Records[i]
		item := recordOf(rec)
		if c := rec.Carried; c != nil {
			carried := recordOf(c)
			item.Carried = &carried
		}
		if other, ok := page.Pairs[rec.Seq]; ok {
			item.Pair = &pair{Seq: other.Seq, Time: other.Time.UTC(), Event: other.Event, Arguments: other.Arguments, Shown: string(readable(other.Arguments))}
		}
		out.Items = append(out.Items, item)
	}
	// A broken chain says nothing of the writes left open: the walk stopped
	// before it could know.
	if out.Broken == "" {
		for i := range page.Open {
			o := &page.Open[i]
			out.Open = append(out.Open, openIntent{Seq: o.Seq, Time: o.Time.UTC(), Event: o.Event, Client: o.Client, Tool: legible(o.Tool)})
		}
		out.Unknown = page.Unknown
	}
	for _, facet := range audit.Facets {
		out.setFacet(string(facet), page.Facets[facet], nil)
	}
	if page.Next != 0 {
		out.Next = strconv.FormatUint(page.Next, 10)
	}
	if out.Segments, err = a.segments(); err != nil {
		a.logger.ErrorContext(r.Context(), "audit log's segments could not be listed", slog.Any("error", err))
		writeError(w, http.StatusInternalServerError, KeyAuditUnread)
		return
	}
	writeJSON(w, out)
}

// segments lists the audit log's segments, none where the log is one file.
func (a *API) segments() ([]audit.SegmentInfo, error) {
	segments, err := a.audit.Segments()
	if err != nil || len(segments) < 2 {
		return nil, err
	}
	for i := range segments {
		segments[i].Reason = legible(segments[i].Reason)
	}
	return segments, nil
}

// pageLimit reads the limit a list request names: def where it names none,
// at most pageMax. A limit that is not a positive number is refused rather
// than read as another.
func pageLimit(raw string, def int) (int, bool) {
	if raw == "" {
		return def, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, false
	}
	return min(n, pageMax), true
}

// writeJSON writes v as a successful answer. v is one of this package's own
// shapes; a value that cannot be encoded is a defect and answers 500.
func writeJSON(w http.ResponseWriter, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		writeError(w, http.StatusInternalServerError, KeyAnswerNotEncoded)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(append(data, '\n'))
}
