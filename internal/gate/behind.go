// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/content"
	"github.com/SukramJ/ha-airlock/internal/hacore"
)

// behind looks for a service of the Never list behind configuration that is
// not read whole (ADR 0026, decision 12): what such a script or automation
// calls is not known, but the scripts and automations it names where a step
// calls one are (content.CalleesIn). Each is searched, and what it names in
// turn, within the bound of following (maxCallDepth, maxCalled). It decides
// nothing else: where it finds none, the run waits as not read whole.
type behind struct {
	core catalog.Core
	seen map[string]bool
	// keys are the registry's entities by their unique id, read once and
	// only where a script is called by a service of its own.
	keys map[editorKey]string
}

func newBehind(core catalog.Core) *behind { return &behind{core: core, seen: map[string]bool{}} }

// never returns the first service of the Never list behind callees, which
// stand at depth, with the script or the automation that names it; empty
// where there is none. One Home Assistant does not hold runs nothing. Any
// other error is a read Home Assistant did not answer.
func (b *behind) never(ctx context.Context, callees []content.Callee, depth int) (string, error) {
	if depth > maxCallDepth {
		return "", nil
	}
	for _, c := range callees {
		id, err := b.entity(ctx, c)
		if err != nil {
			return "", err
		}
		if id == "" || b.seen[id] || len(b.seen) >= maxCalled {
			continue
		}
		b.seen[id] = true
		config, err := runConfig(ctx, b.core, id)
		var refused *hacore.CommandError
		if errors.As(err, &refused) && refused.Code == "not_found" {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("%s, which it calls: %w", id, err)
		}
		if place, service := content.NeverIn(config); service != "" {
			return id + ": " + place + ": " + service, nil
		}
		if found, err := b.never(ctx, content.CalleesIn(config), depth+1); found != "" || err != nil {
			return found, err
		}
	}
	return "", nil
}

// entity is the entity a callee names; empty for a script's own service no
// entity of the registry stands for.
func (b *behind) entity(ctx context.Context, c content.Callee) (string, error) {
	if c.Entity != "" {
		return c.Entity, nil
	}
	if b.keys == nil {
		var err error
		if b.keys, err = editorEntities(ctx, b.core); err != nil {
			return "", err
		}
	}
	return b.keys[editorKey{"script", "script", c.Key}], nil
}

// runConfig is the configuration of a script or an automation as Home
// Assistant runs it (see readRun).
func runConfig(ctx context.Context, core catalog.Core, id string) (json.RawMessage, error) {
	domain, _, _ := strings.Cut(id, ".")
	var answer struct {
		Config json.RawMessage `json:"config"`
	}
	if err := core.Call(ctx, domain+"/config", map[string]string{"entity_id": id}, &answer); err != nil {
		return nil, err //nolint:wrapcheck // the caller names the entity
	}
	return answer.Config, nil
}
