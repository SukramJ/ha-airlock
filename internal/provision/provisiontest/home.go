// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package provisiontest provides a stand-in for the Home Assistant that
// provisioning talks to, for the tests of provisioning and of its wiring.
package provisiontest

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/hacore/hacoretest"
)

// OpenedNotice is the id of the notification that says a change in Home
// Assistant opened an entity. A call that creates or dismisses it is
// recorded in Services with the id after a space, so that it is told
// apart from the approval's notification.
const OpenedNotice = "ha_airlock_opened"

// UserExistsNotice is the id of the notification that names a leftover
// user of ha-airlock's name (provision.UserExistsNotice, which this
// package cannot import); Services notes it like OpenedNotice.
const UserExistsNotice = "ha_airlock_user_exists"

// SessionNotice is the id of the notification of the work session; Services
// notes it like OpenedNotice.
const SessionNotice = "ha_airlock_session"

// The values the stand-in accepts and issues.
const (
	SupervisorToken = "supervisor-token-for-test"
	RefreshToken    = "refresh-token-for-test"
	AccessToken     = "access-token-for-test"
	NewUserID       = "user-id-created-by-test"
)

// Home is a stand-in for one Home Assistant: the Supervisor, with its Core
// info and its proxy to Core, and Core's own auth endpoints and WebSocket,
// sharing one set of users.
type Home struct {
	// Supervisor serves /core/info and the proxy's /core/websocket.
	Supervisor *httptest.Server
	Core       *httptest.Server
	// supervisorMux is the Supervisor's handler, served once more on a
	// socket by SupervisorSocket.
	supervisorMux *http.ServeMux

	Mu            sync.Mutex
	ExistingUsers []string // usernames present before provisioning
	// ExistingNames are users present before provisioning with a name and
	// no login: Core lists them with a null username
	// (homeassistant/components/config/auth.py:169-183 @7cabde12812).
	ExistingNames []string
	// ExistingIDs replaces the id ExistingID gives an existing user, by its
	// username or name: a test sends an id Core would not have.
	ExistingIDs map[string]string
	// ExistingOwner lists every existing user as the owner, whom Core
	// does not delete (homeassistant/components/config/auth.py:61-77
	// @4bd327bcfb7).
	ExistingOwner bool
	// ExistingSystemGenerated lists every existing user as a system user,
	// whom Core does not delete either.
	ExistingSystemGenerated bool
	Passwords               map[string]string
	Created                 []string
	// CreatedParams are the parameters of each config/auth/create, as they
	// arrived, without the id and the type.
	CreatedParams []json.RawMessage
	Deleted       []string
	ProxyCommands []string
	// ProxyFail answers each proxy command it names with that error code
	// instead of a result.
	ProxyFail map[string]string
	// ProxyServiceCalls are the call_service messages the proxy received.
	ProxyServiceCalls []json.RawMessage
	// OnProxy, when set, is called with each proxy command before it is
	// noted and answered: a test looks at the audit log at the moment a
	// command arrives.
	OnProxy func(command string)
	// Services are the service calls Core received, as domain.service; the
	// opened notice's with its id after a space (OpenedNotice).
	Services []string
	// ServiceCalls are the same calls as the messages arrived.
	ServiceCalls  []json.RawMessage
	LoginFails    bool
	RefreshStatus int
	// CoreResults are canned results of Core's own WebSocket commands, by
	// command type, as JSON.
	CoreResults map[string]string
	// NoAppSlug makes the Supervisor fail to say the App's slug.
	NoAppSlug bool
	// CoreFail answers each command it names with that error code
	// instead of a result; a call_service is named by its domain.service.
	CoreFail map[string]string
	// CoreFailThen changes CoreFail once a command has been answered
	// without an error: by the command's type, the failures that hold
	// from then on. It is used once and removed.
	CoreFailThen map[string]map[string]string
	// Events are the events Core's WebSocket pushes to its subscriptions.
	Events *hacoretest.Events
	// CoreThen changes CoreResults once a command has been answered: by
	// the command's type, the results that hold from then on. A write
	// that changes what a later read returns is set up with it.
	CoreThen map[string]map[string]string
	// CoreCommands are the commands Core's WebSocket received, other than
	// service calls.
	CoreCommands []string
	// CoreMessages are the same commands with what they carried: the
	// type, a space, and the message as it arrived.
	CoreMessages []string
	// CoreREST are canned answers of Core's REST API, by method, a space
	// and the path as it arrived. A request without one is answered 404,
	// as Core answers a configuration it does not hold.
	CoreREST map[string]string
	// CoreText are canned text answers of Core's REST API, by method, a
	// space and the path as it arrived, served as text/plain. A request
	// answered from it is recorded in CoreRequests with its query.
	CoreText map[string]string
	// CoreRequests are the REST requests Core received with the access
	// token: the method, a space and the path.
	CoreRequests []string
	// Hold, when set, is called with each REST request that carries the
	// access token, as CoreRequests notes it, before it is noted and
	// answered: a test holds a request back by not returning.
	Hold func(request string)
	// Scenes, when not nil, is the scene store behind
	// /api/config/scene/config/{key}: the stored configuration by key, as
	// JSON. GET answers it or 404, POST replaces the scene whole with the
	// body and the key as its id, as Core does
	// (components/config/scene.py:67-89 @78677c03648), DELETE removes it.
	// A new scene's entity scene.<key> is added to the canned answer of
	// config/entity_registry/list, a removed one taken out.
	Scenes map[string]string
	// NoSceneReload keeps the event scene_reloaded back that Core fires
	// once it has loaded the scenes after a save
	// (components/homeassistant/scene.py:214 @cdb49efc161), as a reload
	// that fails does.
	NoSceneReload bool
	// SceneBodies are the bodies of the scene POSTs, as they arrived.
	SceneBodies []string
	// Scripts, when not nil, is the script store behind
	// /api/config/script/config/{key}, as Scenes, but a POST stores the
	// body as it came, without the key, and GET answers it so
	// (components/config/view.py:184-188, config/script.py:56-64
	// @cb180946f06). A new script's entity script.<key> of the platform
	// script is added to config/entity_registry/list.
	Scripts map[string]string
	// ScriptBodies are the bodies of the script POSTs, as they arrived.
	ScriptBodies []string
	// Automations, when not nil, is the automation store behind
	// /api/config/automation/config/{key}, as Scenes: GET answers the item
	// with its id (components/config/view.py:218-222), POST replaces the
	// whole item, and an id in the body overrides the key it was posted
	// under (components/config/automation.py:67, :85 @cb180946f06). A new
	// automation's entity automation.<key> of the platform automation is
	// added to config/entity_registry/list.
	Automations map[string]string
	// AutomationBodies are the bodies of the automation POSTs, as they
	// arrived.
	AutomationBodies []string
	// RefuseConfigPost answers every POST to a configuration store 400,
	// as Core answers a configuration that does not validate, and every
	// create of a helper store with an error, and stores nothing.
	RefuseConfigPost bool
	// NoConfigEntity stores what a POST to a configuration store or a
	// helper create carries, but adds no entity: a Home Assistant that does
	// not load the file, or registers the helper late.
	NoConfigEntity bool
	// DropConfigPostAnswer stores what a POST to a configuration store
	// carries and closes the connection without an answer: a write whose
	// answer was lost.
	DropConfigPostAnswer bool
	// DropHelperCreateAnswer stores what a helper create carries, as
	// Helpers says, and closes the connection without an answer: a create
	// whose answer was lost.
	DropHelperCreateAnswer bool
	// FailConfigReads answers this many GETs of a configuration store,
	// after the next POST to one, with 500.
	FailConfigReads int
	// failingReads counts down FailConfigReads once a POST has run.
	failingReads int
	// FailConfigGets answers every GET of a configuration store 500.
	FailConfigGets bool
	// KeepEntryOnDelete says the hook did not remove the entry: a DELETE
	// of a configuration store's item leaves its registry entry in the
	// list and keeps no deleted entry.
	KeepEntryOnDelete bool
	// DropLabelsOnRestore are label ids taken out of an entry when a POST
	// restores it: the owner removed the label in between, and Core takes
	// a removed label out of the deleted entries too
	// (helpers/entity_registry.py:2702-2712 @cb180946f06).
	DropLabelsOnRestore []string
	// States are the states of the automations the stand-in registered,
	// by entity id, as GET /api/states/{entity_id} answers them: a fresh
	// automation is "on", a restored one comes back with the state it had
	// when deleted (helpers/restore_state.py:227-231 @cb180946f06).
	States map[string]string
	// RestoreOn makes a restored automation come back "on" whatever it was
	// when deleted: a restore whose stored state was lost.
	RestoreOn bool
	// Helpers, when not nil, are the helper stores behind <domain>/create,
	// <domain>/list and <domain>/delete, by domain: each item by its id, as
	// JSON without the id. A create files the item under the slug of its
	// name, with a suffix where that is taken (helpers/collection.py:96-106
	// @cb180946f06), and registers its entity <domain>.<id> of the platform
	// <domain> as a configuration store's POST does, restoring a deleted
	// entry kept for the id; a delete removes the item and keeps its entry
	// as deleted (helpers/collection.py:482-485 @cb180946f06). A domain
	// without a store is answered from CoreResults.
	Helpers map[string]map[string]string
	// Dashboards, when not nil, is the lovelace stand-in (lovelaceCommand):
	// every dashboard as lovelace/dashboards/list gives it, by url_path, as
	// JSON with its id and mode.
	Dashboards map[string]string
	// Backup, when not nil, is the backup manager's stand-in
	// (backupCommand).
	Backup *Backup
	// Hassio, when not nil, is the Supervisor integration's stand-in
	// (hassioCommand).
	Hassio *Hassio
	// DashboardConfigs are the dashboards' configurations by url_path, as
	// JSON; one not here answers config_not_found.
	DashboardConfigs map[string]string
	// Unnamed counts the lovelace/config commands that arrived without a
	// url_path string, or with force: the default dashboard, or a read
	// that can fire an event. A test that drives the dashboard tools
	// expects none.
	Unnamed int
	// ConfigReads counts the lovelace/config reads answered, and
	// OnConfigRead, when set, is called with Mu held after each with its
	// count: a test changes what a later read finds.
	ConfigReads  int
	OnConfigRead func(h *Home, n int)
	// deleted are the entries a DELETE removed, by platform and unique id,
	// as Core keeps them (helpers/entity_registry.py:1826-1862
	// @cb180946f06).
	deleted map[string]deletedEntry
	// entryIDs counts the registry ids issued.
	entryIDs int
}

// deletedEntry is a registry entry a DELETE removed and the state its
// automation had then ("" when it had none).
type deletedEntry struct {
	// entry is wire-decoded JSON of the registry entry.
	entry map[string]any
	state string
}

// deletedKey names a deleted entry by its platform and unique id.
func deletedKey(platform, uniqueID string) string {
	return platform + "\x00" + uniqueID
}

// configStore is one of Core's configuration editors the stand-in keeps.
type configStore struct {
	prefix, domain, platform string
	// idInBody says the store holds the key as the config's id, as the
	// scene editor does.
	idInBody bool
	// bodyIDWins says an id in the body is the key the item is stored
	// under, as the automation editor does.
	bodyIDWins bool
	items      func(h *Home) map[string]string
	bodies     func(h *Home) *[]string
}

var configStores = []configStore{
	{
		prefix: "/api/config/scene/config/", domain: "scene", platform: "homeassistant", idInBody: true,
		items: func(h *Home) map[string]string { return h.Scenes }, bodies: func(h *Home) *[]string { return &h.SceneBodies },
	},
	{
		prefix: "/api/config/script/config/", domain: "script", platform: "script",
		items: func(h *Home) map[string]string { return h.Scripts }, bodies: func(h *Home) *[]string { return &h.ScriptBodies },
	},
	{
		prefix: "/api/config/automation/config/", domain: "automation", platform: "automation", idInBody: true, bodyIDWins: true,
		items: func(h *Home) map[string]string { return h.Automations }, bodies: func(h *Home) *[]string { return &h.AutomationBodies },
	},
}

// NewHome starts the stand-in; it stops with the test.
func NewHome(t *testing.T) *Home {
	t.Helper()
	h := &Home{Passwords: map[string]string{}, RefreshStatus: http.StatusOK}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/login_flow", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"type":"form","flow_id":"flow-1","step_id":"init"}`)
	})
	mux.HandleFunc("POST /auth/login_flow/flow-1", h.submitLogin)
	mux.HandleFunc("POST /auth/token", h.token)
	h.Events = hacoretest.NewEvents()
	mux.Handle("/api/websocket", hacoretest.HandlerEvents(AccessToken, h.coreCommand, h.Events))
	mux.HandleFunc("/api/", h.coreREST)
	h.Core = httptest.NewServer(mux)
	t.Cleanup(h.Core.Close)

	_, corePort, err := net.SplitHostPort(h.Core.Listener.Addr().String())
	if err != nil {
		t.Fatalf("split core address: %v", err)
	}
	sup := http.NewServeMux()
	sup.HandleFunc("GET /core/info", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+SupervisorToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = io.WriteString(w, `{"result":"ok","data":{"port":`+corePort+`,"ssl":false}}`)
	})
	sup.HandleFunc("GET /addons/self/info", func(w http.ResponseWriter, r *http.Request) {
		h.Mu.Lock()
		noSlug := h.NoAppSlug
		h.Mu.Unlock()
		if noSlug {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+SupervisorToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = io.WriteString(w, `{"result":"ok","data":{"slug":"`+AppSlug+`","name":"ha-airlock"}}`)
	})
	sup.Handle("/core/websocket", hacoretest.HandlerFunc(SupervisorToken, h.proxyCommand))
	h.Supervisor = httptest.NewServer(sup)
	t.Cleanup(h.Supervisor.Close)
	h.supervisorMux = sup
	return h
}

// SupervisorSocket serves the same Supervisor on a Unix socket and returns
// its path. As on the real socket the caller is identified by the socket
// (supervisor@0097bc7 supervisor/api/middleware/security.py:349-360): a
// request that carries a token is refused, so a token sent where it is not
// needed shows. The proxy's WebSocket takes the auth frame a container
// without a token sends, an empty one; the real proxy ignores the frame's
// content (supervisor/api/proxy.py:377-381).
func (h *Home) SupervisorSocket(t *testing.T) string {
	t.Helper()
	// A short directory: a socket path is bounded to about a hundred bytes.
	dir, err := os.MkdirTemp("", "sup")
	if err != nil {
		t.Fatalf("socket directory: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "api.sock")
	var lc net.ListenConfig
	listener, err := lc.Listen(t.Context(), "unix", path)
	if err != nil {
		t.Fatalf("listen on the socket: %v", err)
	}
	proxy := hacoretest.HandlerFunc("", h.proxyCommand)
	srv := &http.Server{
		ReadHeaderTimeout: 5 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "" {
				http.Error(w, "a token on the socket", http.StatusBadRequest)
				return
			}
			if r.URL.Path == "/core/websocket" {
				proxy.ServeHTTP(w, r)
				return
			}
			r = r.Clone(r.Context())
			r.Header.Set("Authorization", "Bearer "+SupervisorToken)
			h.supervisorMux.ServeHTTP(w, r)
		}),
	}
	go func() { _ = srv.Serve(listener) }()
	t.Cleanup(func() { _ = srv.Close() })
	return path
}

// ExistingID is the id Core lists for an existing user of that username or
// name: 32 hex digits, the form of Core's ids (uuid4().hex,
// homeassistant/auth/models.py:63 @4bd327bcfb7).
func ExistingID(name string) string {
	sum := sha256.Sum256([]byte(name))
	return hex.EncodeToString(sum[:16])
}

func (h *Home) existingID(name string) string {
	if id, ok := h.ExistingIDs[name]; ok {
		return id
	}
	return ExistingID(name)
}

func (h *Home) proxyCommand(commandType string, raw json.RawMessage) (result, errorCode string) {
	h.Mu.Lock()
	onProxy := h.OnProxy
	h.Mu.Unlock()
	if onProxy != nil {
		onProxy(commandType)
	}
	h.Mu.Lock()
	defer h.Mu.Unlock()
	h.ProxyCommands = append(h.ProxyCommands, commandType)
	if code, ok := h.ProxyFail[commandType]; ok {
		return "", code
	}
	var cmd struct {
		UserID   string `json:"user_id"`
		Username string `json:"username"`
		Password string `json:"password"`
		Name     string `json:"name"`
	}
	_ = json.Unmarshal(raw, &cmd)
	switch commandType {
	case "config/auth/list":
		users := make([]map[string]any, 0, 1+len(h.ExistingUsers)+len(h.ExistingNames))
		users = append(users, map[string]any{"id": "someone-else-id", "name": "Someone", "username": "someone-else"})
		for _, name := range h.ExistingUsers {
			users = append(users, map[string]any{"id": h.existingID(name), "name": name, "username": name, "is_owner": h.ExistingOwner, "system_generated": h.ExistingSystemGenerated})
		}
		for _, name := range h.ExistingNames {
			users = append(users, map[string]any{"id": h.existingID(name), "name": name, "username": nil, "is_owner": h.ExistingOwner, "system_generated": h.ExistingSystemGenerated})
		}
		out, _ := json.Marshal(users)
		return string(out), ""
	case "config/auth/create":
		h.Created = append(h.Created, cmd.Name)
		var params map[string]json.RawMessage
		_ = json.Unmarshal(raw, &params)
		delete(params, "id")
		delete(params, "type")
		kept, _ := json.Marshal(params)
		h.CreatedParams = append(h.CreatedParams, kept)
		return `{"user":{"id":"` + NewUserID + `"}}`, ""
	case "config/auth_provider/homeassistant/create":
		h.Passwords[cmd.Username] = cmd.Password
		return `null`, ""
	case "config/auth/delete":
		h.Deleted = append(h.Deleted, cmd.UserID)
		return `null`, ""
	case "call_service":
		h.ProxyServiceCalls = append(h.ProxyServiceCalls, append(json.RawMessage(nil), raw...))
		return `null`, ""
	default:
		return "", "unknown_command"
	}
}

func (h *Home) submitLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	h.Mu.Lock()
	want, known := h.Passwords[body.Username]
	fails := h.LoginFails
	h.Mu.Unlock()
	if fails || !known || want != body.Password {
		_, _ = io.WriteString(w, `{"type":"form","flow_id":"flow-1","errors":{"base":"invalid_auth"}}`)
		return
	}
	_, _ = io.WriteString(w, `{"type":"create_entry","flow_id":"flow-1","result":"code-1"}`)
}

func (h *Home) token(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	h.Mu.Lock()
	refreshStatus := h.RefreshStatus
	h.Mu.Unlock()
	switch r.PostForm.Get("grant_type") {
	case "authorization_code":
		if r.PostForm.Get("code") != "code-1" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = io.WriteString(w, `{"access_token":"`+AccessToken+`","refresh_token":"`+RefreshToken+`"}`)
	case "refresh_token":
		if refreshStatus != http.StatusOK || r.PostForm.Get("refresh_token") != RefreshToken {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = io.WriteString(w, `{"access_token":"`+AccessToken+`"}`)
	default:
		w.WriteHeader(http.StatusBadRequest)
	}
}

func (h *Home) coreCommand(commandType string, raw json.RawMessage) (result, errorCode string) {
	if commandType != "call_service" {
		h.Mu.Lock()
		defer h.Mu.Unlock()
		h.CoreCommands = append(h.CoreCommands, commandType)
		h.CoreMessages = append(h.CoreMessages, commandType+" "+string(raw))
		if code, ok := h.CoreFail[commandType]; ok {
			return "", code
		}
		if h.Backup != nil && strings.HasPrefix(commandType, "backup/") {
			return h.backupCommand(commandType)
		}
		if h.Hassio != nil {
			if result, errorCode, handled := h.hassioCommand(commandType, raw); handled {
				return result, errorCode
			}
		}
		if h.Dashboards == nil && commandType == "lovelace/dashboards/list" {
			// Core always lists the dashboards: lovelace is set up with
			// the frontend (components/frontend/manifest.json @357c709e39a).
			return "[]", ""
		}
		if h.Dashboards != nil && strings.HasPrefix(commandType, "lovelace/") {
			result, errorCode = h.lovelaceCommand(commandType, raw)
			if then, ok := h.CoreFailThen[commandType]; ok && errorCode == "" {
				if h.CoreFail == nil {
					h.CoreFail = map[string]string{}
				}
				maps.Copy(h.CoreFail, then)
				delete(h.CoreFailThen, commandType)
			}
			return result, errorCode
		}
		if domain, verb, ok := strings.Cut(commandType, "/"); ok && h.Helpers[domain] != nil {
			if result, errorCode, handled := h.helperCommand(domain, verb, raw); handled {
				return result, errorCode
			}
		}
		if commandType == "script/config" && h.Scripts != nil || commandType == "automation/config" && h.Automations != nil {
			return h.runningConfig(commandType, raw)
		}
		if canned, ok := h.CoreResults[commandType]; ok {
			for then, result := range h.CoreThen[commandType] {
				h.CoreResults[then] = result
			}
			return canned, ""
		}
		if commandType == "config/entity_registry/get" {
			return h.entryAnswer(raw)
		}
		if empty, ok := emptyRegistries[commandType]; ok {
			return empty, ""
		}
		return "", "unknown_command"
	}
	var cmd struct {
		Domain      string `json:"domain"`
		Service     string `json:"service"`
		ServiceData struct {
			NotificationID string `json:"notification_id"`
		} `json:"service_data"`
	}
	_ = json.Unmarshal(raw, &cmd)
	called := cmd.Domain + "." + cmd.Service
	if id := cmd.ServiceData.NotificationID; id == OpenedNotice || id == UserExistsNotice || id == SessionNotice {
		called += " " + id
	}
	h.Mu.Lock()
	defer h.Mu.Unlock()
	h.Services = append(h.Services, called)
	h.ServiceCalls = append(h.ServiceCalls, append(json.RawMessage(nil), raw...))
	if code, ok := h.CoreFail[called]; ok {
		return "", code
	}
	return `null`, ""
}

// coreREST answers Core's REST API: the access token only, a canned answer
// or Core's 404.
func (h *Home) coreREST(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer "+AccessToken {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	request := r.Method + " " + r.URL.EscapedPath()
	h.Mu.Lock()
	hold := h.Hold
	h.Mu.Unlock()
	if hold != nil {
		hold(request)
	}
	h.Mu.Lock()
	text, isText := h.CoreText[request]
	if isText {
		h.CoreRequests = append(h.CoreRequests, request+"?"+r.URL.RawQuery)
	} else {
		h.CoreRequests = append(h.CoreRequests, request)
	}
	canned, ok := h.CoreREST[request]
	h.Mu.Unlock()
	if isText {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, text)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if entityID, in := strings.CutPrefix(r.URL.Path, "/api/states/"); in && !ok && r.Method == http.MethodGet {
		h.stateAnswer(w, entityID)
		return
	}
	for i := range configStores {
		store := &configStores[i]
		h.Mu.Lock()
		kept := store.items(h) != nil
		h.Mu.Unlock()
		if key, in := strings.CutPrefix(r.URL.Path, store.prefix); in && kept && !ok {
			h.config(w, r, store, key)
			return
		}
	}
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"message":"Resource not found"}`)
		return
	}
	_, _ = io.WriteString(w, canned)
}

// config answers the store for the key, unescaped as Core's router
// unescapes it.
func (h *Home) config(w http.ResponseWriter, r *http.Request, store *configStore, key string) {
	h.Mu.Lock()
	defer h.Mu.Unlock()
	notFound := func(status int) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, `{"message":"Resource not found"}`)
	}
	items := store.items(h)
	stored, exists := items[key]
	switch r.Method {
	case http.MethodGet:
		if h.failingReads > 0 || h.FailConfigGets {
			h.failingReads = max(h.failingReads-1, 0)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if !exists {
			notFound(http.StatusNotFound)
			return
		}
		_, _ = io.WriteString(w, stored)
	case http.MethodPost:
		body, err := io.ReadAll(r.Body)
		var fields map[string]any
		if err != nil || json.Unmarshal(body, &fields) != nil || fields == nil || h.RefuseConfigPost {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"message":"Invalid JSON specified."}`)
			return
		}
		bodies := store.bodies(h)
		*bodies = append(*bodies, string(body))
		value := body
		if id, ok := fields["id"].(string); ok && store.bodyIDWins {
			key = id
			_, exists = items[key]
		}
		if store.idInBody {
			fields["id"] = key
			value, _ = json.Marshal(fields)
		}
		items[key] = string(value)
		if store.domain == "scene" && !h.NoSceneReload {
			// Core reloads in a task of its own, after its answer.
			go h.Events.Fire("scene_reloaded", "{}")
		}
		h.failingReads = h.FailConfigReads
		if !exists && !h.NoConfigEntity {
			h.register(store, key)
		}
		if h.DropConfigPostAnswer {
			if conn, _, err := http.NewResponseController(w).Hijack(); err == nil {
				_ = conn.Close()
			}
			return
		}
		_, _ = io.WriteString(w, `{"result":"ok"}`)
	case http.MethodDelete:
		// Core answers a key the file does not hold 400, not 404
		// (components/config/view.py:156-157 @cb180946f06).
		if !exists {
			notFound(http.StatusBadRequest)
			return
		}
		delete(items, key)
		h.unregister(store, key)
		_, _ = io.WriteString(w, `{"result":"ok"}`)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// entries reads the canned entity registry list. Called with Mu held.
func (h *Home) entries() []map[string]any {
	// Wire-decoded JSON: the entries carry whatever a test canned.
	var entries []map[string]any
	if list, ok := h.CoreResults["config/entity_registry/list"]; ok {
		_ = json.Unmarshal([]byte(list), &entries)
	}
	return entries
}

// setEntries writes the canned entity registry list. Called with Mu held.
func (h *Home) setEntries(entries []map[string]any) {
	if h.CoreResults == nil {
		h.CoreResults = map[string]string{}
	}
	if entries == nil {
		entries = []map[string]any{}
	}
	list, _ := json.Marshal(entries)
	h.CoreResults["config/entity_registry/list"] = string(list)
}

// register adds the entity of the store's object under the key to the
// canned entity registry list. An entry the list already holds stays as
// it is; a deleted entry kept for the key is restored, as Core restores
// it (helpers/entity_registry.py:1689-1712 @cb180946f06); otherwise the
// entry is fresh. Called with Mu held.
func (h *Home) register(store *configStore, key string) {
	entries := h.entries()
	for _, e := range entries {
		if e["platform"] == store.platform && e["unique_id"] == key {
			if id, _ := e["entity_id"].(string); store.domain == "automation" && h.States[id] == "" {
				h.setState(id, "on")
			}
			return
		}
	}
	h.entryIDs++
	entityID := store.domain + "." + key
	entry := map[string]any{
		"entity_id": entityID, "id": "reg-" + strconv.Itoa(h.entryIDs), "platform": store.platform, "unique_id": key,
		"name": nil, "original_name": key, "labels": []any{}, "area_id": nil, "icon": nil, "aliases": []any{},
		"categories": map[string]any{}, "disabled_by": nil, "hidden_by": nil, "options": map[string]any{},
	}
	state := "on"
	if kept, ok := h.deleted[deletedKey(store.platform, key)]; ok {
		delete(h.deleted, deletedKey(store.platform, key))
		for _, field := range []string{
			"id", "labels", "area_id", "name", "icon", "aliases", "categories", "device_class", "disabled_by", "hidden_by", "options",
		} {
			if v, ok := kept.entry[field]; ok {
				entry[field] = v
			}
		}
		entry["labels"] = withoutLabels(entry["labels"], h.DropLabelsOnRestore)
		// The entity id comes back only when no entry holds it now.
		if keptID, _ := kept.entry["entity_id"].(string); keptID != "" && entryIndex(entries, keptID) < 0 {
			entityID = keptID
			entry["entity_id"] = keptID
		}
		if kept.state != "" && !h.RestoreOn {
			state = kept.state
		}
	}
	entries = append(entries, entry)
	h.setEntries(entries)
	if store.domain == "automation" {
		h.setState(entityID, state)
	}
}

// unregister takes the entity of the store's object under the key out of
// the canned entity registry list and keeps it as a deleted entry, with
// its automation's state, as Core's hook removes it
// (components/config/automation.py:29-38 @cb180946f06) and the registry
// keeps it (helpers/entity_registry.py:1826-1862). With KeepEntryOnDelete
// the entry stays. The state goes either way. Called with Mu held.
func (h *Home) unregister(store *configStore, key string) {
	entries := h.entries()
	kept := entries[:0]
	for _, e := range entries {
		if e["platform"] != store.platform || e["unique_id"] != key {
			kept = append(kept, e)
			continue
		}
		id, _ := e["entity_id"].(string)
		state := h.States[id]
		delete(h.States, id)
		if h.KeepEntryOnDelete {
			kept = append(kept, e)
			continue
		}
		if h.deleted == nil {
			h.deleted = map[string]deletedEntry{}
		}
		h.deleted[deletedKey(store.platform, key)] = deletedEntry{entry: e, state: state}
	}
	h.setEntries(kept)
}

// setState records an automation's state. Called with Mu held.
func (h *Home) setState(entityID, state string) {
	if h.States == nil {
		h.States = map[string]string{}
	}
	h.States[entityID] = state
}

// withoutLabels is the labels without the dropped ones.
//
// labels is wire-decoded JSON: a list of label ids.
func withoutLabels(labels any, dropped []string) []any {
	list, _ := labels.([]any)
	out := []any{}
	for _, l := range list {
		if id, ok := l.(string); ok && slices.Contains(dropped, id) {
			continue
		}
		out = append(out, l)
	}
	return out
}

// entryIndex is the index of the entry with the entity id, or -1.
func entryIndex(entries []map[string]any, entityID string) int {
	for i, e := range entries {
		if e["entity_id"] == entityID {
			return i
		}
	}
	return -1
}

// entryAnswer answers config/entity_registry/get from the canned list:
// the entry with the message's entity id, or Core's not_found. Called
// with Mu held.
func (h *Home) entryAnswer(raw json.RawMessage) (result, errorCode string) {
	var msg struct {
		EntityID string `json:"entity_id"`
	}
	_ = json.Unmarshal(raw, &msg)
	entries := h.entries()
	i := entryIndex(entries, msg.EntityID)
	if i < 0 {
		return "", "not_found"
	}
	out, _ := json.Marshal(entries[i])
	return string(out), ""
}

// stateAnswer answers GET /api/states/{entity_id} for an automation the
// stand-in registered, or Core's 404 (components/api/__init__.py:254-259
// @cb180946f06).
func (h *Home) stateAnswer(w http.ResponseWriter, entityID string) {
	h.Mu.Lock()
	state, known := h.States[entityID]
	known = known && entryIndex(h.entries(), entityID) >= 0
	h.Mu.Unlock()
	if !known {
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"message":"Entity not found."}`)
		return
	}
	out, _ := json.Marshal(map[string]any{"entity_id": entityID, "state": state, "attributes": map[string]any{}})
	_, _ = w.Write(out)
}

// Entry is a copy of the registry entry with the entity id, nil when the
// list holds none.
//
// The entry is wire-decoded JSON, as the list carries it.
func (h *Home) Entry(entityID string) map[string]any {
	h.Mu.Lock()
	defer h.Mu.Unlock()
	entries := h.entries()
	i := entryIndex(entries, entityID)
	if i < 0 {
		return nil
	}
	return entries[i]
}

// SetEntry merges the fields into the registry entry with the entity id,
// as the owner's edit in Home Assistant would; a new entity_id moves the
// automation's state with it. An entity the list does not hold is left
// alone.
//
// The fields are JSON values, as the list carries them.
func (h *Home) SetEntry(entityID string, fields map[string]any) {
	h.Mu.Lock()
	defer h.Mu.Unlock()
	entries := h.entries()
	i := entryIndex(entries, entityID)
	if i < 0 {
		return
	}
	for k, v := range fields {
		entries[i][k] = v
	}
	if newID, ok := fields["entity_id"].(string); ok && newID != entityID {
		if state, had := h.States[entityID]; had {
			delete(h.States, entityID)
			h.States[newID] = state
		}
	}
	h.setEntries(entries)
}

// KeepDeleted keeps a registry entry as deleted under the platform and
// the key, as Core keeps one an owner's deletion in Home Assistant removed
// (helpers/entity_registry.py:1826-1862 @cb180946f06): a creation under the
// same key takes it back.
//
// The entry is wire-decoded JSON, as the list carries it.
func (h *Home) KeepDeleted(platform, key string, entry map[string]any) {
	h.Mu.Lock()
	defer h.Mu.Unlock()
	if h.deleted == nil {
		h.deleted = map[string]deletedEntry{}
	}
	h.deleted[deletedKey(platform, key)] = deletedEntry{entry: entry}
}

// helperCommand answers <domain>/create, /list, /update and /delete from the
// domain's helper store; handled is false for every other command. Called
// with Mu held.
func (h *Home) helperCommand(domain, verb string, raw json.RawMessage) (result, errorCode string, handled bool) {
	items := h.Helpers[domain]
	store := &configStore{domain: domain, platform: domain}
	// Wire-decoded JSON: the fields of a helper, whatever its domain.
	var msg map[string]any
	_ = json.Unmarshal(raw, &msg)
	switch verb {
	case "list":
		out := make([]map[string]any, 0, len(items))
		for _, id := range slices.Sorted(maps.Keys(items)) {
			var item map[string]any
			_ = json.Unmarshal([]byte(items[id]), &item)
			item["id"] = id
			out = append(out, item)
		}
		list, _ := json.Marshal(out)
		return string(list), "", true
	case "create":
		if h.RefuseConfigPost {
			return "", "invalid_format", true
		}
		delete(msg, "type")
		delete(msg, "id")
		name, _ := msg["name"].(string)
		id := helperSlug(name)
		for n := 2; items[id] != ""; n++ {
			id = helperSlug(name) + "_" + strconv.Itoa(n)
		}
		item, _ := json.Marshal(msg)
		items[id] = string(item)
		if !h.NoConfigEntity {
			h.register(store, id)
		}
		if h.DropHelperCreateAnswer {
			return "", hacoretest.NoAnswer, true
		}
		msg["id"] = id
		out, _ := json.Marshal(msg)
		return string(out), "", true
	case "update":
		id, _ := msg[domain+"_id"].(string)
		if _, ok := items[id]; !ok {
			return "", "not_found", true
		}
		delete(msg, "type")
		delete(msg, "id")
		delete(msg, domain+"_id")
		item, _ := json.Marshal(msg)
		items[id] = string(item)
		return items[id], "", true
	case "delete":
		id, _ := msg[domain+"_id"].(string)
		if _, ok := items[id]; !ok {
			return "", "not_found", true
		}
		delete(items, id)
		h.unregister(store, id)
		return "null", "", true
	}
	return "", "", false
}

// helperSlug is the id Core files a helper under: its name in lower case,
// every run of other characters an underscore (util/__init__.py slugify,
// as helpers/collection.py:96-106 @cb180946f06 calls it), for the names
// the tests use.
func helperSlug(name string) string {
	var b strings.Builder
	under := false
	for _, c := range strings.ToLower(name) {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			b.WriteRune(c)
			under = false
			continue
		}
		if !under && b.Len() > 0 {
			b.WriteByte('_')
			under = true
		}
	}
	return strings.TrimSuffix(b.String(), "_")
}

// Kept says a deleted entry of the platform under the key is kept, to be
// restored by a POST under the same key.
func (h *Home) Kept(platform, key string) bool {
	h.Mu.Lock()
	defer h.Mu.Unlock()
	_, ok := h.deleted[deletedKey(platform, key)]
	return ok
}

// NoAnswer is the error code that, in CoreFail, closes the connection
// without answering the command: a command whose answer was lost.
const NoAnswer = hacoretest.NoAnswer

// AppSlug is the slug the stand-in Supervisor gives the App.
const AppSlug = "local_ha_airlock"

// emptyRegistries answer the registries a test does not fill: a Home
// Assistant with no devices, areas, labels or states beside what a test
// gives it.
var emptyRegistries = map[string]string{
	"config/device_registry/list":                  `[]`,
	"config/device_registry/list_composite_splits": `{}`,
	"config/area_registry/list":                    `[]`,
	"config/label_registry/list":                   `[]`,
	"config/floor_registry/list":                   `[]`,
	"get_states":                                   `[]`,
	"config/entity_registry/list":                  `[]`,
	"search/related":                               `{}`,
}

// runningConfig answers script/config and automation/config as Core does,
// {"config": raw_config} of the entity <domain>.<key>, from the store the
// editor writes; an entity the store does not hold is not_found
// (components/script/__init__.py:192-215,
// components/automation/__init__.py:212-233 @7cabde12812). The stand-in's
// running configuration is the one stored: it is not reloaded. Called with
// Mu held.
func (h *Home) runningConfig(commandType string, raw json.RawMessage) (result, errorCode string) {
	var asked struct {
		EntityID string `json:"entity_id"`
	}
	_ = json.Unmarshal(raw, &asked)
	domain, _, _ := strings.Cut(commandType, "/")
	store := h.Scripts
	if domain == "automation" {
		store = h.Automations
	}
	key, ok := strings.CutPrefix(asked.EntityID, domain+".")
	config, held := store[key]
	if !ok || !held {
		return "", "not_found"
	}
	return `{"config":` + config + `}`, ""
}
