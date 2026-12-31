// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SukramJ/ha-airlock/internal/content"
	"github.com/SukramJ/ha-airlock/internal/hacore"
)

// neverCommands are the prefixes of the WebSocket commands of user and
// token management, which no tool declares whatever the rules say (the
// Never list, CONCEPT.md §4): components/config/auth.py:23-112,
// components/config/auth_provider_homeassistant.py:33-131,
// components/auth/__init__.py:599-801 @cb180946f06; and of a dashboard's
// resources, which are code every viewer's browser loads as a script
// (frontend common/dom/load_resource.ts:4-36 @eb666715ed2). The list is
// refused with the writes: its first call in a run imports a resources key
// from the default dashboard's configuration
// (components/lovelace/websocket.py:109-111, resources.py:97-130
// @7cabde12812; ADR 0017, decision 7). Further the Supervisor's commands,
// whose supervisor/api passes any Supervisor endpoint and method on under
// Core's identity (components/hassio/const.py:78,
// websocket_api.py:111-155 @7cabde12812), and the backup commands that
// read or change the encryption key (backup/config/info answers it in
// clear, measured; backup/config/update, components/backup/websocket.py:358,
// :388), delete a backup (:135), restore one, which writes back the
// configuration directory with .storage/auth* (:161), or test a key on
// one (:199) (ADR 0018, decision 2). And hassio/update/, whose commands
// update an App by its slug, past the gate's stop of the own App, and
// write the options of the backup before an update
// (components/hassio/websocket_api.py:249-355 @7cabde12812); an update
// goes through update.install instead (ADR 0019, decision 3). A floor,
// not the whole Never list as commands.
var neverCommands = []string{
	"auth/", "config/auth/", "config/auth_provider/", "lovelace/resources",
	"supervisor/", "backup/config", "backup/delete", "backup/restore", "backup/can_decrypt_on_download",
	"hassio/update/",
}

// neverExact are single commands on the floor. backup/generate shares its
// prefix with one that is not: it takes a password from the client
// (components/backup/websocket.py:233-241 @7cabde12812), while
// backup/generate_with_automatic_settings takes none (:268) and is
// declarable (ADR 0018, decisions 2 and 5).
//
// The others do whatever the call holds, as call_service does: they run a
// sequence of actions, fire an event, render a template, evaluate a trigger
// or a condition, which are templates too
// (components/websocket_api/commands.py:829, :1122, :1187, :1252, :1343,
// :1395 @cdb49efc161), or have an agent act on a sentence
// (components/conversation/http.py:44, components/assist_pipeline/
// websocket_api.py:63).
var neverExact = []string{
	"backup/generate",
	"execute_script", "fire_event", "render_template", "subscribe_trigger", "test_condition", "subscribe_condition",
	"conversation/process", "assist_pipeline/run",
}

// ServiceShape is the one shape in which the gate's connection lets a
// system service through (ADR 0019, decision 4).
type ServiceShape int

const (
	// ShapeNone is a service that is no system service.
	ShapeNone ServiceShape = iota
	// ShapeBare is a service sent with its domain and name and nothing
	// else: no target, no data.
	ShapeBare
	// ShapeApp is a service sent with no target and data exactly
	// {"app": <slug>}, the slug one the rules decided and never the own
	// App's or "self".
	ShapeApp
	// ShapeInstall is a service aimed at the decided entities, with data
	// exactly {"backup": <bool>}: no version, whatever the entity offers.
	ShapeInstall
)

// systemServices are the services that one tool of tier R3 may declare,
// and no tool of another tier, each with the shape it is sent in:
// restarting Core (ADR 0018, decision 6); starting, stopping and
// restarting an App by its slug (components/hassio/services.py:77,
// :97-99, :211-233 @7cabde12812); installing an update
// (components/update/services.py:95-104) (ADR 0019, decision 4).
// Each is on content.NeverService as well, so no other tier declares it
// and a script or an automation still cannot restart Home Assistant,
// start an App or install an update.
var systemServices = map[string]ServiceShape{
	"homeassistant.restart": ShapeBare,
	"hassio.app_start":      ShapeApp,
	"hassio.app_stop":       ShapeApp,
	"hassio.app_restart":    ShapeApp,
	"update.install":        ShapeInstall,
}

// Endpoint is one thing a tool may send Home Assistant: a WebSocket
// command, one service through call_service, or a REST method on a path.
// A tool declares every endpoint it uses, and the gate hands it a
// connection that refuses everything else (ADR 0008, Writing). The owner
// reads the same value in the tool list, so what is shown and what is
// enforced cannot drift apart.
//
// An Endpoint is built only by Command, Service or REST; the zero value
// admits nothing.
type Endpoint struct {
	kind endpointKind
	// command is a WebSocket command's type.
	command string
	// domain and service name the one service of call_service.
	domain, service string
	// method and path are a REST call's; a path segment "{key}" stands
	// for one key, set in escaped.
	method, path string
	// text marks a REST read whose answer is text, read through
	// Core.Text to TextLimit; query and queryMax are the one query key it
	// may send and the largest integer for it, from 1 (ADR 0022,
	// decision 11).
	text     bool
	query    string
	queryMax int
	// file is what a file endpoint admits below Home Assistant's
	// configuration folder: a listing or a read. There is no write.
	file FileAccess
	// undoOnly limits the endpoint to taking a change back.
	undoOnly bool
	// note is shown to the owner after the endpoint, and changes nothing
	// of what it admits.
	note string
	// cut names what the gate's connection applies to the answer of a read
	// of the recorder before the tool sees it (ADR 0036). A kind, not the
	// function, so that an Endpoint stays comparable.
	cut cutKind
}

// cutKind names a Cutter; cutNone is none.
type cutKind int

const (
	cutNone cutKind = iota
	cutHistoryKind
	cutStatisticsKind
	cutSummaryKind
)

// Cutter removes from Core's answer to a read of the recorder what lies
// before each id's cut: the rows of a removed predecessor, and for the
// remote profile what predates ha-airlock's first sight of the id (ADR
// 0036). sent is the request as it went to Core; cuts holds the cut of
// each id that has one, and an id without one is left as it is. It is
// pure: it knows Core's answer's shape, the gate decides the cuts.
type Cutter func(answer, sent json.RawMessage, cuts map[string]time.Time) (json.RawMessage, error)

// withCut makes the gate's connection pass the command's answer through
// the cutter of kind. A tool whose subjects are Recorded declares its
// every command with one; the connection refuses such a tool's command
// without it.
func (e Endpoint) withCut(kind cutKind) Endpoint {
	e.cut = kind
	return e
}

// Cut returns the endpoint's cutter, nil for none.
func (e Endpoint) Cut() Cutter {
	switch e.cut {
	case cutHistoryKind:
		return cutHistory
	case cutStatisticsKind:
		return cutStatistics
	case cutSummaryKind:
		return cutSummary
	case cutNone:
	}
	return nil
}

type endpointKind int

const (
	endpointNone endpointKind = iota
	endpointCommand
	endpointService
	endpointREST
	endpointFile
)

// FileAccess is what a file endpoint admits (ADR 0020, decision 5). There
// is a listing and a read, and no value for a write: the folder is mounted
// read-only, and no tool may declare that it writes it.
type FileAccess int

// The accesses to Home Assistant's configuration folder.
const (
	fileNone FileAccess = iota
	// FileListing lists one folder.
	FileListing
	// FileReading reads one file.
	FileReading
)

func (a FileAccess) String() string {
	switch a {
	case FileListing:
		return "list"
	case FileReading:
		return "read"
	case fileNone:
	}
	return "nothing"
}

// serviceCommand is the WebSocket command that calls a service. It is
// never declared as a command: a tool declares the one service it calls.
const serviceCommand = "call_service"

// keySegment is the path segment that stands for one key.
const keySegment = hacore.KeySegment

// Command declares a WebSocket command, such as "config/area_registry/list".
func Command(name string) Endpoint {
	return Endpoint{kind: endpointCommand, command: name}
}

// Service declares one service, called through call_service.
func Service(domain, service string) Endpoint {
	return Endpoint{kind: endpointService, domain: domain, service: service}
}

// REST declares a method on a path of Core's REST API, such as
// REST("GET", "/api/config/scene/config/{key}"). At most one segment is
// "{key}".
func REST(method, path string) Endpoint {
	return Endpoint{kind: endpointREST, method: method, path: path}
}

// TextREST declares a GET of a text answer on a path of Core's REST API,
// read through Core.Text. Only the log paths of Core's Supervisor view
// take one (logPaths), and a log path takes nothing else.
func TextREST(path string) Endpoint {
	return Endpoint{kind: endpointREST, method: "GET", path: path, text: true}
}

// WithQuery lets a text endpoint send the query key with an integer from 1
// to most, and nothing else in its query; the confined connection checks
// both. On any other endpoint, and with no key, the declaration is not
// valid.
func (e Endpoint) WithQuery(key string, most int) Endpoint {
	e.query, e.queryMax = key, most
	return e
}

// logPaths are the paths below Core's Supervisor view /api/hassio/ that a
// text endpoint may declare: the logs of Core, the Supervisor and the
// host, and of one App by its slug (ADR 0022, decisions 7 and 8). Every
// other path below the view stays on the Never floor (Valid).
var logPaths = []string{
	"/api/hassio/core/logs",
	"/api/hassio/supervisor/logs",
	"/api/hassio/host/logs",
	appLogPath,
}

// appLogPath is the log of one App, its slug the key.
const appLogPath = "/api/hassio/addons/" + keySegment + "/logs"

// File declares an access to Home Assistant's configuration folder,
// mounted read-only: FileListing or FileReading. The gate hands a tool
// that declares one a handle to the folder; no other tool gets one.
func File(access FileAccess) Endpoint {
	return Endpoint{kind: endpointFile, file: access}
}

// UndoOnly limits the endpoint to taking back a change the tool made.
func (e Endpoint) UndoOnly() Endpoint {
	e.undoOnly = true
	return e
}

// Noted adds a remark for the owner. It changes nothing of what the
// endpoint admits.
func (e Endpoint) Noted(note string) Endpoint {
	e.note = note
	return e
}

// String is the endpoint as the owner reads it in the tool list.
func (e Endpoint) String() string {
	var s string
	var notes []string
	switch e.kind {
	case endpointCommand:
		s = "websocket: " + e.command
	case endpointService:
		s = "websocket: " + serviceCommand + " (" + e.domain + "." + e.service + ")"
	case endpointREST:
		s = "rest: " + e.method + " " + e.path
		if e.query != "" {
			s += "?" + e.query + "=1.." + strconv.Itoa(e.queryMax)
		}
		if e.text {
			notes = append(notes, "text, at most "+strconv.Itoa(TextLimit>>10)+" KiB")
		}
	case endpointFile:
		s = "file: " + e.file.String() + " (Home Assistant's configuration folder, read-only)"
	default:
		return "nothing"
	}
	if e.note != "" {
		notes = append(notes, e.note)
	}
	if e.undoOnly {
		notes = append(notes, "undo only")
	}
	if len(notes) > 0 {
		s += " (" + strings.Join(notes, ", ") + ")"
	}
	return s
}

// Valid reports whether the endpoint is one a tool may declare: built by a
// constructor, with every name given, no command that calls an arbitrary
// service or does whatever else the call holds, no command of user and token management and no service of the
// Never list, and a REST path that is absolute and has no empty segment,
// no dot segment, no query and no fragment. A text endpoint is valid on a
// log path only, a log path only as a text endpoint, and a query only on a
// text endpoint, a key of lower-case letters and underscores with a
// largest value of at least 1.
func (e Endpoint) Valid() bool {
	if (e.query != "" || e.queryMax != 0) && !e.text {
		return false
	}
	switch e.kind {
	case endpointCommand:
		for _, prefix := range neverCommands {
			if strings.HasPrefix(e.command, prefix) {
				return false
			}
		}
		return e.command != "" && e.command != serviceCommand && !slices.Contains(neverExact, e.command)
	case endpointService:
		// Every system service is on this floor, in any case
		// (TestOnlyAnR3ToolDeclaresAnAppServiceOrInstall); only ValidFor
		// lets a tool of R3 declare one.
		if content.NeverService(e.domain + "." + e.service) {
			return false
		}
		return e.domain != "" && e.service != "" && !strings.ContainsAny(e.domain+e.service, ". ")
	case endpointREST:
		return e.validREST()
	case endpointFile:
		// A listing and a read, and nothing else: no write is declarable
		// (TestNoEndpointDeclaresAFileWrite).
		return e.file == FileListing || e.file == FileReading
	default:
		return false
	}
}

// validREST is Valid for a REST endpoint.
func (e Endpoint) validREST() bool {
	if e.method != strings.ToUpper(e.method) || e.method == "" {
		return false
	}
	// A service called over REST would pass beside the check of its
	// target, which reads the WebSocket command (ADR 0009); no tool
	// declares one.
	// The Supervisor's proxy and the backups' downloads are the REST
	// side of the Never floor of commands: /api/hassio/ passes on to
	// the Supervisor, a backup's restore included
	// (components/hassio/http.py:52-55 @7cabde12812), and
	// /api/backup/ downloads a backup, which holds secrets.yaml and
	// .storage/auth* (components/backup/http.py:40) (ADR 0018,
	// decision 2).
	segments, ok := pathSegments(e.path)
	if !ok || len(segments) == 0 {
		return false
	}
	if e.query != "" && (!e.text || e.queryMax < 1 || strings.Trim(e.query, "abcdefghijklmnopqrstuvwxyz_") != "") {
		return false
	}
	if e.text || slices.Contains(logPaths, e.path) {
		// The log paths are the one opening of the floor below, and
		// only as a text read: Core's view passes them on to the
		// Supervisor's logs and nowhere else.
		return e.text && e.method == "GET" && slices.Contains(logPaths, e.path) && (e.query != "" || e.queryMax == 0)
	}
	head := segments[:min(2, len(segments))]
	return !slices.Equal(head, []string{"api", "services"}) && !slices.Equal(head, []string{"api", "hassio"}) &&
		!slices.Equal(head, []string{"api", "backup"})
}

// ValidFor reports whether a tool of the tier may declare the endpoint:
// every valid endpoint, a file endpoint for a tool of R4 only and nothing
// else for one, and for a tool of R3 also exactly a service of
// systemServices (ADR 0018, decision 6; ADR 0019, decision 4). The gate
// confines a tool by it.
func (e Endpoint) ValidFor(tier Tier) bool {
	// The configuration folder is R4's alone, and R4 reaches nothing else
	// (ADR 0020, decision 5).
	if (e.kind == endpointFile) != (tier == R4) {
		return false
	}
	if e.Valid() {
		return true
	}
	return tier == R3 && e.kind == endpointService && SystemService(e.domain, e.service) != ShapeNone
}

// SystemServices returns every system service, written domain.service.
func SystemServices() []string {
	out := make([]string, 0, len(systemServices))
	for s := range systemServices {
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

// SystemService returns the shape of domain.service where it is a service
// of systemServices, written exactly so, and ShapeNone for every other.
// The gate's connection lets a system service through in its shape only.
func SystemService(domain, service string) ServiceShape {
	return systemServices[domain+"."+service]
}

// Undo says whether the endpoint is for taking a change back only.
func (e Endpoint) Undo() bool { return e.undoOnly }

// AdmitsFile reports whether e admits the access to Home Assistant's
// configuration folder.
func (e Endpoint) AdmitsFile(access FileAccess) bool {
	return e.kind == endpointFile && e.Valid() && e.file == access
}

// IsText says whether e is a text endpoint: a raw log of Core's
// Supervisor view, read through Core.Text.
func (e Endpoint) IsText() bool { return e.kind == endpointREST && e.text }

// IsFile says whether e is an access to Home Assistant's configuration
// folder.
func (e Endpoint) IsFile() bool { return e.kind == endpointFile }

// AdmitsCommand reports whether e admits the WebSocket command. For
// call_service, domain and service are the ones the call names; a Service
// endpoint admits exactly that service, and a Command endpoint never
// admits call_service.
func (e Endpoint) AdmitsCommand(command, domain, service string) bool {
	switch e.kind {
	case endpointCommand:
		return command != serviceCommand && command == e.command
	case endpointService:
		return command == serviceCommand && domain == e.domain && service == e.service
	default:
		return false
	}
}

// AdmitsREST reports whether e admits the method on the path with the
// key. path is the declared pattern itself, not a path built from it: the
// key is set into its "{key}" segment, escaped, only after this check
// (hacore.ExpandPath), so no key can reach another path. A pattern with a key
// segment needs a key that is not empty, "." or ".."; a pattern without
// one takes no key.
// A text endpoint admits nothing here: its answer is read by AdmitsText's
// way only.
func (e Endpoint) AdmitsREST(method, path, key string) bool {
	if e.kind != endpointREST || e.text || method != e.method || path != e.path {
		return false
	}
	return admitsKey(path, key)
}

// AdmitsText reports whether e is a text endpoint that admits the path
// with the key and the query: the key as AdmitsREST takes it, and the
// query the declared key with a value from 1 to the declared largest, or
// the zero Query where e declares none. An App's slug is checked further
// by the confined connection (AppKey).
func (e Endpoint) AdmitsText(path, key string, query Query) bool {
	if e.kind != endpointREST || !e.text || path != e.path || !admitsKey(path, key) {
		return false
	}
	if e.query == "" {
		return query == Query{}
	}
	return query.Key == e.query && query.Value >= 1 && query.Value <= e.queryMax
}

// AppKey says whether the endpoint's key is the slug of an App: the
// confined connection lets through only a decided App's, never the own
// App's nor "self" (ADR 0022, decision 11).
func (e Endpoint) AppKey() bool { return e.kind == endpointREST && e.path == appLogPath }

func admitsKey(path, key string) bool {
	if strings.Contains(path, keySegment) {
		return key != "" && key != "." && key != ".."
	}
	return key == ""
}

// pathSegments splits an absolute path into its segments. It refuses a
// path that is not absolute or that carries a query, a fragment, an
// escaped character, an empty segment, a dot segment or more than one key
// segment: none belongs in a declaration.
func pathSegments(path string) ([]string, bool) {
	if !strings.HasPrefix(path, "/") || strings.ContainsAny(path, "?#%\\ ") || strings.Count(path, keySegment) > 1 {
		return nil, false
	}
	segments := strings.Split(path[1:], "/")
	for _, s := range segments {
		if s == "" || s == "." || s == ".." || (strings.Contains(s, keySegment) && s != keySegment) {
			return nil, false
		}
	}
	return segments, true
}

// Strings returns the endpoints as the owner reads them.
func Strings(endpoints []Endpoint) []string {
	out := make([]string, 0, len(endpoints))
	for i := range endpoints {
		out = append(out, endpoints[i].String())
	}
	return out
}
