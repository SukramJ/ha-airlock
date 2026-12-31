// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"context"
	"errors"
	"net/http"

	"github.com/SukramJ/ha-airlock/internal/watch"
)

// Watcher is the watch over Home Assistant's registries as the page shows
// and operates it: its state from memory, what a change there opened, read
// afresh, and the acknowledgment of it (ADR 0007, step 7). *watch.Watcher
// is one.
type Watcher interface {
	State() watch.State
	List(ctx context.Context) (watch.Listing, error)
	Acknowledge(ctx context.Context, acks []watch.Ack, by string) error
}

// opened lists the entities a change in Home Assistant opened under the
// rules in force, each read afresh, with the watcher's state: a state other
// than watching means a change may not have been seen, and the page says
// so rather than "nothing opened".
func (a *API) opened(w http.ResponseWriter, r *http.Request, _ string) {
	ctx, cancel := context.WithTimeout(r.Context(), readTimeout)
	defer cancel()
	listing, err := a.watcher.List(ctx)
	switch {
	case errors.Is(err, watch.ErrRules):
		writeError(w, http.StatusServiceUnavailable, KeyRulesNotInForce)
		return
	case err != nil:
		a.unreadable(w, r, err)
		return
	}
	for i := range listing.Items {
		it := &listing.Items[i]
		it.Name, it.AreaName = legible(it.Name), legible(it.AreaName)
	}
	writeJSON(w, listing)
}

// acknowledgeOpened accepts the entities named, each as it was shown, into
// what later changes are compared with. The administrator is recorded.
func (a *API) acknowledgeOpened(w http.ResponseWriter, r *http.Request, userID string) {
	var asked struct {
		Items []watch.Ack `json:"items"`
	}
	if !readBody(w, r, &asked) {
		return
	}
	if len(asked.Items) == 0 {
		writeError(w, http.StatusBadRequest, KeyOpenedUnnamed)
		return
	}
	for _, it := range asked.Items {
		if it.EntityID == "" || it.Hash == "" {
			writeError(w, http.StatusBadRequest, KeyOpenedUnnamed)
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), readTimeout)
	defer cancel()
	err := a.watcher.Acknowledge(ctx, asked.Items, userID)
	switch {
	case err == nil:
		writeJSON(w, struct {
			Acknowledged int `json:"acknowledged"`
		}{len(asked.Items)})
	case errors.Is(err, watch.ErrNotAsShown):
		writeErrorWith(w, http.StatusConflict, KeyOpenedNotAsShown, nil, beyond(err, watch.ErrNotAsShown))
	case errors.Is(err, watch.ErrUnread):
		a.unreadable(w, r, err)
	default:
		writeErrorWith(w, http.StatusInternalServerError, KeyOpenedUnrecorded, nil, a.unreadText(r, err))
	}
}
