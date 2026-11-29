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

const ruleStorePath = "github.com/SukramJ/ha-airlock/internal/rulestore"

// ruleStoreImporters are the packages that may import the rule store:
// the composition root, which opens it, and the sidebar page, which edits
// it (ADR 0007, "Where the rules live"). The store's write methods take a
// rulestore.Administrator, so a package outside this set cannot call them
// at all; the gate reads the rules through an interface of its own that
// has no write method.
var ruleStoreImporters = map[string]bool{
	"cmd/ha-airlock":     true,
	"internal/oauth":     true,
	"internal/rulestore": true,
}

// TestNoToolReachesTheRuleStore fails naming every non-test Go file outside
// the composition root and the sidebar page that imports the rule store.
// Tests are left out: they build what they test, they are not a path a
// tool call takes.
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
			if name := d.Name(); name == ".git" || name == "vendor" {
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
		if ruleStoreImporters[filepath.ToSlash(filepath.Dir(rel))] {
			return nil
		}
		for _, spec := range file.Imports {
			if p, _ := strconv.Unquote(spec.Path.Value); p == ruleStorePath {
				found = append(found, rel)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	if len(found) > 0 {
		t.Errorf("%d file(s) import the rule store outside the composition root and the sidebar page:\n  %s",
			len(found), strings.Join(found, "\n  "))
	}
}
