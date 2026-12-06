// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hacore_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/SukramJ/ha-airlock/internal/hacore"
)

// heldREST accepts every request and answers none until the request ends.
func heldREST(t *testing.T) *httptest.Server {
	t.Helper()
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(func() { close(release); server.Close() })
	return server
}

// A REST request that never left is marked so, and one whose answer was
// only held back is not: Core may have acted on it.
func TestARESTRequestThatNeverLeftIsMarkedNotSent(t *testing.T) {
	t.Parallel()

	t.Run("refused port", func(t *testing.T) {
		t.Parallel()
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("listen: %v", err)
		}
		addr := ln.Addr().String()
		_ = ln.Close()
		err = hacore.NewREST("http://"+addr, "tok").Do(context.Background(), http.MethodPost, "/api/services/x/y", "", map[string]string{"a": "b"}, nil)
		if err == nil || !errors.Is(err, hacore.ErrNotSent) {
			t.Fatalf("refused port: err = %v, want ErrNotSent", err)
		}
	})

	t.Run("answer held", func(t *testing.T) {
		t.Parallel()
		server := heldREST(t)
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()
		err := hacore.NewREST(server.URL, "tok").Do(ctx, http.MethodPost, "/api/services/x/y", "", map[string]string{"a": "b"}, nil)
		if err == nil || errors.Is(err, hacore.ErrNotSent) {
			t.Fatalf("held answer: err = %v, want an error not marked ErrNotSent", err)
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("held answer: err = %v, want context.DeadlineExceeded", err)
		}
	})

	t.Run("body that does not encode", func(t *testing.T) {
		t.Parallel()
		core, server := newRESTCore(t, http.StatusOK, `{}`)
		err := hacore.NewREST(server.URL, "tok").Do(context.Background(), http.MethodPost, "/api/services/x/y", "", make(chan int), nil)
		if err == nil || !errors.Is(err, hacore.ErrNotSent) {
			t.Fatalf("unencodable body: err = %v, want ErrNotSent", err)
		}
		core.mu.Lock()
		defer core.mu.Unlock()
		if len(core.requests) != 0 {
			t.Fatalf("unencodable body reached the server: %v", core.requests)
		}
	})
}

// An ended context names the cause it was cancelled with, and stays
// matchable as context.Canceled; a plain cancel adds nothing.
func TestAnEndedContextNamesItsCause(t *testing.T) {
	t.Parallel()
	const cause = "the server is stopping"

	rest := func(t *testing.T, ctx context.Context) error {
		t.Helper()
		server := heldREST(t)
		return hacore.NewREST(server.URL, "tok").Do(ctx, http.MethodGet, "/api/states", "", nil, nil)
	}
	call := func(t *testing.T, ctx context.Context) error {
		t.Helper()
		release := make(chan struct{})
		t.Cleanup(func() { close(release) })
		f := newFakeCore(t, func(*websocket.Conn, command) bool {
			<-release // never answers while the test runs
			return false
		})
		conn, err := dial(t, f, goodToken)
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		return conn.Call(ctx, "ping", nil, nil)
	}

	for name, send := range map[string]func(*testing.T, context.Context) error{"rest": rest, "websocket": call} {
		t.Run(name+" with cause", func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancelCause(context.Background())
			time.AfterFunc(100*time.Millisecond, func() { cancel(errors.New(cause)) })
			err := send(t, ctx)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("err = %v, want context.Canceled", err)
			}
			if err == nil || !strings.Contains(err.Error(), cause) {
				t.Fatalf("err = %v, want it to name %q", err, cause)
			}
		})
		t.Run(name+" plain cancel", func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(context.Background())
			time.AfterFunc(100*time.Millisecond, cancel)
			err := send(t, ctx)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("err = %v, want context.Canceled", err)
			}
			if !strings.HasSuffix(err.Error(), context.Canceled.Error()) {
				t.Fatalf("err = %q, want it to end in %q with nothing added", err, context.Canceled)
			}
		})
	}
}
