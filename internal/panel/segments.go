// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/snapshot"
)

// removeSegments removes the oldest files of the audit log, up to the one
// that ends with the record the administrator names. The removal is on
// record before a file goes, with who asked for it (ADR 0054, decision 8).
func (a *API) removeSegments(w http.ResponseWriter, r *http.Request, userID string) {
	var asked struct {
		Through uint64 `json:"through"`
	}
	if !readBody(w, r, &asked) {
		return
	}
	if asked.Through == 0 {
		writeError(w, http.StatusBadRequest, KeyAuditUnnamed)
		return
	}
	err := a.audit.RemoveSegments(r.Context(), asked.Through, userID)
	switch {
	case err == nil:
		writeJSON(w, struct {
			Removed uint64 `json:"removed"`
		}{asked.Through})
		return
	case errors.Is(err, audit.ErrNotRemovable):
		writeError(w, http.StatusConflict, KeyAuditNotRemovable)
	case errors.Is(err, audit.ErrRemovalPending):
		writeError(w, http.StatusConflict, KeyAuditPending)
	case errors.Is(err, snapshot.ErrStanding):
		writeError(w, http.StatusConflict, KeyAuditBackup)
	default:
		writeError(w, http.StatusInternalServerError, KeyAuditNotRemoved)
	}
	a.logger.WarnContext(r.Context(), "remove files of the audit log", slog.String("user", userID), slog.Any("error", err))
}
