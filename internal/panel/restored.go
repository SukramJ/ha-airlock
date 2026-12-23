// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/SukramJ/ha-airlock/internal/restored"
)

// Restores says whether the data directory came from a backup and no
// administrator has acknowledged it (ADR 0051).
type Restores interface {
	Pending() *restored.Pending
	Acknowledge(ctx context.Context, record uint64, by string) error
}

// acknowledgeRestore takes the notice of a restore away: the
// administrator names the restore the page showed, and is recorded.
func (a *API) acknowledgeRestore(w http.ResponseWriter, r *http.Request, userID string) {
	var asked struct {
		Record uint64 `json:"record"`
	}
	if !readBody(w, r, &asked) {
		return
	}
	if asked.Record == 0 {
		writeError(w, http.StatusBadRequest, KeyRestoreUnnamed)
		return
	}
	err := a.restores.Acknowledge(r.Context(), asked.Record, userID)
	switch {
	case err == nil:
		writeJSON(w, struct {
			Acknowledged uint64 `json:"acknowledged"`
		}{asked.Record})
		return
	case errors.Is(err, restored.ErrNotPending):
		writeError(w, http.StatusConflict, KeyRestoreNotPending)
	default:
		writeError(w, http.StatusInternalServerError, KeyRestoreUnrecorded)
	}
	a.logger.WarnContext(r.Context(), "acknowledge a restore", slog.String("user", userID), slog.Any("error", err))
}
