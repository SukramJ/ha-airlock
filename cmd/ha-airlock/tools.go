// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/catalog"
)

// writeToolsDoc writes the published list of tools, generated from the
// catalogue itself so that it cannot describe a tool that does not exist
// or leave one out.
func writeToolsDoc(w io.Writer) error {
	var b strings.Builder
	b.WriteString("# Tools\n\n")
	b.WriteString("Generated from the tool catalogue by `ha-airlock tools`. Do not edit; a test\n")
	b.WriteString("fails when this file and the catalogue differ.\n\n")
	b.WriteString("Every tool belongs to one risk tier and touches only the Home Assistant\n")
	b.WriteString("endpoints listed for it: the gate refuses whatever a tool sends outside\n")
	b.WriteString("them, and an endpoint marked \"undo only\" passes only when an\n")
	b.WriteString("administrator takes a change back. There are no other tools, and none can\n")
	b.WriteString("be added at run time.\n\n")
	b.WriteString("Each tool also declares its action class, by which the owner's rules\n")
	b.WriteString("govern it (ADR 0007). A list holds only the items the rules allow its\n")
	b.WriteString("client to read; what they leave out, the gate counts in the audit record.\n\n")
	b.WriteString("| Tool | Tier | Class | What it does | Home Assistant endpoints |\n")
	b.WriteString("| --- | --- | --- | --- | --- |\n")
	tools := catalog.All()
	for i := range tools {
		tool := &tools[i]
		endpoints := make([]string, 0, len(tool.Endpoints))
		for _, e := range catalog.Strings(tool.Endpoints) {
			endpoints = append(endpoints, "`"+e+"`")
		}
		if tool.Reads != 0 {
			endpoints = append(endpoints, "and the gate reads "+tool.Reads.String())
		}
		fmt.Fprintf(&b, "| `%s` | %s | `%s` | %s | %s |\n", tool.Name, tool.Tier, tool.Class, tool.Description, strings.Join(endpoints, ", "))
	}
	if _, err := io.WriteString(w, b.String()); err != nil {
		return fmt.Errorf("write tools list: %w", err)
	}
	return nil
}
