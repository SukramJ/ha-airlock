// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hacore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

// KeySegment is the segment of a declared REST path that stands for one
// key.
const KeySegment = "{key}"

// restTimeout bounds one REST request; a deadline of the context that comes
// earlier ends it first.
const restTimeout = 30 * time.Second

// messageLimit bounds the message of an error answer that is kept.
const messageLimit = 512

// StatusError is an answer of Core's REST API with a status other than
// 200. Message is Core's own "message" field, cut to a bound: it is data
// from Home Assistant, not a credential, and says why a body was refused.
type StatusError struct {
	Method, Path string
	Status       int
	Message      string
}

func (e *StatusError) Error() string {
	s := fmt.Sprintf("home assistant answered %s %s with status %d", e.Method, e.Path, e.Status)
	if e.Message != "" {
		s += ": " + e.Message
	}
	return s
}

// ExpandPath sets key, escaped as one path segment, into the KeySegment of
// a declared path. Escaped, a key cannot add a segment, a query or a
// fragment.
func ExpandPath(path, key string) string {
	return strings.Replace(path, KeySegment, url.PathEscape(key), 1)
}

// REST is one access to Core's REST API with one bearer token: the same
// access token the WebSocket API takes in its auth message. It follows no
// redirect, so the token goes to Core's address only.
type REST struct {
	baseURL string
	token   string
	client  *http.Client
}

// NewREST returns the access to Core's REST API at baseURL (the scheme and
// host, without "/api").
func NewREST(baseURL, token string) *REST {
	return &REST{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		token:   token,
		client: &http.Client{
			Timeout: restTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// Do sends one request and decodes the answer into out, which may be nil.
// path is a declared path; key is set into its KeySegment (ExpandPath).
// body, if not nil, is sent as JSON.
//
// An error marked ErrNotSent is one of a request that never reached Core:
// a body that does not encode, a request that cannot be built, or a
// transport error before the request's headers were written, before
// which Core has nothing to act on. Any other error leaves open whether
// Core acted on it.
func (r *REST) Do(ctx context.Context, method, path, key string, body, out any) error { //nolint:revive // body and out are endpoint-specific JSON: any is the encoding/json contract
	target := ExpandPath(path, key)
	var payload io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode %s %s: %w: %w", method, path, ErrNotSent, err)
		}
		payload = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, r.baseURL+target, payload)
	if err != nil {
		return fmt.Errorf("build %s %s: %w: %w", method, path, ErrNotSent, err)
	}
	// Set by the transport, on its own goroutine, once the headers are
	// written; read after client.Do has returned.
	var wrote atomic.Bool
	req = req.WithContext(httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		WroteHeaders: func() { wrote.Store(true) },
	}))
	req.Header.Set("Authorization", "Bearer "+r.token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := r.client.Do(req)
	if err != nil {
		// The error of a request names its URL; report the cause only.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		if !wrote.Load() {
			return fmt.Errorf("%s %s: %w: %w", method, target, ErrNotSent, ctxErr(ctx, err))
		}
		return fmt.Errorf("%s %s: %w", method, target, ctxErr(ctx, err))
	}
	defer func() { _ = resp.Body.Close() }()
	answer, err := io.ReadAll(io.LimitReader(resp.Body, readLimit))
	if err != nil {
		return fmt.Errorf("read answer to %s %s: %w", method, target, ctxErr(ctx, err))
	}
	if resp.StatusCode != http.StatusOK {
		statusErr := &StatusError{Method: method, Path: target, Status: resp.StatusCode}
		var refused struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(answer, &refused) == nil {
			statusErr.Message = cut(refused.Message, messageLimit)
		}
		return statusErr
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(answer, out); err != nil {
		return fmt.Errorf("decode answer to %s %s: %w", method, target, err)
	}
	return nil
}

// cut shortens s to at most n bytes, at a rune boundary.
func cut(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}
