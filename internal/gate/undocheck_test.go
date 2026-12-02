// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/hacore"
)

// A Revert's error names what an undo would find: gone where Home
// Assistant answered that it does not find the object, by any of the
// three ways it says so; in use where the Revert found references;
// unchecked where a request failed otherwise; and not undoable where the
// Revert refused by itself, which reading again does not change.
func TestRevertRefusalNamesWhatTheUndoWouldFind(t *testing.T) {
	t.Parallel()
	goneErr := fmt.Errorf("read the automation's configuration: %w", &hacore.StatusError{Method: http.MethodGet, Path: "/api/config/automation/config/k", Status: http.StatusNotFound})
	for _, c := range []struct {
		name string
		err  error
		want UndoState
	}{
		{"editor answers 404", goneErr, UndoGone},
		{"command answers not_found", fmt.Errorf("config/entity_registry/get: %w", &hacore.CommandError{Code: "not_found", Message: "Entity not found"}), UndoGone},
		{"revert says gone", fmt.Errorf("%w: there is no area attic", catalog.ErrGone), UndoGone},
		{"revert says in use", fmt.Errorf("%w: an entity still refers to attic", catalog.ErrInUse), UndoInUse},
		{"editor answers 500", marked(&hacore.StatusError{Method: http.MethodGet, Path: "/api/config/automation/config/k", Status: http.StatusInternalServerError}), UndoUnchecked},
		{"command fails otherwise", fmt.Errorf("config/entity_registry/list: %w", marked(&hacore.CommandError{Code: "unknown_error", Message: "boom"})), UndoUnchecked},
		{"no answer in time", marked(fmt.Errorf("read: %w", context.DeadlineExceeded)), UndoUnchecked},
		{"a refusal of the revert itself", errors.New("input_boolean.guest exists again"), UndoNotUndoable},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := checkOf(revertRefusal(c.err))
			if got.State != c.want || got.Detail == "" {
				t.Fatalf("%v: %+v, want %s with its cause", c.err, got, c.want)
			}
		})
	}
}
