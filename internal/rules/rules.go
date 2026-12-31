// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package rules decides a tool call against the owner's rules (ADR 0007).
//
// A rule names the clients it applies to, a subject over Home Assistant's
// own selectors, the action classes it governs and one effect. Every
// enabled rule that applies to the caller, governs the class and matches a
// target counts; the strictest effect wins, deny over ask over allow, and
// no match denies. The result therefore does not depend on the order of
// the rules, and adding an allow never loosens it.
//
// The package does no I/O. It decides against targets that a resolver has
// already read from the registries; the gate is the only caller that
// enforces, and the sidebar page calls the same functions to explain.
package rules

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Effect is what a rule, or a decision, says about a call.
type Effect string

const (
	// Allow lets the call run.
	Allow Effect = "allow"
	// Ask lets the call run once an administrator approved exactly this
	// call (ADR 0005, ADR 0006).
	Ask Effect = "ask"
	// Deny refuses the call. No other rule can lift it.
	Deny Effect = "deny"
)

// strictness orders the effects; an unknown effect is the strictest.
func (e Effect) strictness() int {
	switch e {
	case Allow:
		return 0
	case Ask:
		return 1
	case Deny:
		return 2
	}
	return 2
}

// stricter returns the stricter of two effects.
func stricter(a, b Effect) Effect {
	if b.strictness() > a.strictness() {
		return b
	}
	return a
}

func (e Effect) valid() bool { return e == Allow || e == Ask || e == Deny }

// Class is the kind of action a tool performs.
type Class string

const (
	// Read is reading entities, their history, and the areas, floors and
	// labels. A read is filtered, never parked for approval.
	Read Class = "read"
	// Diagnose is reading about the system: logs, repairs, config entries,
	// traces. Its results are free text that no rule can filter.
	Diagnose Class = "diagnose"
	// Control is acting on a device or helper.
	Control Class = "control"
	// Files is reading Home Assistant's configuration files (ADR 0020,
	// decision 6). Like a diagnosis, its results are free text that no
	// rule can filter, so it is decided over all.
	Files Class = "files"
)

// Reads says whether the class only reads: allowed or denied, never parked
// for approval, and filtered where its items can be told apart.
func (c Class) Reads() bool { return c == Read || c == Diagnose || c == Files }

// configurePrefix starts the class of every kind of configuration.
const configurePrefix = "configure:"

// kindShape is the shape of a kind of configuration.
var kindShape = regexp.MustCompile(`^[a-z][a-z_]{0,31}$`)

// Configure is the class of changing one kind of configuration (ADR 0006).
func Configure(kind string) Class { return Class(configurePrefix + kind) }

// Kind returns the kind of configuration a configure class names.
func (c Class) Kind() (string, bool) {
	kind, ok := strings.CutPrefix(string(c), configurePrefix)
	if !ok || !kindShape.MatchString(kind) {
		return "", false
	}
	return kind, true
}

// systemPrefix starts the class of every kind of system action.
const systemPrefix = "system:"

// The system actions (ADR 0018, decision 3).
const (
	// SystemBackup is starting a backup of Home Assistant.
	SystemBackup Class = systemPrefix + "backup"
	// SystemRestart is restarting Home Assistant's Core.
	SystemRestart Class = systemPrefix + "restart"
	// SystemApp is starting, stopping or restarting an App (ADR 0019,
	// decision 5).
	SystemApp Class = systemPrefix + "app"
	// SystemUpdate is installing an update of an App or of Core
	// (ADR 0019, decision 7).
	SystemUpdate Class = systemPrefix + "update"
)

// System is the class of one kind of system action (ADR 0018).
func System(kind string) Class { return Class(systemPrefix + kind) }

// SystemKind returns the kind of system action a system class names.
func (c Class) SystemKind() (string, bool) {
	kind, ok := strings.CutPrefix(string(c), systemPrefix)
	if !ok || !kindShape.MatchString(kind) {
		return "", false
	}
	return kind, true
}

// Kinds are the classes that name a kind: of every kind of configuration a
// tool changes and every system action there is. The engine cannot import
// the catalogue, so they are listed here; a test holds them equal.
func Kinds() []Class {
	return []Class{
		Configure("helper"), Configure("area"), Configure("label"), Configure("entity"),
		Configure("scene"), Configure("script"), Configure("automation"), Configure("dashboard"),
		SystemBackup, SystemRestart, SystemApp, SystemUpdate,
	}
}

func (c Class) valid() bool {
	if c.Reads() || c == Control {
		return true
	}
	if _, ok := c.SystemKind(); ok {
		return true
	}
	_, ok := c.Kind()
	return ok
}

// Accepts says whether a rule governing the class may have the effect.
// Reads take allow or deny, control takes all three, configuration and a
// system action take ask or deny: neither runs without an approval
// (ADR 0006, ADR 0018).
func (c Class) Accepts(e Effect) bool {
	switch {
	case !e.valid():
		return false
	case c.Reads():
		return e != Ask
	case c == Control:
		return true
	}
	if _, ok := c.SystemKind(); ok {
		return e != Allow
	}
	if _, ok := c.Kind(); ok {
		return e != Allow
	}
	return false
}

// bound is the least strict effect the class accepts that is not looser
// than e. Validate refuses a rule set that would need it; Decide applies
// it anyway, so that a rule set that bypassed validation still cannot
// allow a change of configuration or park a read.
func (c Class) bound(e Effect) Effect {
	for _, candidate := range []Effect{Allow, Ask, Deny} {
		if candidate.strictness() >= e.strictness() && c.Accepts(candidate) {
			return candidate
		}
	}
	return Deny
}

// LocalOnly says whether the class is closed to a client of a profile
// other than local before the rules: a change of configuration, a system
// action and a read of files (ADR 0023, decisions 1 and 8). A rule naming
// the remote profile with such a class decides nothing for it.
func (c Class) LocalOnly() bool {
	if c == Files {
		return true
	}
	if _, ok := c.SystemKind(); ok {
		return true
	}
	_, ok := c.Kind()
	return ok
}

// Opens says whether an enabled rule of the set opens anything to the
// caller by naming it, its client or its profile: with an effect bound
// short of deny, for a class its profile can be opened to. A caller of a
// profile other than local is opened to by nothing else (ADR 0023,
// decision 7), so a grant Opens is false for is refused every call; the
// page says so.
func Opens(set []Rule, c Caller) bool {
	for i := range set {
		r := &set[i]
		named := len(r.Clients.Client) > 0 || len(r.Clients.Profile) > 0
		if !r.Enabled || !named || !r.Clients.applies(c, Deny) {
			continue
		}
		for _, class := range r.Classes {
			if class.bound(r.Effect) != Deny && (c.Profile == ProfileLocal || !class.LocalOnly()) {
				return true
			}
		}
	}
	return false
}

// The profiles a client can be given (ADR 0004).
const (
	ProfileLocal  = "local"
	ProfileRemote = "remote"
)

// Clients is whom a rule applies to: the clients of the profiles it
// names, the clients it names by id, or, when both lists are empty, every
// client — but a rule for every client opens only to the local profile.
// A list is a union: the rule counts for each caller one entry names
// (ADR 0040). A client of the remote profile is opened to only by a rule
// that names it, or names its profile (ADR 0023, decision 7): a rule
// written for every client never opens anything to a client used away
// from home, and the first start's rule set opens nothing to it; its
// denial binds every client. A client is named by its id, so a rule that
// names it counts for every profile it holds a grant in.
type Clients struct {
	Profile Names `json:"profile,omitempty"`
	Client  Names `json:"client,omitempty"`
}

// Names is a list of profiles or client ids. In the file one name is a
// string and more are a list (ADR 0040): a rule set without a list is
// stored in the bytes, and so under the hash, it had before lists were
// read, and an older server still reads it.
type Names []string

// errNamesNobody refuses an empty list: read as absent, it would turn a
// rule whose last name was deleted into a rule for every local client,
// wider by a deletion.
var errNamesNobody = errors.New("clients hold an empty list; leave the key out for every client")

// MarshalJSON writes one name as a string and more as a list.
func (n Names) MarshalJSON() ([]byte, error) {
	if len(n) == 1 {
		return json.Marshal(n[0])
	}
	return json.Marshal([]string(n))
}

// errNameEmpty refuses an empty name: read as no name, it would turn a rule
// for one client into a rule for every local client. No server wrote one:
// the key is left out where there is no name (omitempty, since the first
// rule set was stored).
var errNameEmpty = errors.New("clients hold an empty name; leave the key out for every client")

// UnmarshalJSON reads a string, as every rule set before ADR 0040 holds
// it, or a list of strings.
func (n *Names) UnmarshalJSON(data []byte) error {
	// null leaves the name as it is, as it left the string before: a
	// duplicate key ending in null must not turn a named rule into one for
	// every client.
	if string(bytes.TrimSpace(data)) == "null" {
		return nil
	}
	var one string
	if err := json.Unmarshal(data, &one); err == nil {
		if one == "" {
			return errNameEmpty
		}
		*n = Names{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(data, &many); err != nil {
		return fmt.Errorf("clients: a name is a string or a list of strings: %w", err)
	}
	// An empty list is kept as one, not as no name: Validate refuses it.
	*n = Names(many)
	return nil
}

// Caller is the client a call comes from.
type Caller struct {
	Profile string
	Client  string
}

// applies says whether a rule for these clients with the effect counts
// for the caller. The effect is the one the rule has for the class, bound
// as Explain binds it: only an opening one is kept from a caller of
// another profile than local.
func (c Clients) applies(to Caller, effect Effect) bool {
	switch {
	case len(c.Client) > 0:
		return slices.Contains(c.Client, to.Client)
	case len(c.Profile) > 0:
		return slices.Contains(c.Profile, to.Profile)
	}
	return to.Profile == ProfileLocal || effect == Deny
}

// Selector is a subject: a set of Home Assistant's selectors. Within one
// list the ids are alternatives; the non-empty lists must all match. All
// matches everything and stands alone. A selector holds ids, never names:
// a name is mutable text from Home Assistant and untrusted.
type Selector struct {
	All              bool     `json:"all,omitempty"`
	Entities         []string `json:"entities,omitempty"`
	Domains          []string `json:"domains,omitempty"`
	Devices          []string `json:"devices,omitempty"`
	Areas            []string `json:"areas,omitempty"`
	Floors           []string `json:"floors,omitempty"`
	Labels           []string `json:"labels,omitempty"`
	DeviceClasses    []string `json:"device_classes,omitempty"`
	Integrations     []string `json:"integrations,omitempty"`
	EntityCategories []string `json:"entity_categories,omitempty"`
	// Statistics are external statistics by their exact ids, such as
	// tibber:energy_home (ADR 0044). The list reaches nothing else.
	Statistics []string `json:"statistics,omitempty"`
}

// lists returns every list with its name, in a fixed order.
func (s Selector) lists() []namedList {
	return []namedList{
		{"entities", s.Entities},
		{"domains", s.Domains},
		{"devices", s.Devices},
		{"areas", s.Areas},
		{"floors", s.Floors},
		{"labels", s.Labels},
		{"device_classes", s.DeviceClasses},
		{"integrations", s.Integrations},
		{"entity_categories", s.EntityCategories},
		{"statistics", s.Statistics},
	}
}

type namedList struct {
	name string
	ids  []string
}

// empty says whether the selector names nothing at all.
func (s Selector) empty() bool {
	if s.All {
		return false
	}
	for _, l := range s.lists() {
		if len(l.ids) > 0 {
			return false
		}
	}
	return true
}

// TargetKind is what a target is.
type TargetKind int

const (
	// TargetNone is a call about no subject: a list of the system's log,
	// or the creation of a helper.
	TargetNone TargetKind = iota
	// TargetEntity is an entity.
	TargetEntity
	// TargetArea is an area of the area registry.
	TargetArea
	// TargetFloor is a floor of the floor registry.
	TargetFloor
	// TargetLabel is a label of the label registry.
	TargetLabel
	// TargetDashboard is a dashboard, by its url_path. No selector list
	// reaches it: only a rule over all matches (ADR 0017, decision 2).
	TargetDashboard
	// TargetApp is an App of the Supervisor, by its slug. No selector list
	// reaches it: only a rule over all matches (ADR 0019, decision 5).
	TargetApp
	// TargetStatistic is an external statistic of the recorder, by its id
	// <source>:<name> (ADR 0044). Core records nothing beside it that a
	// selector reads, no entity, device, area or label
	// (components/recorder/db_schema.py:758-775 @357c709e39a): a rule over
	// all matches it, a rule over the integration that is its source, and a
	// rule that names its id in statistics.
	TargetStatistic
)

// Target is one subject of a call, resolved from the registries. The
// engine reads nothing itself; what a field holds is the resolver's
// responsibility, as noted per field.
type Target struct {
	Kind TargetKind
	// ID is the entity id, the id of the area, floor or label, or a
	// dashboard's url_path, an App's slug, or an external statistic's id.
	// Empty for TargetNone.
	ID string
	// InRegistry says whether an entity has an entry in the entity
	// registry. An entity without one has no device, area, label,
	// integration or category to select on, and those selectors never
	// match it, whatever the other fields hold.
	InRegistry bool
	// Devices are the entity's device and every device above it by
	// parent_device_id, so that selecting a device reaches its child
	// devices as Core's target expansion does (helpers/target.py:167-176
	// @78677c03648). Core does not follow via_device_id there, and neither
	// does a selector.
	Devices []string
	// Area is an entity's own area, else its device's. For TargetArea it
	// is unused; the area is ID.
	Area string
	// Floor is the floor of Area, or of the area that is the target.
	Floor string
	// Labels are, for an entity, the labels of the entity, its device and
	// its area; for an area, the area's own labels.
	Labels []string
	// DeviceClass is the class Home Assistant shows: the state's
	// attribute, which the owner's customize overwrites
	// (helpers/entity.py:1178-1182, :1321-1327 @357c709e39a), else the
	// registry's.
	DeviceClass string
	// RegistryClass is the class the entity registry holds, where it is
	// not DeviceClass. Only Guarded reads it: a class taken away in the
	// state does not take the lock minimum away (ADR 0050).
	RegistryClass string
	// Integration is the entity's platform; for TargetStatistic, the
	// statistic's source.
	Integration string
	// EntityCategory is the entity's category, empty for none.
	EntityCategory string
	// GuardedDevice says whether a device in Devices holds an entity under
	// the lock minimum. It is read only for an entity of the category
	// config and for a button, which Guarded asks it for, and false for
	// any other.
	GuardedDevice bool
	// GuardedWrap says whether the entity is the switch behind an entity
	// under the lock minimum that switch_as_x made of it. It is read only
	// for a switch.
	GuardedWrap bool
	// Password says whether the entity is a text or a text helper not known
	// to be in text mode: its state may be a password (ADR 0049). The mode
	// is the registry's capabilities' for an entity with an entry, which
	// Core keeps equal to the state's capability attributes
	// (helpers/entity.py:1259-1268 @4bd327bcfb7), else the state's; an
	// entity that states neither is not known to be.
	Password bool
	// Creates is, for TargetNone, the domain a creation creates.
	Creates string
}

// IsText says whether an entity id is a text's or a text helper's: the two
// domains whose state can be a password (components/text/entity.py:57-64
// @4bd327bcfb7, which input_text's entity inherits). The id is read in any
// case: Core lower-cases an entity id it is given
// (helpers/config_validation.py:343 @78677c03648).
func IsText(id string) bool {
	domain, object, ok := strings.Cut(strings.ToLower(id), ".")
	return ok && object != "" && (domain == "text" || domain == "input_text")
}

// Domain is the part of an entity's id before the dot.
func (t Target) Domain() string {
	if t.Kind != TargetEntity {
		return ""
	}
	domain, _, _ := strings.Cut(t.ID, ".")
	return domain
}

// matches says whether the selector matches the target. A list that
// cannot apply to the kind of target makes the selector miss it: a rule
// over a domain says nothing about an area.
func (s Selector) matches(t Target) bool {
	if s.All {
		return true
	}
	if s.empty() {
		return false
	}
	for _, l := range s.lists() {
		if len(l.ids) == 0 {
			continue
		}
		if !listMatches(l.name, l.ids, t) {
			return false
		}
	}
	return true
}

func listMatches(name string, ids []string, t Target) bool {
	switch t.Kind {
	case TargetEntity:
		return entityListMatches(name, ids, t)
	case TargetArea:
		switch name {
		case "areas":
			return slices.Contains(ids, t.ID)
		case "floors":
			return t.Floor != "" && slices.Contains(ids, t.Floor)
		case "labels":
			return anyIn(ids, t.Labels)
		}
	case TargetFloor:
		return name == "floors" && slices.Contains(ids, t.ID)
	case TargetLabel:
		return name == "labels" && slices.Contains(ids, t.ID)
	case TargetNone:
		return name == "domains" && t.Creates != "" && slices.Contains(ids, t.Creates)
	case TargetDashboard, TargetApp:
		// No list reaches a dashboard or an App; only a rule over all
		// does.
		return false
	case TargetStatistic:
		// The source is the one thing Core records of where the series
		// came from; an integration's rule decides what it brought in.
		// A statistic is also named by its id, as Home Assistant's own
		// selector names one (helpers/selector.py:2155-2186 @357c709e39a).
		switch name {
		case "integrations":
			return t.Integration != "" && slices.Contains(ids, t.Integration)
		case "statistics":
			return slices.Contains(ids, t.ID)
		}
	}
	return false
}

func entityListMatches(name string, ids []string, t Target) bool {
	switch name {
	case "entities":
		return slices.Contains(ids, t.ID)
	case "domains":
		return slices.Contains(ids, t.Domain())
	case "device_classes":
		return t.DeviceClass != "" && slices.Contains(ids, t.DeviceClass)
	}
	if !t.InRegistry {
		return false
	}
	switch name {
	case "devices":
		return anyIn(ids, t.Devices)
	case "areas":
		return t.Area != "" && slices.Contains(ids, t.Area)
	case "floors":
		return t.Floor != "" && slices.Contains(ids, t.Floor)
	case "labels":
		return anyIn(ids, t.Labels)
	case "integrations":
		return t.Integration != "" && slices.Contains(ids, t.Integration)
	case "entity_categories":
		return t.EntityCategory != "" && slices.Contains(ids, t.EntityCategory)
	}
	return false
}

func anyIn(ids, have []string) bool {
	for _, h := range have {
		if h != "" && slices.Contains(ids, h) {
			return true
		}
	}
	return false
}

// Rule is one of the owner's rules.
type Rule struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Enabled bool     `json:"enabled"`
	Clients Clients  `json:"clients"`
	Subject Selector `json:"subject"`
	// Except is taken out of Subject. It narrows this rule and nothing
	// else: an exception in a denial is a narrower denial, not an
	// allowance.
	Except  Selector `json:"except"`
	Classes []Class  `json:"classes"`
	Effect  Effect   `json:"effect"`
}

// matches says whether the rule counts for this call and target.
func (r *Rule) matches(c Caller, class Class, t Target) bool {
	return r.Enabled &&
		slices.Contains(r.Classes, class) &&
		r.Clients.applies(c, class.bound(r.Effect)) &&
		r.Subject.matches(t) &&
		!r.Except.matches(t)
}

// Match is a rule that counts for a target, with the effect it has there.
type Match struct {
	Rule   string
	Effect Effect
}

// Decision is the outcome of a call.
type Decision struct {
	// Effect is the strictest effect over every target.
	Effect Effect
	// Deciding are the ids of the rules that set Effect, in the order of
	// the rule set; empty when no rule matched a target that decided.
	Deciding []string
	// NoMatch says that a target no rule matched decided the call.
	NoMatch bool
	// Raised says that the minimum for locks and the like raised Effect
	// above what the rules gave.
	Raised bool
}

// Explain returns every rule that counts for the target, with the effect
// it has for the class, in the order of the rule set.
func Explain(set []Rule, c Caller, class Class, t Target) []Match {
	var out []Match
	for i := range set {
		if r := &set[i]; r.matches(c, class, t) {
			out = append(out, Match{Rule: r.ID, Effect: class.bound(r.Effect)})
		}
	}
	return out
}

// Asks says whether a rule asks for the class on the target, for whichever
// client: whether an administrator may be shown the target on an approval.
func Asks(set []Rule, class Class, t Target) bool {
	return slices.ContainsFunc(set, func(r Rule) bool {
		return r.Enabled && slices.Contains(r.Classes, class) && class.bound(r.Effect) == Ask &&
			r.Subject.matches(t) && !r.Except.matches(t)
	})
}

// Decide decides a call of the class over its targets. A call has at
// least one target; a call about no subject passes one TargetNone. A call
// with no target at all is denied.
func Decide(set []Rule, c Caller, class Class, targets []Target) Decision {
	if len(targets) == 0 {
		return Decision{Effect: Deny, NoMatch: true}
	}
	out := decideOne(set, c, class, targets[0])
	for i := range targets[1:] {
		out = Strictest(out, decideOne(set, c, class, targets[1+i]))
	}
	return out
}

// Strictest joins two decisions of one call: the stricter effect, with
// what decided it, of both where they are as strict.
func Strictest(a, b Decision) Decision {
	switch {
	case b.Effect.strictness() > a.Effect.strictness():
		return b
	case b.Effect != a.Effect:
		return a
	}
	out := Decision{Effect: a.Effect, Deciding: slices.Clone(a.Deciding), NoMatch: a.NoMatch || b.NoMatch, Raised: a.Raised || b.Raised}
	for _, id := range b.Deciding {
		if !slices.Contains(out.Deciding, id) {
			out.Deciding = append(out.Deciding, id)
		}
	}
	return out
}

// DecideMember decides the control of member as part of the control of
// group (ADR 0058). The rules that count for the member decide it. Where
// none does it goes with the group, unless a rule that lets the group in
// takes the member out by its exceptions: that is a denial. What goes with
// the group is still held by the minimum for locks and the like.
func DecideMember(set []Rule, c Caller, group, member Target) Decision {
	d := decideOne(set, c, Control, member)
	if !d.NoMatch {
		return d
	}
	with := decideOne(set, c, Control, group)
	if with.Effect == Deny {
		return d
	}
	var excepted []string
	for i := range set {
		if r := &set[i]; r.matches(c, Control, group) && r.Except.matches(member) {
			excepted = append(excepted, r.ID)
		}
	}
	if len(excepted) > 0 {
		return Decision{Effect: Deny, Deciding: excepted}
	}
	return raised(with, Control, member)
}

func decideOne(set []Rule, c Caller, class Class, t Target) Decision {
	matches := Explain(set, c, class, t)
	if len(matches) == 0 {
		return Decision{Effect: Deny, NoMatch: true}
	}
	effect := Allow
	for _, m := range matches {
		effect = stricter(effect, m.Effect)
	}
	d := Decision{Effect: effect}
	for _, m := range matches {
		if m.Effect == effect {
			d.Deciding = append(d.Deciding, m.Rule)
		}
	}
	return raised(d, class, t)
}

// raised holds the decision to the minimum for locks and the like.
func raised(d Decision, class Class, t Target) Decision {
	if class == Control && d.Effect == Allow && Guarded(t) {
		d.Effect = Ask
		d.Raised = true
	}
	return d
}

// Unfiltered decides a read of the class over a list that cannot be
// filtered by its items. It is allowed only where nothing could be left
// out: a rule that applies to the caller allows the class for all with no
// exception, and no rule that applies to the caller denies the class for
// any subject. Anything else is denied, so that a denied entity never
// appears in a list the gate could not filter.
func Unfiltered(set []Rule, c Caller, class Class) Decision {
	var whole, denying []string
	for i := range set {
		r := &set[i]
		if !r.Enabled || !slices.Contains(r.Classes, class) || !r.Clients.applies(c, class.bound(r.Effect)) {
			continue
		}
		switch class.bound(r.Effect) {
		case Allow:
			if r.Subject.All && r.Except.empty() {
				whole = append(whole, r.ID)
			}
		default:
			denying = append(denying, r.ID)
		}
	}
	switch {
	case len(denying) > 0:
		return Decision{Effect: Deny, Deciding: denying}
	case len(whole) == 0:
		return Decision{Effect: Deny, NoMatch: true}
	}
	return Decision{Effect: Allow, Deciding: whole}
}

// Readable decides whether a read of the class over a filtered list runs
// at all. It runs where a rule that applies to the caller allows the class
// for some subject; the filter then decides the items. Only the rules are
// looked at, never a subject or an exception: whether a rule matches
// anything is a question about Home Assistant's data, and the answer to
// it must not show in whether the call is refused. A denial for all does
// not refuse the call either: the list runs and comes back empty, and the
// record names the rule that denies.
func Readable(set []Rule, c Caller, class Class) Decision {
	var allowing []string
	for i := range set {
		r := &set[i]
		if r.Enabled && slices.Contains(r.Classes, class) && class.bound(r.Effect) == Allow && r.Clients.applies(c, Allow) {
			allowing = append(allowing, r.ID)
		}
	}
	if len(allowing) == 0 {
		return Decision{Effect: Deny, NoMatch: true}
	}
	return Decision{Effect: Allow, Deciding: allowing}
}

// Guarded says whether the target is an entity under the lock minimum:
// never controlled without an approval, whatever a rule says, and never
// named by configuration that acts (ADR 0008): locks, alarm panels,
// covers that open a garage, a door or a gate, and gas valves (ADR 0010).
// The class is the one Core shows or the one its registry holds, either
// of them (ADR 0050); an entity without a class in both is not guarded.
// The switch switch_as_x shows as one of those is guarded as it is: it is
// what the lock switches.
//
// Two more are guarded (ADR 0033): a setting, an entity of the category
// config, on a device that holds one of those, because a lock's relock
// or its users' permissions are switches and selects beside it, and a
// button on such a device whatever its category (ADR 0034, O1), because
// what a press does is its integration's alone (a car's engine start
// beside its door lock, a panel's reset); and a
// text in password mode, whose value would stand in the approval, the
// audit log and the journal, as a code would (ADR 0024, decision 3).
func Guarded(t Target) bool {
	if t.Kind != TargetEntity {
		return false
	}
	switch t.Domain() {
	case "lock", "alarm_control_panel":
		return true
	case "cover":
		if opening(t.DeviceClass) || opening(t.RegistryClass) {
			return true
		}
	case "valve":
		if t.DeviceClass == "gas" || t.RegistryClass == "gas" {
			return true
		}
	case "switch":
		if t.GuardedWrap {
			return true
		}
	case "text", "input_text":
		if t.Password {
			return true
		}
	}
	return (t.EntityCategory == "config" || t.Domain() == "button") && t.GuardedDevice
}

// opening says whether a cover of the class opens a way into the house.
func opening(class string) bool { return class == "garage" || class == "door" || class == "gate" }

// ErrInvalid is wrapped by every error Validate returns.
var ErrInvalid = errors.New("invalid rule set")

// idShape is the shape of a rule's id.
var idShape = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// maxName bounds a rule's name.
const maxName = 200

// Validate refuses a rule set the engine must not run: a rule without an
// id or with one used twice, an effect a class it governs does not
// accept, an unknown class, a subject that names nothing, an exception
// that takes out everything, or clients that name both a profile and a
// client.
func Validate(set []Rule) error {
	seen := make(map[string]bool, len(set))
	for i := range set {
		r := &set[i]
		if err := validateRule(r); err != nil {
			return fmt.Errorf("%w: rule %d (%q): %w", ErrInvalid, i, r.ID, err)
		}
		if seen[r.ID] {
			return fmt.Errorf("%w: rule %d: id %q is used twice", ErrInvalid, i, r.ID)
		}
		seen[r.ID] = true
	}
	return nil
}

// KnownClasses refuses a set with a class whose kind does not exist: a
// denial over configure:automations would be stored, shown as in force and
// deny nothing. It is asked of a draft, beside Validate; a set in force with
// such a class stays in force, because refusing it would refuse every call.
func KnownClasses(set []Rule) error {
	known := Kinds()
	for i := range set {
		for _, class := range set[i].Classes {
			if class.Reads() || class == Control || slices.Contains(known, class) {
				continue
			}
			return fmt.Errorf("%w: rule %d (%q): there is no class %q", ErrInvalid, i, set[i].ID, class)
		}
	}
	return nil
}

func validateRule(r *Rule) error {
	if !idShape.MatchString(r.ID) {
		return errors.New("id has not the shape of a rule id")
	}
	if strings.TrimSpace(r.Name) == "" || len(r.Name) > maxName {
		return fmt.Errorf("name is empty or longer than %d bytes", maxName)
	}
	if !r.Effect.valid() {
		return fmt.Errorf("unknown effect %q", r.Effect)
	}
	if len(r.Classes) == 0 {
		return errors.New("governs no class")
	}
	for _, class := range r.Classes {
		if !class.valid() {
			return fmt.Errorf("unknown class %q", class)
		}
		if !class.Accepts(r.Effect) {
			return fmt.Errorf("class %s does not accept the effect %s", class, r.Effect)
		}
		// A system action has no subject to select (ADR 0018, decision
		// 3): a rule over one is about all, with no exception.
		if _, ok := class.SystemKind(); ok && (!r.Subject.All || !r.Except.empty()) {
			return fmt.Errorf("class %s has no subject to select: the subject is all, with no exception", class)
		}
	}
	if err := validateClients(r.Clients); err != nil {
		return err
	}
	if r.Subject.empty() {
		return errors.New("subject names nothing")
	}
	if err := validateSelector(r.Subject); err != nil {
		return fmt.Errorf("subject: %w", err)
	}
	if r.Except.All {
		return errors.New("except takes out everything")
	}
	if err := validateSelector(r.Except); err != nil {
		return fmt.Errorf("except: %w", err)
	}
	return nil
}

func validateClients(c Clients) error {
	if len(c.Profile) > 0 && len(c.Client) > 0 {
		return errors.New("clients name both a profile and a client")
	}
	for _, l := range []struct {
		name  string
		names Names
	}{{"profile", c.Profile}, {"client", c.Client}} {
		if l.names != nil && len(l.names) == 0 {
			return errNamesNobody
		}
		for i, name := range l.names {
			if name == "" {
				return fmt.Errorf("clients: %s holds an empty name", l.name)
			}
			if slices.Contains(l.names[:i], name) {
				return fmt.Errorf("clients: %s names %q twice", l.name, name)
			}
			if l.name == "profile" && name != ProfileLocal && name != ProfileRemote {
				return fmt.Errorf("unknown profile %q", name)
			}
		}
	}
	return nil
}

func validateSelector(s Selector) error {
	for _, l := range s.lists() {
		if s.All && len(l.ids) > 0 {
			return fmt.Errorf("all stands alone, but %s is set too", l.name)
		}
		for _, id := range l.ids {
			if id == "" {
				return fmt.Errorf("%s holds an empty id", l.name)
			}
			// An id of another shape would name no statistic Core holds:
			// the rule would read as opening one and open nothing.
			if l.name == "statistics" && !ValidStatisticID(id) {
				return fmt.Errorf("statistics: %q is not the id of an external statistic, such as tibber:energy_home", id)
			}
		}
	}
	return nil
}

// ValidStatisticID says whether id has the shape of an external
// statistic's id as Core checks it: two slugs joined by a colon, neither
// starting or ending with an underscore, and no two underscores in a row
// (VALID_STATISTIC_ID, components/recorder/statistics.py:481
// @357c709e39a), within the lengths Core stores: 32 for the source, 255
// for the id (components/recorder/db_schema.py:764-767). Go's regexp has no
// lookaround, so the parts are checked one by one. The check is narrower
// than Core's pattern, which also takes Unicode digits and a trailing
// newline: an id only Core takes is never listed or read, the safe side.
func ValidStatisticID(id string) bool {
	source, name, ok := strings.Cut(id, ":")
	if !ok || len(source) > 32 || len(id) > 255 || strings.Contains(id, "__") {
		return false
	}
	return slugPart(source) && slugPart(name)
}

func slugPart(s string) bool {
	if s == "" || s[0] == '_' || s[len(s)-1] == '_' {
		return false
	}
	for _, c := range s {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '_' {
			return false
		}
	}
	return true
}
