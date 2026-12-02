// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package provisiontest provides a stand-in for the Home Assistant that
// provisioning talks to, for the tests of provisioning and of its wiring.
package provisiontest

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/hacore/hacoretest"
)

// OpenedNotice is the id of the notification that says a change in Home
// Assistant opened an entity. A call that creates or dismisses it is
// recorded in Services with the id after a space, so that it is told
// apart from the approval's notification.
const OpenedNotice = "ha_airlock_opened"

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

	Mu            sync.Mutex
	ExistingUsers []string // usernames present before provisioning
	Passwords     map[string]string
	Created       []string
	Deleted       []string
	ProxyCommands []string
	// Services are the service calls Core received, as domain.service; the
	// opened notice's with its id after a space (OpenedNotice).
	Services      []string
	LoginFails    bool
	RefreshStatus int
	// CoreResults are canned results of Core's own WebSocket commands, by
	// command type, as JSON.
	CoreResults map[string]string
	// NoAppSlug makes the Supervisor fail to say the App's slug.
	NoAppSlug bool
	// CoreFail answers each command it names with that error code
	// instead of a result.
	CoreFail map[string]string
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
	// CoreRequests are the REST requests Core received with the access
	// token: the method, a space and the path.
	CoreRequests []string
	// Scenes, when not nil, is the scene store behind
	// /api/config/scene/config/{key}: the stored configuration by key, as
	// JSON. GET answers it or 404, POST replaces the scene whole with the
	// body and the key as its id, as Core does
	// (components/config/scene.py:67-89 @78677c03648), DELETE removes it.
	// A new scene's entity scene.<key> is added to the canned answer of
	// config/entity_registry/list, a removed one taken out.
	Scenes map[string]string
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
	// as Core answers a configuration that does not validate, and stores
	// nothing.
	RefuseConfigPost bool
	// NoConfigEntity stores what a POST to a configuration store carries,
	// but adds no entity: a Home Assistant that does not load the file.
	NoConfigEntity bool
	// DropConfigPostAnswer stores what a POST to a configuration store
	// carries and closes the connection without an answer: a write whose
	// answer was lost.
	DropConfigPostAnswer bool
	// FailConfigReads answers this many GETs of a configuration store,
	// after the next POST to one, with 500.
	FailConfigReads int
	// failingReads counts down FailConfigReads once a POST has run.
	failingReads int
	// FailConfigGets answers every GET of a configuration store 500.
	FailConfigGets bool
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
	return h
}

func (h *Home) proxyCommand(commandType string, raw json.RawMessage) (result, errorCode string) {
	h.Mu.Lock()
	defer h.Mu.Unlock()
	h.ProxyCommands = append(h.ProxyCommands, commandType)
	var cmd struct {
		UserID   string `json:"user_id"`
		Username string `json:"username"`
		Password string `json:"password"`
		Name     string `json:"name"`
	}
	_ = json.Unmarshal(raw, &cmd)
	switch commandType {
	case "config/auth/list":
		users := make([]map[string]string, 0, 1+len(h.ExistingUsers))
		users = append(users, map[string]string{"username": "someone-else"})
		for _, name := range h.ExistingUsers {
			users = append(users, map[string]string{"username": name})
		}
		out, _ := json.Marshal(users)
		return string(out), ""
	case "config/auth/create":
		h.Created = append(h.Created, cmd.Name)
		return `{"user":{"id":"` + NewUserID + `"}}`, ""
	case "config/auth_provider/homeassistant/create":
		h.Passwords[cmd.Username] = cmd.Password
		return `null`, ""
	case "config/auth/delete":
		h.Deleted = append(h.Deleted, cmd.UserID)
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
		if canned, ok := h.CoreResults[commandType]; ok {
			for then, result := range h.CoreThen[commandType] {
				h.CoreResults[then] = result
			}
			return canned, ""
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
	if id := cmd.ServiceData.NotificationID; id == OpenedNotice {
		called += " " + id
	}
	h.Mu.Lock()
	h.Services = append(h.Services, called)
	h.Mu.Unlock()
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
	h.CoreRequests = append(h.CoreRequests, request)
	canned, ok := h.CoreREST[request]
	h.Mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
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
	notFound := func() {
		w.WriteHeader(http.StatusNotFound)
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
			notFound()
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
		h.failingReads = h.FailConfigReads
		if !exists && !h.NoConfigEntity {
			h.register(store, key, true)
		}
		if h.DropConfigPostAnswer {
			if conn, _, err := http.NewResponseController(w).Hijack(); err == nil {
				_ = conn.Close()
			}
			return
		}
		_, _ = io.WriteString(w, `{"result":"ok"}`)
	case http.MethodDelete:
		if !exists {
			notFound()
			return
		}
		delete(items, key)
		h.register(store, key, false)
		_, _ = io.WriteString(w, `{"result":"ok"}`)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// register adds the entity of the store's object under the key to the
// canned entity registry list, or takes it out. Called with Mu held.
func (h *Home) register(store *configStore, key string, add bool) {
	if h.CoreResults == nil {
		h.CoreResults = map[string]string{}
	}
	var entries []map[string]any
	if list, ok := h.CoreResults["config/entity_registry/list"]; ok {
		_ = json.Unmarshal([]byte(list), &entries)
	}
	kept := entries[:0]
	for _, e := range entries {
		if e["platform"] == store.platform && e["unique_id"] == key {
			continue
		}
		kept = append(kept, e)
	}
	if add {
		kept = append(kept, map[string]any{
			"entity_id": store.domain + "." + key, "platform": store.platform, "unique_id": key, "name": nil, "original_name": key,
			"labels": []string{},
		})
	}
	list, _ := json.Marshal(kept)
	h.CoreResults["config/entity_registry/list"] = string(list)
}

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
}

// ProxyURL is the WebSocket URL of the stand-in's proxy to Core.
func (h *Home) ProxyURL() string {
	return "ws" + strings.TrimPrefix(h.Supervisor.URL, "http") + "/core/websocket"
}
