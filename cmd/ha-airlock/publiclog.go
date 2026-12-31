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

// publicLogLines is how many requests to one path with one status are logged
// within publicLogWindow. Anyone who reaches the public port can send requests; the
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
// The one exception is a refused authorization request: its line says why, in
// fixed words, and names the host of the client id, cut short, so that the
// owner sees which application did not get in (oauth.Refusal).
//
// A request to the MCP endpoint or the waiting page that succeeds leaves no
// line: a tool call is in the audit log, and the page asks again on its own.
func loggedPublic(next http.Handler, now func() time.Time, logger *slog.Logger) http.Handler {
	paths := oauth.PublicPaths()
	budget := &lineBudget{now: now, spent: map[answered]*lineWindow{}}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		ctx, refused := oauth.WithRefusal(r.Context())
		next.ServeHTTP(rec, r.WithContext(ctx))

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

		write, last, dropped := budget.take(answered{path, rec.status})
		if dropped > 0 {
			logger.WarnContext(r.Context(), "public requests were not logged", slog.String("path", path), slog.Int("status", rec.status), slog.Int("count", dropped))
		}
		if !write {
			return
		}
		attrs := []slog.Attr{slog.String("method", method), slog.String("path", path), slog.Int("status", rec.status)}
		if refused.Reason != "" {
			attrs = append(attrs, slog.String("reason", refused.Reason), slog.String("client_host", refused.ClientHost))
		}
		logger.LogAttrs(r.Context(), level, "public request", attrs...)
		if last {
			logger.WarnContext(r.Context(), "further public requests answered like this are not logged for now",
				slog.String("path", path), slog.Int("status", rec.status), slog.Duration("within", publicLogWindow))
		}
	})
}

// answered is what a budget is kept for: a public path or notNamed, and the
// status the server chose. Neither grows with what peers send.
type answered struct {
	path   string
	status int
}

// lineBudget bounds the lines of each path and status on its own, so that
// requests without a token, which anyone can send, hide neither another path
// nor another answer on the same one. They do hide further requests that are
// answered like them; the count of those is all that is left.
type lineBudget struct {
	now func() time.Time

	mu    sync.Mutex
	spent map[answered]*lineWindow
}

// lineWindow is what one kind of answer spent since start.
type lineWindow struct {
	start          time.Time
	lines, dropped int
}

// take asks for a line for one answer: whether it may be written, whether it is the
// window's last, and how many the window before, now over, left out.
func (b *lineBudget) take(a answered) (write, last bool, dropped int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	w := b.spent[a]
	if w == nil || now.Sub(w.start) >= publicLogWindow {
		if w != nil {
			dropped = w.dropped
		}
		w = &lineWindow{start: now}
		b.spent[a] = w
	}
	if w.lines == publicLogLines {
		w.dropped++
		return false, false, dropped
	}
	w.lines++
	return true, w.lines == publicLogLines, dropped
}
