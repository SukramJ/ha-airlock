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
	"mime"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strconv"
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
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := r.send(ctx, req, method, target)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	answer, err := io.ReadAll(io.LimitReader(resp.Body, readLimit))
	if err != nil {
		return fmt.Errorf("read answer to %s %s: %w", method, target, ctxErr(ctx, err))
	}
	if resp.StatusCode != http.StatusOK {
		return refused(method, target, resp.StatusCode, answer)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(answer, out); err != nil {
		return fmt.Errorf("decode answer to %s %s: %w", method, target, err)
	}
	return nil
}

// Text sends one GET whose answer is text and reads at most limit bytes of
// it. path and key are as for Do; where queryKey is not empty, the query
// is that key with value, and nothing else. truncated says that the answer
// went on beyond what was read. An answer whose Content-Type is not
// text/plain is refused, read no further than an error's message.
// ErrNotSent marks errors as for Do.
func (r *REST) Text(ctx context.Context, path, key, queryKey string, value, limit int) (body string, truncated bool, err error) {
	target := ExpandPath(path, key)
	if queryKey != "" {
		target += "?" + url.Values{queryKey: {strconv.Itoa(value)}}.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.baseURL+target, http.NoBody)
	if err != nil {
		return "", false, fmt.Errorf("build GET %s: %w: %w", path, ErrNotSent, err)
	}
	req.Header.Set("Accept", "text/plain")
	resp, err := r.send(ctx, req, http.MethodGet, target)
	if err != nil {
		return "", false, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		answer, err := io.ReadAll(io.LimitReader(resp.Body, messageLimit*8))
		if err != nil {
			return "", false, fmt.Errorf("read answer to GET %s: %w", target, ctxErr(ctx, err))
		}
		return "", false, refused(http.MethodGet, target, resp.StatusCode, answer)
	}
	if media, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type")); err != nil || media != "text/plain" {
		return "", false, fmt.Errorf("answer to GET %s is %q, not text/plain", target, resp.Header.Get("Content-Type"))
	}
	answer, err := io.ReadAll(io.LimitReader(resp.Body, int64(limit)+1))
	if err != nil {
		return "", false, fmt.Errorf("read answer to GET %s: %w", target, ctxErr(ctx, err))
	}
	if len(answer) > limit {
		return string(answer[:limit]), true, nil
	}
	return string(answer), false, nil
}

// send sends req with the token. A transport error before the request's
// headers were written is marked ErrNotSent.
func (r *REST) send(ctx context.Context, req *http.Request, method, target string) (*http.Response, error) {
	// Set by the transport, on its own goroutine, once the headers are
	// written; read after client.Do has returned.
	var wrote atomic.Bool
	req = req.WithContext(httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		WroteHeaders: func() { wrote.Store(true) },
	}))
	req.Header.Set("Authorization", "Bearer "+r.token)
	resp, err := r.client.Do(req)
	if err != nil {
		// The error of a request names its URL; report the cause only.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		if !wrote.Load() {
			return nil, fmt.Errorf("%s %s: %w: %w", method, target, ErrNotSent, ctxErr(ctx, err))
		}
		return nil, fmt.Errorf("%s %s: %w", method, target, ctxErr(ctx, err))
	}
	return resp, nil
}

// refused is the StatusError of an answer with a status other than 200,
// with Core's own message where the answer carries one.
func refused(method, target string, status int, answer []byte) *StatusError {
	statusErr := &StatusError{Method: method, Path: target, Status: status}
	var message struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(answer, &message) == nil {
		statusErr.Message = cut(message.Message, messageLimit)
	}
	return statusErr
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
