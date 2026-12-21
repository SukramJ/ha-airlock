// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package watch

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/redact"
)

// dashboardStorage is the mode of a dashboard Core stores
// (components/lovelace/const.py:29 @357c709e39a); every other mode Core
// lists is learned as YAML.
const dashboardStorage = "storage"

// learnModes reads Core's list of dashboards and learns the url_paths it
// lists in other than storage mode (ADR 0048). The first reading learned
// in the subscription after a refused connection, within freshWindow of
// it, is fresh: Core started, and its list is true. It
// says whether the reading was learned and written; one that was not is
// tried again.
func (w *Watcher) learnModes(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, passTimeout)
	defer cancel()
	var items []struct {
		URLPath string `json:"url_path"`
		Mode    string `json:"mode"`
	}
	if err := w.cfg.Core.Call(ctx, "lovelace/dashboards/list", nil, &items); err != nil {
		message, _ := redact.String(err.Error())
		w.cfg.Logger.WarnContext(ctx, "the dashboards' modes are not read", slog.String("error", message))
		return false
	}
	listed := make([]string, 0, len(items))
	for _, item := range items {
		if item.Mode != dashboardStorage && item.URLPath != "" {
			listed = append(listed, item.URLPath)
		}
	}
	now := w.cfg.Now()
	w.mu.Lock()
	fresh := !w.freshUntil.IsZero() && !now.After(w.freshUntil)
	w.freshUntil = time.Time{}
	w.mu.Unlock()
	// Learned in memory whether or not the write succeeded: the fresh
	// reading is taken, and a retry only adds to it.
	yaml, changed, err := w.cfg.Modes.Learn(listed, fresh, now)
	if changed {
		if aerr := w.recordModes(ctx, yaml, fresh); aerr != nil {
			w.cfg.Logger.WarnContext(ctx, "the dashboards' modes are not recorded", slog.String("error", aerr.Error()))
		}
	}
	if err != nil {
		message, _ := redact.String(err.Error())
		w.cfg.Logger.WarnContext(ctx, "the dashboards' modes are not written", slog.String("error", message))
		return false
	}
	return true
}

// recordModes records in the audit log the url_paths learned as YAML, and
// whether the reading replaced the record after a Core start.
func (w *Watcher) recordModes(ctx context.Context, yaml []string, fresh bool) error {
	args, err := json.Marshal(struct {
		YAML  []string `json:"yaml"`
		Fresh bool     `json:"after_core_start"`
	}{yaml, fresh})
	if err != nil {
		return fmt.Errorf("encode the modes: %w", err)
	}
	if _, err := w.cfg.Audit.Append(ctx, audit.Entry{Event: "dashboard_modes", Arguments: args}); err != nil {
		return fmt.Errorf("record the modes: %w", err)
	}
	return nil
}
