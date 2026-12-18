// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hacore_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/SukramJ/ha-airlock/internal/hacore"
)

func event(ws *websocket.Conn, id uint64, eventType, data string) {
	_ = ws.WriteMessage(websocket.TextMessage, []byte(`{"id":`+jsonNumber(id)+`,"type":"event","event":{"event_type":"`+
		eventType+`","data":`+data+`,"origin":"LOCAL"}}`))
}

func failed(ws *websocket.Conn, id uint64, code string) {
	_ = ws.WriteMessage(websocket.TextMessage,
		[]byte(`{"id":`+jsonNumber(id)+`,"type":"result","success":false,"error":{"code":"`+code+`","message":"refused"}}`))
}

// collected gathers the events Listen hands on.
type collected struct {
	mu     sync.Mutex
	events []hacore.Event
	got    chan struct{}
}

func newCollected() *collected { return &collected{got: make(chan struct{}, 16)} }

func (c *collected) on(e hacore.Event) {
	c.mu.Lock()
	c.events = append(c.events, e)
	c.mu.Unlock()
	c.got <- struct{}{}
}

func (c *collected) seen() []hacore.Event {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.events)
}

// Of an event's data only the action and the entity ids leave, and only
// where they are strings; the rest of the payload, a rename's changes
// among it, does not.
func TestListenHandsOnTheTypeActionAndEntityIDsOfEveryEventOfItsSubscriptions(t *testing.T) {
	t.Parallel()
	f := newFakeCore(t, func(ws *websocket.Conn, cmd command) bool {
		switch cmd.Type {
		case "subscribe_events":
			result(ws, cmd.ID, `null`)
			if cmd.EventType == "area_registry_updated" {
				// Events of each subscription, with a payload Listen must
				// not hand on whole.
				event(ws, 1, "entity_registry_updated", `{"action":"update","entity_id":"light.b","old_entity_id":"light.a","changes":{"area_id":null}}`)
				event(ws, 1, "entity_registry_updated", `{"action":"remove","entity_id":["light.c"]}`)
				event(ws, cmd.ID, "area_registry_updated", `{"action":"update","area_id":"kitchen"}`)
			}
		case "ping":
			_ = ws.WriteJSON(map[string]any{"id": cmd.ID, "type": "pong"})
		}
		return true
	})
	conn, err := dial(t, f, goodToken)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	c := newCollected()
	done := make(chan error, 1)
	go func() {
		done <- conn.Listen(ctx, []string{"entity_registry_updated", "area_registry_updated"}, time.Second, func() {}, c.on)
	}()
	for range 3 {
		select {
		case <-c.got:
		case err := <-done:
			t.Fatalf("Listen returned before the events: %v", err)
		case <-time.After(5 * time.Second):
			t.Fatalf("events handed on: %v", c.seen())
		}
	}
	want := []hacore.Event{
		{Type: "entity_registry_updated", Action: "update", EntityID: "light.b", OldEntityID: "light.a"},
		{Type: "entity_registry_updated"},
		{Type: "area_registry_updated", Action: "update"},
	}
	if got := c.seen(); !slices.Equal(got, want) {
		t.Fatalf("handed on %v", got)
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Listen after ctx ended = %v, want context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Listen did not end with ctx")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	var subscribed []string
	for _, cmd := range f.seen {
		if cmd.Type == "subscribe_events" {
			subscribed = append(subscribed, cmd.EventType)
		}
	}
	if !slices.Equal(subscribed, []string{"entity_registry_updated", "area_registry_updated"}) {
		t.Fatalf("subscribed to %v", subscribed)
	}
}

func TestListenRefusesASubscriptionCoreRefused(t *testing.T) {
	t.Parallel()
	f := newFakeCore(t, func(ws *websocket.Conn, cmd command) bool {
		if cmd.Type == "subscribe_events" && cmd.EventType == "device_registry_updated" {
			failed(ws, cmd.ID, "unauthorized")
			return true
		}
		result(ws, cmd.ID, `null`)
		return true
	})
	conn, err := dial(t, f, goodToken)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = conn.Listen(ctx, []string{"entity_registry_updated", "device_registry_updated"}, time.Second, func() {}, func(hacore.Event) {})
	var cmdErr *hacore.CommandError
	if !errors.As(err, &cmdErr) || cmdErr.Code != "unauthorized" {
		t.Fatalf("Listen = %v, want the refused subscription's error", err)
	}
}

func TestListenGivesUpAConnectionThatFallsSilent(t *testing.T) {
	t.Parallel()
	f := newFakeCore(t, func(ws *websocket.Conn, cmd command) bool {
		if cmd.Type == "subscribe_events" {
			result(ws, cmd.ID, `null`)
		}
		// A ping goes unanswered.
		return true
	})
	conn, err := dial(t, f, goodToken)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	start := time.Now()
	err = conn.Listen(ctx, []string{"entity_registry_updated"}, 100*time.Millisecond, func() {}, func(hacore.Event) {})
	if !errors.Is(err, hacore.ErrSilent) {
		t.Fatalf("Listen = %v, want ErrSilent", err)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Fatalf("Listen gave up after %v", took)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !slices.ContainsFunc(f.seen, func(c command) bool { return c.Type == "ping" }) {
		t.Fatalf("no ping was sent: %+v", f.seen)
	}
}

func TestListenStaysOnAConnectionThatAnswersItsPings(t *testing.T) {
	t.Parallel()
	f := newFakeCore(t, func(ws *websocket.Conn, cmd command) bool {
		switch cmd.Type {
		case "subscribe_events":
			result(ws, cmd.ID, `null`)
		case "ping":
			_ = ws.WriteJSON(map[string]any{"id": cmd.ID, "type": "pong"})
		}
		return true
	})
	conn, err := dial(t, f, goodToken)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	// Ten intervals: a connection held only by its pongs.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	err = conn.Listen(ctx, []string{"entity_registry_updated"}, 100*time.Millisecond, func() {}, func(hacore.Event) {})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Listen = %v, want it to last until ctx ended", err)
	}
}
