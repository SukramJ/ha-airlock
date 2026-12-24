// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"log/slog"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/SukramJ/ha-airlock/internal/oauth"
)

// publicLogLines is how many requests to one path are logged within
// publicLogWindow. Anyone who reaches the public port can send requests; the
// bound keeps them from filling the App's log.
const (
	publicLogLines  = 10
	publicLogWindow = time.Minute
)

// notNamed stands in the log for a path or a method outside the closed sets.
const notNamed = "other"

// loggedPublic writes a line for a request to the public listener, so that a
// client that fails can be told apart from one whose requests never arrive.
// The line names the method, the path and the status, the first two only from
// closed sets: the peer is anyone, and nothing it wrote enters the log. No
// peer address is named, because behind the owner's proxy it is the proxy's.
//
// A request to the MCP endpoint or the waiting page that succeeds leaves no
// line: a tool call is in the audit log, and the page asks again on its own.
func loggedPublic(next http.Handler, now func() time.Time, logger *slog.Logger) http.Handler {
	paths := oauth.PublicPaths()
	budget := &lineBudget{now: now, spent: map[string]*lineWindow{}}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		path, method := notNamed, notNamed
		if slices.Contains(paths, r.URL.Path) {
			path = r.URL.Path
		}
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions:
			method = r.Method
		}
		level := slog.LevelInfo
		switch {
		case rec.status >= http.StatusInternalServerError:
			level = slog.LevelError
		case rec.status >= http.StatusBadRequest:
			level = slog.LevelWarn
		case rec.status < http.StatusMultipleChoices && (path == oauth.PathMCP || path == oauth.PathWait):
			return
		}

		write, last, dropped := budget.take(path)
		if dropped > 0 {
			logger.WarnContext(r.Context(), "public requests were not logged", slog.String("path", path), slog.Int("count", dropped))
		}
		if !write {
			return
		}
		logger.LogAttrs(r.Context(), level, "public request",
			slog.String("method", method), slog.String("path", path), slog.Int("status", rec.status))
		if last {
			logger.WarnContext(r.Context(), "further public requests to this path are not logged for now",
				slog.String("path", path), slog.Duration("within", publicLogWindow))
		}
	})
}

// lineBudget bounds the lines of each path on its own, so that a flood on one
// does not hide the requests to another. Its keys are the public paths and
// notNamed, so it does not grow with what peers send.
type lineBudget struct {
	now func() time.Time

	mu    sync.Mutex
	spent map[string]*lineWindow
}

// lineWindow is what one path spent since start.
type lineWindow struct {
	start          time.Time
	lines, dropped int
}

// take asks for a line for path: whether it may be written, whether it is the
// window's last, and how many the window before, now over, left out.
func (b *lineBudget) take(path string) (write, last bool, dropped int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	w := b.spent[path]
	if w == nil || now.Sub(w.start) >= publicLogWindow {
		if w != nil {
			dropped = w.dropped
		}
		w = &lineWindow{start: now}
		b.spent[path] = w
	}
	if w.lines == publicLogLines {
		w.dropped++
		return false, false, dropped
	}
	w.lines++
	return true, w.lines == publicLogLines, dropped
}
