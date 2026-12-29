// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package repoguard_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// sessionUses is what the package on a tool call's path may name of
// internal/worksession: the call it asks for and the cover it gets. The
// store, whose methods open, end and acknowledge a session, is not in it: a
// session is opened by an administrator on the page, and a tool call must
// not reach that (ADR 0057).
var sessionUses = []string{"Act", "Call", "Change", "Cover", "Create", "Delete"}

// sessionMethods is the whole of the interface the gate has the store
// through.
var sessionMethods = []string{"Covers", "Disown", "Holds", "Left", "Refused", "Take"}

// TestNoToolReachesTheOpeningOfAWorkSession fails naming what, outside the
// composition root and the page, where an administrator opens it, imports internal/worksession or names more of it than a
// tool call may.
func TestNoToolReachesTheOpeningOfAWorkSession(t *testing.T) {
	t.Parallel()
	root := moduleRoot(t)
	fset := token.NewFileSet()
	var methods []string
	for _, top := range []string{"cmd", "internal", "tools"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			dir := filepath.ToSlash(filepath.Dir(rel))
			if dir == "internal/gate" {
				methods = append(methods, interfaceMethods(file, "Sessions")...)
			}
			if dir == "cmd/ha-airlock" || !slices.ContainsFunc(file.Imports, func(spec *ast.ImportSpec) bool {
				p, _ := strconv.Unquote(spec.Path.Value)
				if p == module+"internal/worksession" && spec.Name != nil {
					t.Errorf("%s imports the work session under another name", rel)
				}
				return p == module+"internal/worksession"
			}) {
				return nil
			}
			if dir == "internal/panel" {
				return nil
			}
			if dir != "internal/gate" {
				t.Errorf("%s imports the work session", rel)
				return nil
			}
			ast.Inspect(file, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "worksession" && !slices.Contains(sessionUses, sel.Sel.Name) {
					t.Errorf("%s names worksession.%s", rel, sel.Sel.Name)
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", top, err)
		}
	}
	slices.Sort(methods)
	if !slices.Equal(methods, sessionMethods) {
		t.Errorf("the gate has %v of the work session, want %v", methods, sessionMethods)
	}
}

// interfaceMethods are the names in the file's interface of that name, an
// embedded one by its expression.
func interfaceMethods(file *ast.File, name string) []string {
	var out []string
	ast.Inspect(file, func(n ast.Node) bool {
		spec, ok := n.(*ast.TypeSpec)
		if !ok || spec.Name.Name != name {
			return true
		}
		if of, ok := spec.Type.(*ast.InterfaceType); ok {
			for _, m := range of.Methods.List {
				if len(m.Names) == 0 {
					out = append(out, "an embedded interface")
				}
				for _, id := range m.Names {
					out = append(out, id.Name)
				}
			}
		}
		return false
	})
	return out
}
