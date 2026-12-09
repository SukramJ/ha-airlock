// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package provision

import (
	"context"
	"fmt"
	"time"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/hacore"
)

// Core is ha-airlock's access to Home Assistant Core as its own user: the
// connection every tool works through.
//
// Each call obtains a fresh access token and its own connection. That costs
// a round trip per call and keeps no state that could go stale.
type Core struct {
	auth *coreAuth
	cred Credential
}

// NewCore returns the access to Core at coreURL for the given credential.
func NewCore(coreURL string, cred Credential) *Core {
	return &Core{auth: newCoreAuth(coreURL), cred: cred}
}

// Call sends one WebSocket command to Core and decodes its result into out.
func (c *Core) Call(ctx context.Context, command string, params, out any) error { //nolint:revive // command-specific JSON: any is the encoding/json contract
	token, err := c.auth.accessToken(ctx, c.cred)
	if err != nil {
		return fmt.Errorf("%w: %w", hacore.ErrNotSent, err)
	}
	conn, err := hacore.Dial(ctx, c.auth.webSocketURL(), token)
	if err != nil {
		return fmt.Errorf("connect to core: %w: %w", hacore.ErrNotSent, err)
	}
	defer func() { _ = conn.Close() }()
	return conn.Call(ctx, command, params, out)
}

// Listen opens a connection of its own and listens on it for the event
// types, as hacore.Conn.Listen does, until ctx ends or the connection
// fails. A caller that wants to listen again calls it again: the token is
// fresh each time.
func (c *Core) Listen(ctx context.Context, eventTypes []string, interval time.Duration, subscribed func(), on func(eventType string)) error {
	token, err := c.auth.accessToken(ctx, c.cred)
	if err != nil {
		return err
	}
	conn, err := hacore.Dial(ctx, c.auth.webSocketURL(), token)
	if err != nil {
		return fmt.Errorf("connect to core: %w", err)
	}
	defer func() { _ = conn.Close() }()
	return conn.Listen(ctx, eventTypes, interval, subscribed, on)
}

// Do sends one request to Core's REST API and decodes the answer into
// out. path is a declared path whose key segment takes key.
func (c *Core) Do(ctx context.Context, method, path, key string, body, out any) error { //nolint:revive // endpoint-specific JSON: any is the encoding/json contract
	token, err := c.auth.accessToken(ctx, c.cred)
	if err != nil {
		return fmt.Errorf("%w: %w", hacore.ErrNotSent, err)
	}
	return hacore.NewREST(c.auth.baseURL, token).Do(ctx, method, path, key, body, out)
}

// Text reads one text answer of Core's REST API, at most
// catalog.TextLimit bytes of it. path is a declared path whose key segment
// takes key; query is the one query key it sends, or none.
func (c *Core) Text(ctx context.Context, path, key string, query catalog.Query) (catalog.Text, error) {
	token, err := c.auth.accessToken(ctx, c.cred)
	if err != nil {
		return catalog.Text{}, fmt.Errorf("%w: %w", hacore.ErrNotSent, err)
	}
	body, truncated, err := hacore.NewREST(c.auth.baseURL, token).Text(ctx, path, key, query.Key, query.Value, catalog.TextLimit)
	return catalog.Text{Body: body, Truncated: truncated}, err
}
