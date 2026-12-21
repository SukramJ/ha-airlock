// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/SukramJ/ha-airlock/internal/catalog"
)

// listCommand is the one command whose answer the dashboards' modes
// correct.
const listCommand = "lovelace/dashboards/list"

// Modes is the record of the url_paths learned as YAML, as
// internal/dashmodes keeps it (ADR 0048).
type Modes interface {
	// YAML returns the url_paths learned as YAML, and whether a reading of
	// this process was learned.
	YAML() (set map[string]bool, read bool)
}

// errNoModes refuses Core's list of dashboards where no record of the modes
// is attached, or none was learned yet: the list's modes would be Core's
// alone, which a third party can overwrite (ADR 0048).
var errNoModes = errors.New("the dashboards' modes are not learned yet: ha-airlock reads the list again once it has read it after Core's start")

// learnedCore is the gate's connection to Core: every answer to the list of
// dashboards, whoever sends it, passes the learned modes
// (catalog.LearnedModes) before a tool sees it; everything else passes as
// it is. A tool cannot reach Core around it: the gate hands every tool a
// connection confined over this one.
type learnedCore struct {
	catalog.Core
	modes Modes
}

func (c learnedCore) Call(ctx context.Context, command string, params, out any) error { //nolint:revive // command-specific JSON: any is the encoding/json contract
	if command != listCommand {
		return c.Core.Call(ctx, command, params, out)
	}
	if c.modes == nil {
		return errNoModes
	}
	if _, read := c.modes.YAML(); !read {
		return errNoModes
	}
	var answer json.RawMessage
	if err := c.Core.Call(ctx, command, params, &answer); err != nil {
		return err
	}
	// The record as it stands once Core answered: a path the watcher
	// learned while the list was on its way is applied to it.
	yaml, _ := c.modes.YAML()
	corrected, err := catalog.LearnedModes(answer, yaml)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(corrected, out); err != nil {
		return fmt.Errorf("decode %s: %w", command, err)
	}
	return nil
}
