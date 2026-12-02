// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package repoguard_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// watchReaders are the packages that may import internal/watch: the
// composition root, which runs the watcher, and the sidebar page, which
// shows it. The gate decides every call by Home Assistant as it is now
// (ADR 0007, step 7); a package on a tool call's path that could reach the
// watcher's baseline could decide from it instead.
var watchReaders = map[string]bool{"cmd/ha-airlock": true, "internal/panel": true}

// TestTheGateDoesNotReadTheWatcher fails naming every non-test Go file
// outside the composition root and the sidebar page that imports
// internal/watch.
func TestTheGateDoesNotReadTheWatcher(t *testing.T) {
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
		file, perr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if perr != nil {
			return perr
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return rerr
		}
		dir := filepath.ToSlash(filepath.Dir(rel))
		for _, spec := range file.Imports {
			p, _ := strconv.Unquote(spec.Path.Value)
			if p == module+"internal/watch" && !watchReaders[dir] {
				found = append(found, rel+" imports "+p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	if len(found) > 0 {
		t.Errorf("%d import(s) of the watcher outside the composition root and the sidebar page:\n  %s",
			len(found), strings.Join(found, "\n  "))
	}
}
