// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package supervisor asks the Home Assistant Supervisor what ha-airlock
// needs to know about its surroundings, and says how the Supervisor's API
// is reached.
package supervisor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// API is the way to the Supervisor's API from inside the App's container.
//
// The Supervisor listens for each App on a Unix socket it mounts into the
// container and names in SUPERVISOR_SOCKET, unless the App's slug is too
// long for a socket path (supervisor@0097bc7 supervisor/docker/app.py:242-245,
// :478-486). A request on the socket is identified by the socket, and no
// token is read (supervisor/api/middleware/security.py:349-360); the TCP
// API with the App's token is deprecated, "support … will be removed"
// (:386-387, :416-435). So the socket is used whenever it is named, and
// TCP with the token only where it is not.
type API struct {
	// URL is the API's base URL without a trailing slash. Over the socket
	// only its path counts.
	URL string
	// Token is the App's Supervisor token, sent over TCP only.
	Token string
	// Socket is the path of the Supervisor's Unix socket; empty is TCP.
	Socket string
}

// FromEnvironment is the API as the Supervisor describes it to the App's
// container: the token in SUPERVISOR_TOKEN, the socket in
// SUPERVISOR_SOCKET.
func FromEnvironment(getenv func(string) string) API {
	return API{URL: "http://supervisor", Token: getenv("SUPERVISOR_TOKEN"), Socket: getenv("SUPERVISOR_SOCKET")}
}

// Reachable reports whether the container was given a way to the API: a
// socket or a token.
func (a API) Reachable() bool { return a.Socket != "" || a.Token != "" }

// Way names the way the API is reached, for a log line.
func (a API) Way() string {
	if a.Socket != "" {
		return "socket"
	}
	return "tcp"
}

// NetDial is the dial for the API's connections: the socket whatever the
// address asked for, or nil, the network's own, over TCP.
func (a API) NetDial() func(ctx context.Context, network, addr string) (net.Conn, error) {
	if a.Socket == "" {
		return nil
	}
	socket := a.Socket
	return func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "unix", socket)
	}
}

// Client returns an HTTP client for the API that gives up after timeout.
// It follows no redirect: every status is the one the API itself gave.
func (a API) Client(timeout time.Duration) *http.Client {
	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	if dial := a.NetDial(); dial != nil {
		client.Transport = &http.Transport{DialContext: dial, DisableKeepAlives: true}
	}
	return client
}

// Authorize sets the token on a request over TCP. Over the socket the
// token is not sent: the socket is the identity.
func (a API) Authorize(req *http.Request) {
	if a.Socket == "" && a.Token != "" {
		req.Header.Set("Authorization", "Bearer "+a.Token)
	}
}

// WebSocketURL is the WebSocket URL of a path of the API: the same host
// under the ws scheme.
func (a API) WebSocketURL(path string) string {
	return "ws" + strings.TrimPrefix(a.URL, "http") + path
}

// CoreURL returns Core's base URL as seen from an App container: the given
// host with the scheme and port the Supervisor reports. Neither is assumed.
func CoreURL(ctx context.Context, api API, coreHost string) (string, error) {
	var data struct {
		Port int  `json:"port"`
		SSL  bool `json:"ssl"`
	}
	if err := get(ctx, api, "/core/info", &data); err != nil {
		return "", fmt.Errorf("supervisor core info: %w", err)
	}
	if data.Port == 0 {
		return "", errors.New("supervisor core info: the answer carries no port")
	}
	scheme := "http"
	if data.SSL {
		scheme = "https"
	}
	return scheme + "://" + net.JoinHostPort(coreHost, strconv.Itoa(data.Port)), nil
}

// AppSlug returns the slug of the App ha-airlock runs as. The Supervisor
// resolves "self" to the calling App (supervisor/api/apps.py:172-176
// @9fd4135) and answers its slug (:245): the repository's hash and the
// App's own slug (store/data.py:243), so it differs with the source the
// App was installed from and is read, never assumed. Core names the App's
// device by it (components/hassio/entity.py:100-102 @78677c03648).
func AppSlug(ctx context.Context, api API) (string, error) {
	var data struct {
		Slug string `json:"slug"`
	}
	if err := get(ctx, api, "/addons/self/info", &data); err != nil {
		return "", fmt.Errorf("supervisor app info: %w", err)
	}
	if data.Slug == "" {
		return "", errors.New("supervisor app info: the answer carries no slug")
	}
	return data.Slug, nil
}

// get asks the Supervisor and decodes the data of an answer whose result
// is ok.
func get(ctx context.Context, api API, path string, data any) error { //nolint:revive // the answer's data object: any is the encoding/json contract
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api.URL+path, http.NoBody)
	if err != nil {
		return err
	}
	api.Authorize(req)
	resp, err := api.Client(15 * time.Second).Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	var answer struct {
		Result string          `json:"result"`
		Data   json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return err
	}
	if answer.Result != "ok" {
		return errors.New("the answer carries no result ok")
	}
	return json.Unmarshal(answer.Data, data)
}
