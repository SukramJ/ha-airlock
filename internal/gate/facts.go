// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"fmt"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/phrase"
)

// readFacts reads what the tool's sentence needs beside its arguments, at
// this call, through the core the preflight reads with: never the tool's
// own confined connection, so that a tool states what it does from what
// the gate read and cannot send the read itself. A fact that cannot be
// read, or is not one the server knows, is an error: no sentence is said
// with a guessed unit.
func readFacts(ctx context.Context, core catalog.Core, reads catalog.Fact) (catalog.Facts, error) {
	var facts catalog.Facts
	switch reads {
	case 0:
		return facts, nil
	case catalog.TemperatureUnit:
		// get_config answers the instance's configuration
		// (components/websocket_api/commands.py:752-762 @640ddbbc619); of it
		// only the unit system's temperature is decoded
		// (util/unit_system.py:214-225), never the location beside it.
		var config struct {
			UnitSystem struct {
				Temperature string `json:"temperature"`
			} `json:"unit_system"`
		}
		if err := core.Call(ctx, "get_config", nil, &config); err != nil {
			return facts, fmt.Errorf("read the temperature unit: %w", err)
		}
		switch config.UnitSystem.Temperature {
		case phrase.Celsius.String():
			facts.TemperatureUnit = phrase.Celsius
		case phrase.Fahrenheit.String():
			facts.TemperatureUnit = phrase.Fahrenheit
		default:
			return facts, fmt.Errorf("the temperature unit %q is not one the server knows", config.UnitSystem.Temperature)
		}
		return facts, nil
	}
	return facts, fmt.Errorf("the tool reads a fact the gate does not know: %d", reads)
}
