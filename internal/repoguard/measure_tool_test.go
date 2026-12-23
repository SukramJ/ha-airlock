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

// TestTheServerDoesNotLinkTheMeasurementTool fails naming every non-test
// Go file outside tools/ that imports internal/measure: the rewrite of a
// backup is the measurement's business (ADR 0043), never the server's or
// the helper's, which the Dockerfile builds from cmd/.
func TestTheServerDoesNotLinkTheMeasurementTool(t *testing.T) {
	t.Parallel()
	root := moduleRoot(t)
	fset := token.NewFileSet()
	var found []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); name == ".git" || name == "vendor" || name == ".measure" || path == filepath.Join(root, "web", "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return rerr
		}
		rel = filepath.ToSlash(rel)
		if strings.HasPrefix(rel, "tools/") || strings.HasPrefix(rel, "internal/measure/") {
			return nil
		}
		file, perr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if perr != nil {
			return perr
		}
		for _, spec := range file.Imports {
			if p, _ := strconv.Unquote(spec.Path.Value); p == module+"internal/measure" {
				found = append(found, rel+" imports "+p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	if len(found) > 0 {
		t.Errorf("%d import(s) of the measurement's rewrite outside tools/:\n  %s", len(found), strings.Join(found, "\n  "))
	}
}

// measureFlags are the only flags the measurement tool defines; an
// address, a token or an instance is not among them (ADR 0043: the test
// instance only).
var measureFlags = []string{"core", "fresh", "grow", "hot-backup", "of"}

// TestTheMeasurementToolPushesNothingAndNamesNoInstance reads
// tools/measure's source: no string literal asks Docker or git to push,
// no flag beyond measureFlags is defined, and the one address it holds is
// the test instance's.
func TestTheMeasurementToolPushesNothingAndNamesNoInstance(t *testing.T) {
	t.Parallel()
	root := moduleRoot(t)
	dir := filepath.Join(root, "tools", "measure")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	fset := token.NewFileSet()
	var flags []string
	var addresses []string
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BasicLit:
				if n.Kind != token.STRING {
					return true
				}
				s, _ := strconv.Unquote(n.Value)
				for _, word := range strings.Fields(s) {
					if word == "push" || strings.HasPrefix(word, "--push") || strings.HasPrefix(word, "--output=type=registry") {
						t.Errorf("%s: the literal %q asks to push", fset.Position(n.Pos()), s)
					}
				}
				if strings.Contains(s, "://") && !strings.HasSuffix(s, "https://github.com/SukramJ/ha-airlock") {
					addresses = append(addresses, s)
				}
			case *ast.CallExpr:
				sel, ok := n.Fun.(*ast.SelectorExpr)
				if !ok || len(n.Args) == 0 {
					return true
				}
				switch sel.Sel.Name {
				case "Bool", "String", "Int", "Int64", "Uint", "Uint64", "Float64", "Duration", "Var", "Func", "BoolFunc",
					"BoolVar", "StringVar", "IntVar", "Int64Var", "UintVar", "Uint64Var", "Float64Var", "DurationVar", "TextVar":
					if lit, ok := n.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						name, _ := strconv.Unquote(lit.Value)
						flags = append(flags, name)
					} else if x, ok := sel.X.(*ast.Ident); ok && (x.Name == "fs" || x.Name == "flag") {
						t.Errorf("%s: a flag whose name is not a literal", fset.Position(n.Pos()))
					}
				}
			}
			return true
		})
	}
	slices.Sort(flags)
	if !slices.Equal(flags, measureFlags) {
		t.Errorf("the tool defines the flags %v, want %v: an address or a token is not a flag", flags, measureFlags)
	}
	if !slices.Equal(addresses, []string{"http://172.18.4.36:8123"}) {
		t.Errorf("the tool names the addresses %v, want only the test instance's", addresses)
	}
}
