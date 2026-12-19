// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package repoguard_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestOnlyHafilesOpensHomeAssistantsFolder holds the configuration folder
// to one opener (ADR 0020, decision 5): no non-test Go file outside
// internal/hafiles opens an os.Root or names the mount, and only the
// composition root calls hafiles.Open. Another opener would read the
// folder around the floor.
func TestOnlyHafilesOpensHomeAssistantsFolder(t *testing.T) {
	t.Parallel()
	root := moduleRoot(t)
	fset := token.NewFileSet()
	var found []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); name == ".git" || name == "vendor" || path == filepath.Join(root, "web", "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			return perr
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return rerr
		}
		dir := filepath.ToSlash(filepath.Dir(rel))
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				x, ok := n.X.(*ast.Ident)
				if !ok {
					return true
				}
				if x.Name == "os" && slices.Contains([]string{"OpenRoot", "OpenInRoot"}, n.Sel.Name) && dir != "internal/hafiles" {
					found = append(found, fset.Position(n.Pos()).String()+": os."+n.Sel.Name)
				}
				if x.Name == "hafiles" && n.Sel.Name == "Open" && dir != "cmd/ha-airlock" {
					found = append(found, fset.Position(n.Pos()).String()+": hafiles.Open")
				}
			case *ast.BasicLit:
				if s, err := strconv.Unquote(n.Value); err == nil && (s == "/homeassistant" || strings.HasPrefix(s, "/homeassistant/")) && dir != "internal/hafiles" {
					found = append(found, fset.Position(n.Pos()).String()+": names /homeassistant")
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	if len(found) > 0 {
		t.Errorf("%d opener(s) of Home Assistant's configuration folder outside internal/hafiles:\n  %s", len(found), strings.Join(found, "\n  "))
	}
}

// mapped are the folders the App may map, each read-only: its own
// configuration folder and Home Assistant's (ADR 0020, decision 3).
var mapped = []string{"addon_config", "homeassistant_config"}

// TestTheAppMapsHomeAssistantsConfigurationReadOnly holds config.yaml's
// map to Home Assistant's configuration folder, read-only, beside the
// App's own, read-only, and nothing else: the Supervisor mounts a map
// writable only where it says rw (supervisor/apps/validate.py:139-141,
// :397-402 @0097bc7), and the deprecated "config" mounts the same folder
// at /config (supervisor/docker/app.py:489-498).
func TestTheAppMapsHomeAssistantsConfigurationReadOnly(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join(moduleRoot(t), "addon", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var entries []string
	inMap := false
	for line := range strings.Lines(string(data)) {
		line = strings.TrimRight(line, "\n")
		switch {
		case line == "map:":
			inMap = true
		case inMap && strings.HasPrefix(line, "  - "):
			entries = append(entries, strings.TrimSpace(strings.TrimPrefix(line, "  - ")))
		case inMap && (line == "" || strings.HasPrefix(strings.TrimSpace(line), "#")):
		case inMap:
			inMap = false
		}
	}
	types := make([]string, 0, len(entries))
	for _, e := range entries {
		kind, mode, ok := strings.Cut(e, ":")
		if !ok || mode != "ro" || !slices.Contains(mapped, kind) {
			t.Errorf("config.yaml maps %q: only %v, each read-only (:ro)", e, mapped)
		}
		types = append(types, kind)
	}
	if !slices.Contains(types, "homeassistant_config") {
		t.Errorf("config.yaml does not map Home Assistant's configuration folder: %v", entries)
	}
}
