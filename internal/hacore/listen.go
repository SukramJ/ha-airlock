// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hacore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// ErrSilent reports that Core sent nothing, not even the answer to a ping,
// within the time a listening connection waits.
var ErrSilent = errors.New("home assistant sent nothing within the time a listening connection waits")

// Listen subscribes to each of the event types, calls subscribed once every
// subscription holds, and then hands the type of every event that arrives
// to on, until ctx ends or the connection fails.
// It always returns an error: ctx's when ctx ended, else what broke the
// connection.
//
// An event is handed on by its type alone. Its payload never leaves this
// method, so no consumer can decide from what an event claims; a consumer
// that must know what changed reads it (ADR 0007, step 7).
//
// Each subscription's result is awaited and checked before the next is
// sent: a type Core refuses is an error, never a subscription that only
// looks open (components/websocket_api/commands.py:194-232 @cb180946f06).
// Once subscribed, a ping is sent every interval, and a connection that
// receives nothing for two intervals is given up: Core answers ping with
// pong (components/websocket_api/commands.py:824-829).
//
// A listening connection takes no further Call: Listen owns its reads.
func (c *Conn) Listen(ctx context.Context, eventTypes []string, interval time.Duration, subscribed func(), on func(eventType string)) error {
	if interval <= 0 {
		return errors.New("listen: the ping interval must be positive")
	}
	c.mu.Lock()
	stop := context.AfterFunc(ctx, func() { _ = c.ws.Close() })
	defer stop()
	// Subscribing is bounded as one exchange is: by ctx's deadline and,
	// without one, by the silence a listening connection tolerates.
	err := c.subscribe(ctx, eventTypes, 2*interval, on)
	c.mu.Unlock()
	if err != nil {
		return err
	}
	subscribed()

	pings := make(chan error, 1)
	done := make(chan struct{})
	defer close(done)
	go func() {
		// The pinger ends when Listen returns, or after a write fails.
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				if err := c.ping(2 * interval); err != nil {
					pings <- err
					return
				}
			}
		}
	}()
	for {
		_ = c.ws.SetReadDeadline(time.Now().Add(2 * interval))
		var msg serverMessage
		if err := c.ws.ReadJSON(&msg); err != nil {
			select {
			case perr := <-pings:
				return fmt.Errorf("ping home assistant: %w", ctxErr(ctx, perr))
			default:
			}
			if ctx.Err() == nil && isTimeout(err) {
				return ErrSilent
			}
			return fmt.Errorf("listen to home assistant: %w", ctxErr(ctx, err))
		}
		if msg.Type == "event" {
			if t, ok := eventType(msg.Event); ok {
				on(t)
			}
		}
	}
}

// subscribe sends subscribe_events for each type and waits for its result.
// Events that arrive before the last result are handed on. The caller
// holds c.mu.
func (c *Conn) subscribe(ctx context.Context, eventTypes []string, wait time.Duration, on func(string)) error {
	if len(eventTypes) == 0 {
		return errors.New("listen: no event type to subscribe to")
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(wait)
	}
	_ = c.ws.SetReadDeadline(deadline)
	_ = c.ws.SetWriteDeadline(deadline)
	defer func() { _ = c.ws.SetWriteDeadline(time.Time{}) }()
	for _, t := range eventTypes {
		c.lastID++
		id := c.lastID
		if err := c.ws.WriteJSON(map[string]any{"id": id, "type": "subscribe_events", "event_type": t}); err != nil {
			return fmt.Errorf("subscribe to %s: %w", t, ctxErr(ctx, err))
		}
		for {
			var msg serverMessage
			if err := c.ws.ReadJSON(&msg); err != nil {
				return fmt.Errorf("subscribe to %s: %w", t, ctxErr(ctx, err))
			}
			if msg.Type == "event" {
				if et, ok := eventType(msg.Event); ok {
					on(et)
				}
				continue
			}
			if msg.Type != "result" || msg.ID != id {
				continue
			}
			if !msg.Success {
				cmdErr := &CommandError{Code: "unknown", Message: "no error given"}
				if msg.Error != nil {
					cmdErr.Code, cmdErr.Message = msg.Error.Code, msg.Error.Message
				}
				return fmt.Errorf("subscribe to %s: %w", t, cmdErr)
			}
			break
		}
	}
	return nil
}

// ping sends Core's ping command. Its answer, pong, is read by Listen's
// loop like any message: that it arrives is what keeps the connection.
func (c *Conn) ping(wait time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastID++
	_ = c.ws.SetWriteDeadline(time.Now().Add(wait))
	defer func() { _ = c.ws.SetWriteDeadline(time.Time{}) }()
	return c.ws.WriteJSON(map[string]any{"id": c.lastID, "type": "ping"})
}

// eventType reads the type of an event message's event
// (components/websocket_api/messages.py:125-155 @cb180946f06). Nothing
// else of the event is read.
func eventType(raw json.RawMessage) (string, bool) {
	var e struct {
		EventType string `json:"event_type"`
	}
	if json.Unmarshal(raw, &e) != nil || e.EventType == "" {
		return "", false
	}
	return e.EventType, true
}

// isTimeout reports whether err is a read deadline that passed.
func isTimeout(err error) bool {
	var timeout interface{ Timeout() bool }
	return errors.As(err, &timeout) && timeout.Timeout()
}
