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

const module = "github.com/SukramJ/ha-airlock/"

// writers are the packages through which the owner's rules can be changed,
// each with the packages that may import it (ADR 0007, "Where the rules
// live"). The rule store's write methods take a rulestore.Administrator, so
// an interface that reaches them names the store or is the sidebar page's
// Rules: a package outside these sets cannot call them at all. The gate
// reads the rules through an interface of its own that has no write method.
var writers = map[string]map[string]bool{
	// The composition root opens the store, the sidebar page edits it:
	// its forms in internal/oauth, its JSON interface in internal/panel.
	// Panel's own Rules has no write method yet; when it gets one, panel
	// joins this map as a package only the composition root may import.
	"internal/rulestore": {"cmd/ha-airlock": true, "internal/oauth": true, "internal/panel": true},
	// The sidebar page exports its Rules; only the composition root builds
	// the page.
	"internal/oauth": {"cmd/ha-airlock": true},
}

// TestNoToolReachesTheRuleStore fails naming every non-test Go file that
// imports a package through which the rules can be changed, from outside
// the packages allowed to. Tests are left out: they build what they test,
// they are not a path a tool call takes.
func TestNoToolReachesTheRuleStore(t *testing.T) {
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
			allowed, guarded := writers[strings.TrimPrefix(p, module)]
			if guarded && strings.HasPrefix(p, module) && !allowed[dir] {
				found = append(found, rel+" imports "+p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	if len(found) > 0 {
		t.Errorf("%d import(s) of a package that changes the rules, outside the composition root and the sidebar page:\n  %s",
			len(found), strings.Join(found, "\n  "))
	}
}
