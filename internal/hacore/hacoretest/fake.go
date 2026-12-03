// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package hacoretest provides a stand-in for Home Assistant Core's
// WebSocket API for the tests of packages that use hacore.
package hacoretest

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// Responder answers one command. raw is the whole command message. It
// returns the JSON result, or an error code to make the command fail.
type Responder func(commandType string, raw json.RawMessage) (result, errorCode string)

// NoAnswer is the error code a Responder returns to close the connection
// without answering the command: a command whose answer was lost.
const NoAnswer = "\x00no answer"

// Handler returns a WebSocket endpoint that performs Core's auth handshake,
// accepting token only, and then answers each command with the canned JSON
// result stored under its type. A command without a canned result gets
// Core's unknown_command error.
func Handler(token string, results map[string]string) http.Handler {
	return HandlerFunc(token, func(commandType string, _ json.RawMessage) (string, string) {
		if result, ok := results[commandType]; ok {
			return result, ""
		}
		return "", "unknown_command"
	})
}

// HandlerFunc is Handler with the answers computed by respond.
func HandlerFunc(token string, respond Responder) http.Handler {
	return HandlerEvents(token, respond, nil)
}

// HandlerEvents is HandlerFunc whose connections also subscribe to events:
// subscribe_events is answered by events, which pushes what is fired to
// every subscription of the event's type. Without events, subscribe_events
// is a command like any other, answered by respond.
func HandlerEvents(token string, respond Responder, events *Events) http.Handler {
	upgrader := websocket.Upgrader{}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		c := &conn{ws: ws}
		defer func() {
			if events != nil {
				events.forget(c)
			}
			_ = ws.Close()
		}()
		serve(c, token, respond, events)
	})
}

// conn is one connection of the stand-in. Its writes are serialised: an
// event is pushed while a command is answered.
type conn struct {
	mu sync.Mutex
	ws *websocket.Conn
}

func (c *conn) write(v any) error { //nolint:revive // any message of the protocol
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ws.WriteJSON(v)
}

// Events are the events the stand-in pushes to the subscriptions its
// connections hold, as Core's subscribe_events does
// (components/websocket_api/commands.py:194-232,
// components/websocket_api/messages.py:125-155 @cb180946f06).
type Events struct {
	mu   sync.Mutex
	subs []subscription
}

type subscription struct {
	conn      *conn
	id        uint64
	eventType string
}

// NewEvents returns events without a subscription.
func NewEvents() *Events { return &Events{} }

// Fire pushes an event of the type, with data as its JSON data, to every
// subscription of the type.
func (e *Events) Fire(eventType, data string) {
	e.mu.Lock()
	subs := append([]subscription{}, e.subs...)
	e.mu.Unlock()
	for _, s := range subs {
		if s.eventType != eventType {
			continue
		}
		_ = s.conn.write(map[string]any{
			"id": s.id, "type": "event",
			"event": map[string]any{"event_type": eventType, "data": json.RawMessage(data), "origin": "LOCAL"},
		})
	}
}

// Drop closes every connection that holds a subscription, as a restart of
// Core or a lost network would.
func (e *Events) Drop() {
	e.mu.Lock()
	subs := e.subs
	e.subs = nil
	e.mu.Unlock()
	for _, s := range subs {
		_ = s.conn.ws.Close()
	}
}

// Subscribed counts the subscriptions to the event type.
func (e *Events) Subscribed(eventType string) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	n := 0
	for _, s := range e.subs {
		if s.eventType == eventType {
			n++
		}
	}
	return n
}

func (e *Events) add(s subscription) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.subs = append(e.subs, s)
}

func (e *Events) forget(c *conn) {
	e.mu.Lock()
	defer e.mu.Unlock()
	kept := e.subs[:0]
	for _, s := range e.subs {
		if s.conn != c {
			kept = append(kept, s)
		}
	}
	e.subs = kept
}

func serve(c *conn, token string, respond Responder, events *Events) {
	ws := c.ws
	if err := c.write(map[string]string{"type": "auth_required", "ha_version": "test"}); err != nil {
		return
	}
	var auth struct {
		Type        string `json:"type"`
		AccessToken string `json:"access_token"`
	}
	if err := ws.ReadJSON(&auth); err != nil {
		return
	}
	if auth.Type != "auth" || auth.AccessToken != token {
		_ = ws.WriteJSON(map[string]string{"type": "auth_invalid", "message": "Invalid access token or password"})
		return
	}
	if err := ws.WriteJSON(map[string]string{"type": "auth_ok", "ha_version": "test"}); err != nil {
		return
	}
	for {
		_, raw, err := ws.ReadMessage()
		if err != nil {
			return
		}
		var cmd struct {
			ID        uint64 `json:"id"`
			Type      string `json:"type"`
			EventType string `json:"event_type"`
		}
		if err := json.Unmarshal(raw, &cmd); err != nil {
			return
		}
		if cmd.Type == "ping" {
			// Core answers ping with pong (components/websocket_api/commands.py:824-829).
			if err := c.write(map[string]any{"id": cmd.ID, "type": "pong"}); err != nil {
				return
			}
			continue
		}
		reply := answer{ID: cmd.ID, Type: "result"}
		var result, code string
		if cmd.Type == "subscribe_events" && events != nil {
			// What a subscription is refused for is still respond's to say.
			if _, code = respond(cmd.Type, raw); code == "unknown_command" {
				code = ""
			}
			result = "null"
		} else {
			result, code = respond(cmd.Type, raw)
		}
		if code == NoAnswer {
			return
		}
		if code == "" {
			reply.Success = true
			reply.Result = json.RawMessage(result)
		} else {
			reply.Error = &answerError{Code: code, Message: code}
		}
		// The subscription holds before its result is sent, as in Core
		// (components/websocket_api/commands.py:228-232).
		if reply.Success && cmd.Type == "subscribe_events" && events != nil {
			events.add(subscription{conn: c, id: cmd.ID, eventType: cmd.EventType})
		}
		if err := c.write(reply); err != nil {
			return
		}
	}
}

// answer is Core's reply to a command.
type answer struct {
	ID      uint64          `json:"id"`
	Type    string          `json:"type"`
	Success bool            `json:"success"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *answerError    `json:"error,omitempty"`
}

type answerError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
