// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"slices"
	"strings"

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
// one (:199) (ADR 0018, decision 2). A floor, not the whole Never list as
// commands.
var neverCommands = []string{
	"auth/", "config/auth/", "config/auth_provider/", "lovelace/resources",
	"supervisor/", "backup/config", "backup/delete", "backup/restore", "backup/can_decrypt_on_download",
}

// neverExact are commands on the floor that share their prefix with one
// that is not: backup/generate takes a password from the client
// (components/backup/websocket.py:233-241 @7cabde12812), while
// backup/generate_with_automatic_settings takes none (:268) and is
// declarable (ADR 0018, decisions 2 and 5).
var neverExact = []string{"backup/generate"}

// systemServices are the services on the Never floor that one tool of
// tier R3 may still declare, and no tool of another tier: restarting
// Core (ADR 0018, decision 6). content.NeverService keeps refusing it in
// configuration that acts, so a script or an automation still cannot
// restart Home Assistant.
var systemServices = []string{"homeassistant.restart"}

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
	// undoOnly limits the endpoint to taking a change back.
	undoOnly bool
	// note is shown to the owner after the endpoint, and changes nothing
	// of what it admits.
	note string
}

type endpointKind int

const (
	endpointNone endpointKind = iota
	endpointCommand
	endpointService
	endpointREST
)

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
	switch e.kind {
	case endpointCommand:
		s = "websocket: " + e.command
	case endpointService:
		s = "websocket: " + serviceCommand + " (" + e.domain + "." + e.service + ")"
	case endpointREST:
		s = "rest: " + e.method + " " + e.path
	default:
		return "nothing"
	}
	var notes []string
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
// service, no command of user and token management and no service of the
// Never list, and a REST path that is absolute and has no empty segment,
// no dot segment, no query and no fragment.
func (e Endpoint) Valid() bool {
	switch e.kind {
	case endpointCommand:
		for _, prefix := range neverCommands {
			if strings.HasPrefix(e.command, prefix) {
				return false
			}
		}
		return e.command != "" && e.command != serviceCommand && !slices.Contains(neverExact, e.command)
	case endpointService:
		if content.NeverService(e.domain + "." + e.service) {
			return false
		}
		return e.domain != "" && e.service != "" && !strings.ContainsAny(e.domain+e.service, ". ")
	case endpointREST:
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
		head := segments[:min(2, len(segments))]
		return !slices.Equal(head, []string{"api", "services"}) && !slices.Equal(head, []string{"api", "hassio"}) &&
			!slices.Equal(head, []string{"api", "backup"})
	default:
		return false
	}
}

// ValidFor reports whether a tool of the tier may declare the endpoint:
// every valid endpoint, and for a tool of R3 also exactly a service of
// systemServices (ADR 0018, decision 6). The gate confines a tool by it.
func (e Endpoint) ValidFor(tier Tier) bool {
	if e.Valid() {
		return true
	}
	return tier == R3 && e.kind == endpointService && SystemService(e.domain, e.service)
}

// SystemService reports whether domain.service is a service of
// systemServices: one that acts on Home Assistant as a whole, names no
// entity and is sent with no data (ADR 0018, decision 6).
func SystemService(domain, service string) bool {
	return slices.Contains(systemServices, domain+"."+service)
}

// Undo says whether the endpoint is for taking a change back only.
func (e Endpoint) Undo() bool { return e.undoOnly }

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
func (e Endpoint) AdmitsREST(method, path, key string) bool {
	if e.kind != endpointREST || method != e.method || path != e.path {
		return false
	}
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
	for _, e := range endpoints {
		out = append(out, e.String())
	}
	return out
}
