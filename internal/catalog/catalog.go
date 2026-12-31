// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package catalog is the static tool catalogue: every tool ha-airlock offers
// is declared here, at compile time, with its risk tier and the Home
// Assistant endpoints it touches. Nothing adds a tool at run time, and no
// tool passes an arbitrary command or path through to Home Assistant.
package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/SukramJ/ha-airlock/internal/hafiles"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Tier is the risk tier of a tool.
type Tier string

// The tiers, from reading to writing files. A tool belongs to exactly one.
const (
	// R0 reads and diagnoses.
	R0 Tier = "R0"
	// R1 controls devices.
	R1 Tier = "R1"
	// R2 changes configuration.
	R2 Tier = "R2"
	// R3 acts on the system and on Apps.
	R3 Tier = "R3"
	// R4 reads Home Assistant's configuration files; it writes none
	// (ADR 0020, decision 1).
	R4 Tier = "R4"
)

// Tiers returns every tier.
func Tiers() []Tier { return []Tier{R0, R1, R2, R3, R4} }

// Kind is a kind of configuration a tool of tier R2 changes. The policy
// switches each kind on its own.
type Kind string

// The kinds of configuration.
const (
	KindHelper     Kind = "helper"
	KindArea       Kind = "area"
	KindLabel      Kind = "label"
	KindEntity     Kind = "entity"
	KindScene      Kind = "scene"
	KindScript     Kind = "script"
	KindAutomation Kind = "automation"
	KindDashboard  Kind = "dashboard"
)

// Acts says whether configuration of the kind acts when it runs later:
// such a write is checked by its content, and every entity it names is
// decided by the rules (ADR 0008).
func (k Kind) Acts() bool {
	return k == KindScene || k == KindScript || k == KindAutomation || k == KindDashboard
}

// HoldsCodes says whether configuration of the kind can hold a lock's or
// an alarm panel's code: a script's and an automation's steps call their
// services with data (ADR 0027). Such configuration is not changed where
// its state before holds a code, and the page shows none.
func (k Kind) HoldsCodes() bool {
	return k == KindScript || k == KindAutomation
}

// EditorPlatform returns the platform of the entities that stand for
// configuration of the kind's editor, whose unique id is the editor's key,
// and false for a kind without such an editor.
func (k Kind) EditorPlatform() (string, bool) {
	switch k {
	case KindScene:
		return scenePlatform, true
	case KindScript:
		return scriptPlatform, true
	case KindAutomation:
		return automationPlatform, true
	case KindHelper, KindArea, KindLabel, KindEntity, KindDashboard:
	}
	return "", false
}

// Kinds returns every kind of configuration.
func Kinds() []Kind {
	return []Kind{KindHelper, KindArea, KindLabel, KindEntity, KindScene, KindScript, KindAutomation, KindDashboard}
}

// Core is the connection to Home Assistant Core a tool works with. The
// gate hands a tool one that sends only what the tool declares in its
// Endpoints.
type Core interface {
	// Call sends one WebSocket command and decodes its result into out.
	Call(ctx context.Context, command string, params, out any) error //nolint:revive // command-specific JSON: any is the encoding/json contract
	// Do sends one request to Core's REST API and decodes the answer into
	// out, which may be nil. path is a declared pattern; key is set into
	// its "{key}" segment, escaped (hacore.ExpandPath), and is empty for a path
	// without one. body, if not nil, is sent as JSON.
	Do(ctx context.Context, method, path, key string, body, out any) error //nolint:revive // endpoint-specific JSON: any is the encoding/json contract
	// Text reads one text answer of Core's REST API with GET, at most
	// TextLimit bytes of it. path is a declared pattern of a text
	// endpoint (TextREST), key as for Do; query is the one query key the
	// endpoint declares, with its value, and the zero Query where it
	// declares none (ADR 0022, decision 11).
	Text(ctx context.Context, path, key string, query Query) (Text, error)
}

// TextLimit bounds a text answer: what is read beyond it is not read, and
// the answer says it was cut (ADR 0022, decision 10). It counts the bytes
// as decoded, after any compression of the transport.
const TextLimit = 256 << 10

// Query is the one query key a text endpoint declares, with the integer
// sent for it. The zero value sends no query.
type Query struct {
	Key   string
	Value int
}

// Text is a text answer of Core's REST API, read to TextLimit at most.
type Text struct {
	// Body is the text as read, cut at TextLimit; it is not redacted and
	// not checked to be UTF-8.
	Body string
	// Truncated says that the answer went on beyond Body.
	Truncated bool
}

// Handler runs a tool. args is the JSON object the client sent; the result
// is JSON that has not been redacted yet.
type Handler func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error)

// Files is Home Assistant's configuration folder as the gate hands it to a
// tool of R4: it lists and reads what the tool declares, below the floor
// of internal/hafiles, and nothing else (ADR 0020, decision 5). What it
// reads comes redacted: the tool never holds a file's own bytes.
type Files interface {
	// List lists one folder, "" for the configuration folder itself.
	List(ctx context.Context, folder string) (hafiles.Listing, error)
	// Read reads one file, its text redacted by redact.YAML.
	Read(ctx context.Context, path string) (FileText, error)
}

// FileText is a file as Files reads it: the text with sensitive values
// replaced, and what the bytes read were.
type FileText struct {
	Path string
	// Size and SHA256 are of the bytes read, before redaction.
	Size     int
	SHA256   string
	Modified time.Time
	// Text is the redacted text; Redactions, how many values it lost.
	Text       string
	Redactions int
}

// FilesHandler runs a tool of R4 over Home Assistant's configuration
// folder. It gets no connection to Core.
type FilesHandler func(ctx context.Context, files Files, args json.RawMessage) (json.RawMessage, error)

// Tool is one declared tool.
type Tool struct {
	Name        string
	Title       string
	Description string
	Tier        Tier
	// Class is the action class the owner's rules govern the tool by, and
	// Subjects what a call of it is about (ADR 0007, Deciding a call).
	// Every tool declares both.
	Class    rules.Class
	Subjects Subjects
	// Result is the shape of what a read with listed subjects returns, so
	// that its items can be told apart (ADR 0007, Deciding a read). Every
	// tool with SourceListed declares it. A read with a named subject may
	// declare it too, when what it returns about that subject names other
	// entities, such as a scene's: the gate decides the named subject,
	// then filters the items as it filters a list.
	Result Shape
	// Endpoints is everything the tool may send Home Assistant: WebSocket
	// commands, services and REST paths. The owner reads it in the tool
	// list, and the gate refuses whatever the tool sends outside it.
	Endpoints []Endpoint
	// InputSchema is the JSON Schema of the arguments.
	InputSchema json.RawMessage
	Handler     Handler
	// ReadFiles runs a tool of R4, which has it and no Handler; no other
	// tool has it.
	ReadFiles FilesHandler
	// Cleans says that the Handler cleans what it read itself, before the
	// gate's own redaction, and states how many parts it replaced in its
	// result's top-level integer "redactions". The gate records that count
	// in the audit with its own, and withholds a result that does not
	// state it. A tool of R4 does not declare it: the gate counts what its
	// Files redacted.
	Cleans bool
	// LocalKeys are the keys of the result whose value a client of any
	// profile but local is not given, wherever they stand: free text in a
	// result whose other keys are typed. The gate replaces them.
	LocalKeys []string
	// LocalOnly says the tool is refused to a client of any profile but
	// local, whatever the rules say: its result is free text of Home
	// Assistant's that can name where someone is, such as an
	// automation's trigger "person.x entered Work"
	// (components/zone/trigger.py:184 at core 7cabde12812), and cannot
	// be read cleanly (ADR 0023, decision 5).
	LocalOnly bool
	// Act states what a call would do. Every tool above R0 has it, and no
	// tool of R0: a tool that changes something says what, to the gate and
	// to the owner. It is given the facts the tool Reads, as the gate read
	// them for this call, and nothing else.
	Act func(args json.RawMessage, facts Facts) (Action, error)
	// Reads is what of Home Assistant the tool's sentence needs beside the
	// arguments: the gate reads it at every call, before the action is
	// stated, and binds an approval to it (ADR 0011). Zero is nothing.
	Reads Fact
	// Requires is the feature the decided entity must state in its
	// supported_features for Core to run the tool's service: a bit of the
	// domain's entity features, which the tool Reads (Features). The gate
	// refuses a call whose entity lacks it after the rules let it in and
	// before it waits for the owner (ADR 0028). Zero is none.
	Requires int
	// InSession says that a work session may cover a call of the tool, so
	// that it runs without an approval of its own (ADR 0057, decision 4). A
	// tool that does not say so waits for the owner each time. Which of its
	// calls wait all the same is the gate's.
	InSession bool
	// Kind is the kind of configuration a tool of tier R2 changes, and
	// Plan what one call would change. Every tool of R2 has both and
	// neither Act nor Handler: it changes something only through its plan.
	Kind Kind
	Plan func(ctx context.Context, core Core, args json.RawMessage) (Change, error)
	// Revert plans the change that takes back one this tool made, as the
	// journal recorded it. It reads what is there now, like Plan; the
	// change it returns has that as Before and the journal's state before
	// as After. Every tool of R2 has it.
	Revert func(ctx context.Context, core Core, rec Recorded) (Change, error)
}

// Source says where the subjects of a call come from.
type Source int

// The sources. The zero value is no declaration, so that a tool that lacks
// one is told apart from a tool about nothing.
const (
	// SourceUndeclared is a tool that does not say what it is about.
	SourceUndeclared Source = iota
	// SourceNone is a call about no subject, such as a list of the
	// system's log. Only a rule for all matches it.
	SourceNone
	// SourceNamed is a call whose arguments name its subjects: the
	// entity it controls, the object it changes.
	SourceNamed
	// SourceListed is a read whose subjects are the items of its result.
	// It runs where a rule allows the caller its class for some subject,
	// and is then filtered by its items, not refused.
	SourceListed
	// SourceCreated is a creation. A rule for all matches it, and a rule
	// for the domain it creates.
	SourceCreated
)

// Subjects declares what a call of a tool is about, so that a rule can
// select it.
type Subjects struct {
	Source Source
	// Of is what one subject is: an entity, an area, a floor or a label.
	// For SourceNone it is rules.TargetNone. For SourceCreated it is
	// rules.TargetNone, or rules.TargetArea for a creation that places
	// the new area with Places.
	Of rules.TargetKind
	// Named returns the subjects the arguments name, with the check the
	// tool itself applies to them. Set exactly for SourceNamed.
	Named func(args json.RawMessage) ([]string, error)
	// Asked returns the ids a listed read asks Home Assistant about one by
	// one, where asking takes another time, or ends in another error, for
	// one that exists: the gate decides them before the tool runs, and
	// answers itself where one is not allowed or not there. Only for a list
	// with Absent; the arguments it cannot read it leaves to the tool.
	Asked func(args json.RawMessage) ([]string, error)
	// Recorded says a named read returns what Home Assistant's recorder
	// kept of its entities over time. The recorder keeps an entity's
	// states and statistics after the entity is removed, and answers for
	// any id of valid shape (ADR 0022, decision 3): a named entity the
	// entity registry does not hold is refused, since decided on its id
	// alone it would escape every rule over its labels, device or area.
	// Only for SourceNamed over entities.
	Recorded bool
	// Creates is the domain whose entity a creation makes; empty for a
	// creation that makes no entity, such as an area.
	Creates string
	// Places returns what a call sets that a selector reads: an entity's
	// area, an area's floor. The gate decides the call over its subject
	// as it is and as the call would leave it (ADR 0007, Deciding a call).
	// Nil for a tool that sets none of it; a tool that sends such a field
	// without it fails the catalogue test.
	Places func(args json.RawMessage) (resolve.Placement, error)
}

// Shape declares the result of a read whose subjects are the items it
// lists: a JSON object holding one list of items and nothing the
// declaration does not name.
type Shape struct {
	// Items is the key of the list of items.
	Items string
	// ID is the key of the subject in each item: the id of an entity, an
	// area, a label or a floor, as Subjects.Of says. Empty only for Whole.
	ID string
	// Flags are the result's other keys, each a boolean, such as
	// truncated.
	Flags []string
	// Limit is the argument that bounds how many items the result holds.
	// Zero for a list without one.
	Limit Limit
	// Absent is the key of the list of ids that were asked for and are
	// not there. Empty for a list that is not asked for by id.
	Absent string
	// NoID says an item may carry an empty ID: a helper whose entity is
	// not registered. Such an item is about no subject.
	NoID bool
	// Whole says the items are not one subject each, so the list is not
	// filtered item by item: it is returned whole or not at all.
	Whole bool
	// Registered says every item with an ID was read from the entity
	// registry. One that has no entry by the time it is decided was
	// removed in between, and is left out.
	Registered bool
	// States says each item carries its subject's state: an item of a
	// text in password mode, whose state is the secret, is left out for
	// every profile (ADR 0033).
	States bool
	// Fields are the result's other keys, of any value, that are passed
	// through: what a named read says of its subject beside the items.
	Fields []string
	// Rows says, for a Whole list, what of each item the gate reads and
	// keeps for a client of the remote profile. Nil: the list is open to
	// the local profile only (ADR 0023, decision 3).
	Rows *Rows
}

// Rows is what a client of the remote profile is given of an item of a
// Whole list: the item is rebuilt from Keep, and left out where one of
// Subjects names an entity that tells where someone is, or where the
// first of them is empty, an item about no entity.
type Rows struct {
	// Subjects are the keys whose value is an entity id; the first is
	// the entity the item is about.
	Subjects []string
	// Keep are the keys the rebuilt item carries; every other key, free
	// text among them, is left out. Every one of Subjects is among them.
	Keep []string
	// When is the key of the item's time, seconds since the epoch, for
	// items read from the recorder: an item from before the cut of its
	// first subject is left out for every profile (ADR 0049).
	When string
	// Undated maps a key that carries a state with no time of its own to
	// the key of Subjects that names whose it is: it is taken out of an
	// item where that entity has a cut.
	Undated map[string]string
}

// Limit is an argument that bounds how many items a list holds.
type Limit struct {
	// Arg is the argument's name, and Default the bound when it is left
	// out.
	Arg     string
	Default int
	// Flag is the key of the flag that says the bound left items out; one
	// of the shape's Flags.
	Flag string
}

// Check reports whether a result has the declared shape: an object with
// exactly the declared keys, every item an object, every item's ID a
// string, empty only where NoID allows it.
func (s Shape) Check(result json.RawMessage) error {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(result, &top); err != nil || top == nil {
		return errors.New("the result is not a JSON object")
	}
	keys := slices.Concat([]string{s.Items}, s.Flags, s.Fields)
	if s.Absent != "" {
		keys = append(keys, s.Absent)
	}
	for key := range top {
		if !slices.Contains(keys, key) {
			return fmt.Errorf("the result has the undeclared key %q", key)
		}
	}
	var items []map[string]json.RawMessage
	if err := json.Unmarshal(top[s.Items], &items); err != nil || items == nil {
		return fmt.Errorf("%s is not a list of objects", s.Items)
	}
	for i, item := range items {
		if item == nil {
			return fmt.Errorf("%s[%d] is not an object", s.Items, i)
		}
		if s.Whole {
			continue
		}
		var id *string
		if err := json.Unmarshal(item[s.ID], &id); err != nil || id == nil || *id == "" && !s.NoID {
			return fmt.Errorf("%s[%d] has no %s", s.Items, i, s.ID)
		}
	}
	if s.Absent != "" {
		var absent []string
		if err := json.Unmarshal(top[s.Absent], &absent); err != nil || absent == nil {
			return fmt.Errorf("%s is not a list of strings", s.Absent)
		}
	}
	for _, flag := range s.Flags {
		var b *bool
		if err := json.Unmarshal(top[flag], &b); err != nil || b == nil {
			return fmt.Errorf("%s is not a boolean", flag)
		}
	}
	return nil
}

// Change is what one call of a tool of tier R2 would change, stated by the
// server: from the checked arguments, and from what it read in Home
// Assistant just now. It is what the owner is shown, what the approval is
// bound to, and what is written.
type Change struct {
	// Sentence states it, from the tool's own words and from identifiers
	// of a checked shape. It never holds a name, and it is rendered when
	// it is shown.
	Sentence phrase.Sentence
	// Object identifies what is changed, and Name is what Home Assistant
	// calls it now. Both are empty for a creation.
	Object string
	Name   string
	// Key is what Home Assistant files the object under where that is not
	// the entity, such as a scene's key in its editor. It is recorded
	// before the write, so that an undo does not depend on a state that
	// holds it: a creation whose entity never appeared, or whose state
	// could not be read back, is still taken back by it.
	Key string
	// Identity is what Home Assistant never gives another object, where
	// Object can be given again: the id of an entity's registry entry, and
	// for a helper also the id it is stored under. The journal records it
	// with an update, and the undo compares it. Empty for a kind that has a
	// Key of its own or whose Object is its identity, and for a creation.
	Identity string
	// Before is the object as Home Assistant holds it; absent for a
	// creation. After is the object as the call would leave it; absent for
	// a deletion.
	Before json.RawMessage
	After  json.RawMessage
	// Attached is what Home Assistant keeps beside an object a deletion
	// removes and gives back by itself on a creation under the same key:
	// the registry entry's entity id, id, labels, area and the like, and
	// whether an automation is on. It is shown, recorded and compared by
	// the undo, never written. Empty for every other change.
	Attached json.RawMessage
	// Note is a remark on what this change can bring with it, where the
	// kind's own does not say it. phrase.None leaves the kind's.
	Note phrase.Note
	// Referrers are the entities that name the object a deletion removes,
	// or the helper a change alters or a creation makes, as Home Assistant's
	// search finds them: for the owner, never for the client. Empty for
	// every other change.
	Referrers []string
	// Apply makes exactly this change. For a creation it returns the
	// entity that now stands for the new object.
	Apply func(ctx context.Context, core Core) (object string, result json.RawMessage, err error)
	// Left reads the object as Home Assistant holds it once Apply has
	// run. Home Assistant may fill in defaults or store a value in another
	// form than it was given, and an undo compares against what is held.
	// Nil for a deletion, which leaves nothing.
	Left func(ctx context.Context, core Core, object string) (json.RawMessage, error)
	// Restored reads back the registry entry of the entity a creation made,
	// once Apply has run, and returns the fields that are not what a fresh
	// entry holds: what Home Assistant gave back of a deleted entity under
	// the same key. object is what Apply returned; empty where the entity
	// was not confirmed, and the entry is then looked for by the key. Set
	// for every creation of an entity (Subjects.Creates): the gate refuses
	// one without it.
	Restored func(ctx context.Context, core Core, object string) ([]string, error)
}

// ErrGone marks a Revert's error where Home Assistant no longer holds the
// object, or the entity now stands for another one: an undo has nothing
// left to take back. A not-found answer of Core says the same without it.
var ErrGone = errors.New("home assistant no longer holds the object")

// ErrInUse marks a Revert's error where the object is still referred to,
// so that taking it back would take the references with it.
var ErrInUse = errors.New("the object is still in use")

// marked is an error that reads as its own message and matches a mark:
// the client and the audit see the cause as before, the gate the mark.
type marked struct {
	mark    error
	message string
}

func (e *marked) Error() string        { return e.message }
func (e *marked) Is(target error) bool { return target == e.mark }

// gone returns an error with the message that matches ErrGone.
func gone(format string, a ...any) error {
	return &marked{mark: ErrGone, message: fmt.Sprintf(format, a...)}
}

// inUse returns an error with the message that matches ErrInUse.
func inUse(format string, a ...any) error {
	return &marked{mark: ErrInUse, message: fmt.Sprintf(format, a...)}
}

// Recorded is a change as the journal holds it, for the tool's Revert.
type Recorded struct {
	// Object is what was changed; empty where a creation never learned
	// its entity.
	Object string
	// Key is the Key of the change as planned; empty in a change recorded
	// before keys were, and for kinds that have none.
	Key string
	// Identity is the Identity of the change as planned; empty in a change
	// recorded before it was.
	Identity string
	// Before is the state before the change; Held what it left: the state
	// read back, or the one asked for where none was.
	Before json.RawMessage
	Held   json.RawMessage
	// Attached is the change's Attached; empty but for a deletion.
	Attached json.RawMessage
	// Age is how long ago the change was recorded.
	Age time.Duration
}

// Unconfirmed is the error an Apply returns when Home Assistant accepted
// its write and only the confirmation is missing, such as the entity of a
// creation that has not appeared. The gate keeps the change as made, so
// that it can be undone by its Key, where any other error is a write that
// was not made. Key is the key Home Assistant filed the object under where
// the plan could not know it, such as the id of a new helper.
type Unconfirmed struct {
	Err error
	Key string
}

func (u *Unconfirmed) Error() string { return "written, but not confirmed: " + u.Err.Error() }

func (u *Unconfirmed) Unwrap() error { return u.Err }

// NotWritten is the error an Apply returns when it wrote nothing because the
// object changed since the plan read it, or when a write got no answer and
// the tool then looked and found that nothing was stored, such as a helper
// create whose list holds no new helper. Without it the gate takes a write
// whose answer was lost to be of unknown outcome (ADR 0016): a tool may
// only narrow that verdict, and this is how it says the write was not
// made.
type NotWritten struct {
	Err error
}

func (n *NotWritten) Error() string { return n.Err.Error() + "; nothing was stored" }

func (n *NotWritten) Unwrap() error { return n.Err }

// All returns the catalogue. The slice is new on every call; the catalogue
// itself cannot be changed.
func All() []Tool {
	tools := []Tool{
		systemLogList(),
		repairsListIssues(),
		configEntriesList(),
		configCheck(),
		traceList(),
		traceGet(),
		diagnosticsList(),
		diagnosticsGet(),
		hardwareInfo(),
		networkInfo(),
		logbookEvents(),
		historyRead(),
		statisticsList(),
		statisticsRead(),
		statisticsValidate(),
		statisticsSummary(),
		externalStatisticsList(),
		externalStatisticsRead(),
		externalStatisticsSummary(),
		entitiesList(),
		statesGet(),
	}
	tools = append(tools, systemTools()...)
	tools = append(tools, appTools()...)
	tools = append(tools, logTools()...)
	tools = append(tools, appActionTools()...)
	tools = append(tools, updateInstall())
	tools = append(tools, controlTools()...)
	tools = append(tools, runTools()...)
	tools = append(tools, helperTools()...)
	tools = append(tools, registryTools()...)
	tools = append(tools, sceneTools()...)
	tools = append(tools, scriptTools()...)
	tools = append(tools, automationTools()...)
	tools = append(tools, fileTools()...)
	return withSeenTexts(withListNotes(append(tools, dashboardTools()...)))
}

// withListNotes ends the description of every list with how the owner's
// rules shape it: the client learns it once, from the description, because
// a result does not say what it lacks.
func withListNotes(tools []Tool) []Tool {
	for i := range tools {
		if r := tools[i].Result; r.Items != "" {
			tools[i].Description += " " + ListNote(r)
		}
	}
	return tools
}

// The sentences that tell a client how the owner's rules shape a list.
const (
	FilteredNote = "The owner's rules decide what this list holds: an item they do not allow is left out without notice."
	AbsentNote   = "An entity they do not allow is listed as missing, like one that does not exist."
	WholeNote    = "It runs only where the owner's rules allow reading every entity, because its entries cannot be " +
		"told apart by entity."
	RowsNote = "An entry about a text in password mode or one not known to be in text mode, or caused by one, is left " +
		"out for every client, and so is one from before the entity that holds the id now. " +
		"For a client of the remote profile each entry is rebuilt to the time, the entity, its state and " +
		"what caused it, without free text; an entry about no entity, or one that tells where someone is, " +
		"is left out."
)

// ListNote is the sentence a listed read's description ends with.
func ListNote(r Shape) string {
	switch {
	case r.Whole && r.Rows != nil:
		return WholeNote + " " + RowsNote
	case r.Whole:
		return WholeNote
	case r.Absent != "":
		return FilteredNote + " " + AbsentNote
	}
	return FilteredNote
}

// Lookup returns the tool with the given name.
func Lookup(name string) (Tool, bool) {
	tools := All()
	for i := range tools {
		if tools[i].Name == name {
			return tools[i], true
		}
	}
	return Tool{}, false
}

// Fact is something of Home Assistant that a tool's sentence needs beside
// its arguments, read by the gate at every call, never by the tool.
type Fact int

// The facts.
const (
	// TemperatureUnit is the unit of the instance's unit system: Core reads
	// a climate entity's temperature in it and converts it to the entity's
	// own (components/climate/services.py:140-144 @640ddbbc619), and an
	// administrator can change it while ha-airlock runs
	// (components/config/core.py:63-96).
	TemperatureUnit Fact = iota + 1
	// Update is what the decided update entity is and offers: its
	// platform, the model and the hassio identifier of its device, its
	// state, its versions and features (ADR 0019, decisions 7 and 9). An
	// install takes no version, so the Supervisor installs what it holds
	// as the latest when it runs (components/update/services.py:65,
	// hassio/update_helper.py:35, :55-57 @7cabde12812): the versions the
	// owner approves are bound, as Home Assistant last read them.
	Update
	// SourceList is the list of sources a media player states in its
	// attribute source_list, read for the entity the rules decided. Core
	// passes a source on to the integration unchecked
	// (components/media_player/entity.py:498-504 @7cabde12812), so the
	// tool sends only one the list holds, and an approval is bound to the
	// list as read (ADR 0025, decision 3).
	SourceList
	// RunContent is what the decided scene, script or automation does, as
	// Home Assistant runs it, read at every call (ADR 0026, decisions 1
	// and 4): the entities a scene's state names, the entities a script's
	// or an automation's running configuration acts on and reads. The gate
	// decides each of them before the run, and an approval is bound to
	// them and to the configuration as read, so that content changed after
	// the approval is asked for again (decision 5).
	RunContent
	// Features is the decided entity's supported_features, read from its
	// state. Core runs a service that names a required feature only on an
	// entity that states it, and refuses the call otherwise; an entity
	// that states none has None, which Core refuses alike
	// (helpers/service.py:779-789, helpers/entity.py:1212-1213
	// @7cabde12812). A tool that Requires a feature reads it, so that the
	// owner is never asked for a call Core will refuse (ADR 0028).
	Features
	// TextMode is the decided text entity's mode, text or password, read
	// from its state's capability attribute
	// (components/text/entity.py:57-64 @4bd327bcfb7). A text in password
	// mode is never set through a tool: its value would stand in the
	// approval, the audit log and the client's context (ADR 0033).
	TextMode
	// DatetimeKind is whether the decided date and time helper holds a
	// date, a time or both, read from its state's has_date and has_time
	// (components/input_datetime/entity.py:176-183 @4bd327bcfb7). Core sets
	// only the part a helper holds and drops the rest without an error,
	// or refuses a value that holds no part of it (:241-268), so a value
	// of another form is refused before the owner is asked (ADR 0033).
	DatetimeKind
	// LightAbilities is what the decided light can take, read from its
	// state's capability attributes: its colour modes, its effects where
	// it states the feature, its colour temperature limits where it has
	// the mode color_temp (components/light/entity.py:160-185
	// @4bd327bcfb7). Core drops what a light cannot do, or converts it,
	// and turns the light on with what is left (helper.py:170-200,
	// services.py:57), so a value the light does not take is refused
	// before the owner is asked; an approval is bound to the abilities as
	// read (ADR 0034).
	LightAbilities
	// SoundModeList is the list of sound modes a media player states in its
	// attribute sound_mode_list, read for the entity the rules decided.
	// Core hands a sound mode on unchecked
	// (components/media_player/entity.py:506-512 @4bd327bcfb7), so the
	// tool sends only one the list holds, and an approval is bound to the
	// list as read (ADR 0034, M3).
	SoundModeList
)

// String names the fact as docs/tools.md lists it.
func (f Fact) String() string {
	switch f {
	case TemperatureUnit:
		return "the temperature unit (websocket: get_config)"
	case Update:
		return "the update entity, its device and its state (websocket: config/entity_registry/get, " +
			"config/device_registry/list, get_states)"
	case SourceList:
		return "the source list of the media player (websocket: get_states)"
	case RunContent:
		return "the platform and the content of the scene, script or automation (websocket: config/entity_registry/get, " +
			"get_states for a scene, script/config or automation/config; for a scene with an id, " +
			"rest: GET /api/config/scene/config/{key}), and the source list of a media player it selects a source on, " +
			"the options of a dropdown helper it sets (websocket: get_states)"
	case Features:
		return "the supported features of the entity (websocket: get_states)"
	case TextMode:
		return "the mode of the text entity (websocket: get_states)"
	case DatetimeKind:
		return "whether the helper holds a date, a time or both (websocket: get_states)"
	case LightAbilities:
		return "the colour modes, effects and colour temperature range of the light (websocket: get_states)"
	case SoundModeList:
		return "the sound mode list of the media player (websocket: get_states)"
	}
	return ""
}

// Facts are the facts the gate read for one call.
type Facts struct {
	// TemperatureUnit is set where the tool Reads it.
	TemperatureUnit phrase.Unit
	// Update is set where the tool Reads it.
	Update *UpdateFact
	// Sources is set where the tool Reads the SourceList: the sources the
	// entity lists, in its order, empty where it lists none.
	Sources []string
	// Content is set where the tool Reads the RunContent.
	Content *ContentFact
	// Features is set where the tool Reads the Features: the entity's
	// supported features, 0 where it states none.
	Features *int
	// TextMode is set where the tool Reads it: the entity's mode, as its
	// state says it.
	TextMode string
	// Datetime is set where the tool Reads the DatetimeKind.
	Datetime *DatetimeFact
	// Light is set where the tool Reads the LightAbilities.
	Light *LightFact
	// SoundModes is set where the tool Reads the SoundModeList: the sound
	// modes the entity lists, in its order, empty where it lists none.
	SoundModes []string
	// Members are the entities that the one the call names acts on, sorted,
	// where it is a group (ADR 0058): the gate sets them for every control
	// tool, whatever it Reads.
	Members []string
}

// LightFact is what a light can take, as its state says it.
type LightFact struct {
	// Modes are its supported_color_modes.
	Modes []string `json:"modes"`
	// Features are its supported_features.
	Features int `json:"features"`
	// Effects are its effect_list, nil where it states none.
	Effects []string `json:"effects"`
	// MinKelvin and MaxKelvin are its colour temperature limits, nil
	// where it states none.
	MinKelvin *int `json:"min_kelvin"`
	MaxKelvin *int `json:"max_kelvin"`
	// Group says the light is a group of lights: its state names its
	// members.
	Group bool `json:"group"`
}

// DatetimeFact is what a date and time helper holds.
type DatetimeFact struct {
	HasDate, HasTime bool
}

// ContentFact is what a run does as the gate read it for one call.
type ContentFact struct {
	// Entity is the scene, script or automation, Platform the integration
	// that provides it.
	Entity, Platform string
	// Members are the entities the run acts on, each once, sorted: those a
	// scene names, those a script's or an automation's actions target.
	Members []string
	// Reads are the entities the run reads without acting on them, each
	// once, sorted: those a condition, a trigger or a wait reads. A scene
	// reads none.
	Reads []string
	// Groups are the members of each group among Members, sorted, as the
	// gate read them to decide the run (ADR 0058).
	Groups map[string][]string
	// Hash is the SHA-256 of a script's or an automation's configuration
	// as Home Assistant returned it, so that an approval is for that text;
	// for a scene with a member its entry decides, or one whose file names
	// other entities than its state, of the entities in the scene editor's file (ADR 0031; ADR 0032, T20); empty for another
	// scene, whose states are not in its state.
	Hash string
	// Never is the place and the service of the Never list a script's or
	// an automation's configuration names, which refuses the run whatever
	// the rules or an approval say (ADR 0026); empty where it names none.
	Never string
	// Unread is why the gate could not read the content whole; empty
	// where it could. What is not read whole never runs without the
	// owner's approval (ADR 0026, decision 2).
	Unread string
	// Called are the scenes, scripts and automations the run calls, at
	// any depth, each with what binds an approval to what it does now,
	// sorted by entity (ADR 0029). Their entities are in Members and
	// Reads; empty where the run calls none.
	Called []Called
	// Sources are the sources the run selects on a media player, its
	// callees' included, each once, sorted by player and source, each
	// with the gate's answer from the player's list (ADR 0030); empty
	// where it selects none.
	Sources []SourceAnswer
	// Entries are the options a scene sets on a dropdown helper, its
	// callees' included, each with the gate's answer from the helper's own
	// options (ADR 0032, T13); empty where it sets none.
	Entries []EntryAnswer
	// Sets are the states a scene sets on a lock, a cover or an alarm
	// panel, its callees' included, sorted by entity, for the owner to be
	// shown. An approval is bound to them by the hash of the entries they
	// stand in (ADR 0026, decision 5).
	Sets []SetState
	// Unshown is why the state a scene sets on a lock, a cover or an alarm
	// panel could not be read where nothing else of the run asks for it:
	// a run the rules allow runs, one that waits for the owner is then not
	// read whole, since the owner could not be shown what they approve.
	Unshown string
}

// SetState is the state a scene sets on an entity.
type SetState struct {
	// Entity is the lock, the cover or the alarm panel.
	Entity string
	// To is the state, and a cover's position and tilt.
	To phrase.Target
}

// EntryAnswer is what a scene's entry sets that the helper's own options
// decide, with the gate's answer (ADR 0032).
type EntryAnswer struct {
	// Entity is the helper.
	Entity string
	// Of is what the entry sets: "options", a dropdown helper's list. A
	// select entity's state ("state", ADR 0032 T24) is now set through
	// select.select_option and decided by the rules (ADR 0033); the word
	// stays in records written before.
	Of string
	// Holds is true where Core calls no service for it that no tool
	// calls: the options equal the helper's own, in their order. False
	// where they differ, its options cannot be read, or it was not asked
	// because the run is not read whole.
	Holds bool
	// Value is what the entry writes, the options, for
	// the answer: bound through the hash of the entries, never recorded.
	Value []string `json:"-"`
}

// SourceAnswer is a source a run selects on a media player, with whether
// the player lists it now (ADR 0030).
type SourceAnswer struct {
	// Entity is the player, Source the source as the configuration
	// writes it.
	Entity, Source string
	// Of is the list it is answered from: "" for the source list,
	// "sound_mode" for the sound mode list (ADR 0034). Left out where
	// empty, so that a source's binding is the one it was.
	Of string `json:",omitempty"`
	// Listed is true where the player's list (source_list, or
	// sound_mode_list by Of) holds the value; false where it does not,
	// where the list cannot be read, and where
	// the player was not asked because the run is not read whole.
	Listed bool
}

// Called is a scene, a script or an automation a run calls, read by the
// gate (ADR 0029).
type Called struct {
	// Entity is the callee.
	Entity string
	// Hash is the SHA-256 of a script's or an automation's configuration
	// as Home Assistant returned it, or of a scene's entities as its
	// state names them, sorted, with the hash of its entries in the scene
	// editor's file where they were read (ADR 0031, ADR 0032).
	Hash string
}

// UpdateFact is an update entity as the gate read it, every field as Home
// Assistant gave it; what it means is the tool's to judge.
type UpdateFact struct {
	Entity   string
	Platform string
	// Model and HassioID are of the entity's device: its model and the
	// second part of its identifier ("hassio", x); empty where the entity
	// has no device or the device no such identifier.
	Model, HassioID string
	// State is the entity's state: on where Core holds an update
	// available (components/update/entity.py:338-355 @7cabde12812).
	State string
	// Installed and Latest are the versions; empty where absent or not a
	// string.
	Installed, Latest string
	// Features are the entity's supported features.
	Features int
	// InProgress is true where an install runs.
	InProgress bool
}

// Binding is what an approval is bound to beside client, tool and
// arguments: a call under another fact is another approval. Empty where
// nothing was read. The members of a group bind beside what the tool
// reads: an approval is for the entities the owner was shown.
func (f Facts) Binding() string {
	read := f.reading()
	if len(f.Members) == 0 {
		return read
	}
	raw, _ := json.Marshal(f.Members)
	if read != "" {
		read += " "
	}
	return read + "members=" + string(raw)
}

// reading is what the tool Reads, as the binding holds it.
func (f Facts) reading() string {
	switch {
	case f.TemperatureUnit != 0:
		return "temperature_unit=" + f.TemperatureUnit.String()
	case f.Update != nil:
		u := f.Update
		raw, _ := json.Marshal([]any{u.Entity, u.Platform, u.Model, u.HassioID, u.State, u.Installed, u.Latest, u.Features})
		return "update=" + string(raw)
	case f.Sources != nil:
		raw, _ := json.Marshal(f.Sources)
		return "source_list=" + string(raw)
	case f.Content != nil:
		c := f.Content
		fields := []any{c.Entity, c.Platform, c.Members, c.Reads, c.Unread, c.Hash}
		if len(c.Called)+len(c.Sources)+len(c.Entries) > 0 {
			// Only a run that calls something, selects a source or sets
			// what an entity's options decide has the field, so that the
			// binding of every other run stays as it was.
			fields = append(fields, c.Called)
		}
		if len(c.Sources)+len(c.Entries) > 0 {
			// Each answer binds: a source the player lists after the
			// approval, or no longer lists, is another approval (ADR 0030).
			fields = append(fields, c.Sources)
		}
		if len(c.Entries) > 0 {
			// So does each answer from an entity's options (ADR 0032).
			fields = append(fields, c.Entries)
		}
		raw, _ := json.Marshal(fields)
		binding := "content=" + string(raw)
		if len(c.Groups) > 0 {
			// A map is written with its keys sorted.
			groups, _ := json.Marshal(c.Groups)
			binding += " groups=" + string(groups)
		}
		return binding
	case f.Features != nil:
		return "supported_features=" + strconv.Itoa(*f.Features)
	case f.TextMode != "":
		raw, _ := json.Marshal(f.TextMode)
		return "text_mode=" + string(raw)
	case f.Datetime != nil:
		return "datetime_kind=" + strconv.FormatBool(f.Datetime.HasDate) + "," + strconv.FormatBool(f.Datetime.HasTime)
	case f.Light != nil:
		raw, _ := json.Marshal(f.Light)
		return "light=" + string(raw)
	case f.SoundModes != nil:
		raw, _ := json.Marshal(f.SoundModes)
		return "sound_mode_list=" + string(raw)
	}
	return ""
}
