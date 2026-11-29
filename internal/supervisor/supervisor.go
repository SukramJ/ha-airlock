// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package supervisor asks the Home Assistant Supervisor what ha-airlock
// needs to know about its surroundings.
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
	"time"
)

// CoreURL returns Core's base URL as seen from an App container: the given
// host with the scheme and port the Supervisor reports. Neither is assumed.
func CoreURL(ctx context.Context, supervisorURL, token, coreHost string) (string, error) {
	var data struct {
		Port int  `json:"port"`
		SSL  bool `json:"ssl"`
	}
	if err := get(ctx, supervisorURL, token, "/core/info", &data); err != nil {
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
func AppSlug(ctx context.Context, supervisorURL, token string) (string, error) {
	var data struct {
		Slug string `json:"slug"`
	}
	if err := get(ctx, supervisorURL, token, "/addons/self/info", &data); err != nil {
		return "", fmt.Errorf("supervisor app info: %w", err)
	}
	if data.Slug == "" {
		return "", errors.New("supervisor app info: the answer carries no slug")
	}
	return data.Slug, nil
}

// get asks the Supervisor and decodes the data of an answer whose result
// is ok.
func get(ctx context.Context, supervisorURL, token, path string, data any) error { //nolint:revive // the answer's data object: any is the encoding/json contract
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, supervisorURL+path, http.NoBody)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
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
