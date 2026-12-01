// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hacore_test

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/hacore"
)

// TestLiveCurrentUser runs the client against a real Home Assistant. It only
// reads. It is skipped unless HA_AIRLOCK_LIVE_URL names the WebSocket URL
// (ws://host:port/api/websocket) and HA_AIRLOCK_LIVE_TOKEN_FILE a file
// holding a token.
func TestLiveCurrentUser(t *testing.T) {
	url, tokenFile := os.Getenv("HA_AIRLOCK_LIVE_URL"), os.Getenv("HA_AIRLOCK_LIVE_TOKEN_FILE")
	if url == "" || tokenFile == "" {
		t.Skip("HA_AIRLOCK_LIVE_URL and HA_AIRLOCK_LIVE_TOKEN_FILE are not set")
	}
	token, err := os.ReadFile(tokenFile) //nolint:gosec // the path is the developer's own setting
	if err != nil {
		t.Fatalf("read token file: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	conn, err := hacore.Dial(ctx, url, strings.TrimSpace(string(token)))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer func() { _ = conn.Close() }()

	var user struct {
		Name    string `json:"name"`
		IsAdmin bool   `json:"is_admin"`
	}
	if err := conn.Call(ctx, "auth/current_user", nil, &user); err != nil {
		t.Fatalf("auth/current_user: %v", err)
	}
	if user.Name == "" {
		t.Fatal("Core returned a user without a name")
	}
	t.Logf("connected as %q, admin %t", user.Name, user.IsAdmin)

	// A second command on the same connection, with a large answer.
	var states []struct {
		EntityID string `json:"entity_id"`
	}
	if err := conn.Call(ctx, "get_states", nil, &states); err != nil {
		t.Fatalf("get_states: %v", err)
	}
	t.Logf("get_states returned %d states", len(states))

	// Core's own error path: a command that does not exist.
	if err := conn.Call(ctx, "ha_airlock/no_such_command", nil, nil); err == nil {
		t.Fatal("an unknown command was answered with success")
	} else {
		t.Logf("unknown command: %v", err)
	}
}

// TestLiveRESTReadsWithTheSameToken runs the REST client against a real
// Home Assistant, with the variables of TestLiveCurrentUser. It only reads:
// Core's API root, which answers only an accepted token, and the
// configuration of a scene that does not exist, which Core answers 404.
func TestLiveRESTReadsWithTheSameToken(t *testing.T) {
	url, tokenFile := os.Getenv("HA_AIRLOCK_LIVE_URL"), os.Getenv("HA_AIRLOCK_LIVE_TOKEN_FILE")
	if url == "" || tokenFile == "" {
		t.Skip("HA_AIRLOCK_LIVE_URL and HA_AIRLOCK_LIVE_TOKEN_FILE are not set")
	}
	token, err := os.ReadFile(tokenFile) //nolint:gosec // the path is the developer's own setting
	if err != nil {
		t.Fatalf("read token file: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	base := "http" + strings.TrimSuffix(strings.TrimPrefix(url, "ws"), "/api/websocket")

	var root struct {
		Message string `json:"message"`
	}
	if err := hacore.NewREST(base, strings.TrimSpace(string(token))).Do(ctx, http.MethodGet, "/api/", "", nil, &root); err != nil {
		t.Fatalf("GET /api/: %v", err)
	}
	t.Logf("GET /api/: %q", root.Message)

	// The negative control of the line above: a token Core does not
	// accept is answered 401.
	var status *hacore.StatusError
	err = hacore.NewREST(base, "not-a-token").Do(ctx, http.MethodGet, "/api/", "", nil, nil)
	if !errors.As(err, &status) || status.Status != http.StatusUnauthorized {
		t.Fatalf("GET /api/ with a wrong token: %v", err)
	}

	err = hacore.NewREST(base, strings.TrimSpace(string(token))).Do(ctx, http.MethodGet, "/api/config/scene/config/{key}", "ha_airlock_no_such_scene", nil, nil)
	if !errors.As(err, &status) || status.Status != http.StatusNotFound {
		t.Fatalf("GET of a scene that does not exist: %v", err)
	}
	t.Logf("GET of a scene that does not exist: %v", err)
}
