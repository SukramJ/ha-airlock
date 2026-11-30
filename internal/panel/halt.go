// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"context"
	"log/slog"
	"net/http"
)

// KillSwitch is the switch that halts every tool call. Set names the
// administrator who operated it. An engage takes effect even when it
// cannot be recorded or stored; a release takes effect only once it is
// recorded and stored (internal/halt).
type KillSwitch interface {
	Engaged() bool
	Set(ctx context.Context, engage bool, by string) error
}

// setHalt engages or releases the kill switch for the administrator the
// guard names. Engage must be given: a body that does not say which way
// operates nothing. The answer names the switch's state after the press,
// read from the switch itself, also when the press reported a problem:
// a failed engage still halts, a failed release does not release.
func (a *API) setHalt(w http.ResponseWriter, r *http.Request, userID string) {
	var asked struct {
		Engage *bool `json:"engage"`
	}
	if !readBody(w, r, &asked) {
		return
	}
	if asked.Engage == nil {
		writeError(w, http.StatusBadRequest, "Say whether to halt or to release.")
		return
	}
	err := a.halt.Set(r.Context(), *asked.Engage, userID)
	if err == nil {
		writeJSON(w, struct {
			Halted bool `json:"halted"`
		}{a.halt.Engaged()})
		return
	}
	a.logger.ErrorContext(r.Context(), "kill switch",
		slog.Bool("engage", *asked.Engage), slog.String("user", userID), slog.Any("error", err))
	if a.halt.Engaged() {
		if *asked.Engage {
			writeError(w, http.StatusInternalServerError,
				"Halted now, but that could not be recorded or stored: a restart may release it. Check the App's log.")
			return
		}
		writeError(w, http.StatusInternalServerError,
			"Still halted: the release could not be recorded or stored. Check the App's log, then release again.")
		return
	}
	writeError(w, http.StatusInternalServerError,
		"Not halted, but the press could not be recorded or stored. Check the App's log.")
}
