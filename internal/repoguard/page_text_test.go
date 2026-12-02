// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package repoguard_test

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/rulestore"
)

// catalogueEntry is one entry of web/src/i18n/en.ts: the key, a colon and
// the text in double quotes, on the same line or the next.
var catalogueEntry = regexp.MustCompile(`(?m)^\s*"([^"]+)":\s*\n?\s*("(?:[^"\\]|\\.)*")`)

// pageCatalogue reads the page's English catalogue: every key with its text.
func pageCatalogue(t *testing.T, root string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "web", "src", "i18n", "en.ts"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, m := range catalogueEntry.FindAllStringSubmatch(string(data), -1) {
		var text string
		if err := json.Unmarshal([]byte(m[2]), &text); err != nil {
			t.Fatalf("en.ts: %s: %v", m[1], err)
		}
		out[m[1]] = text
	}
	if len(out) == 0 {
		t.Fatal("en.ts: no entries read")
	}
	return out
}

// panelKeys reads internal/panel/messages.go: each Key constant by name
// with its value, and each key's English text by value.
func panelKeys(t *testing.T, root string) (consts, english map[string]string) {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, "internal", "panel", "messages.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	consts, english = map[string]string{}, map[string]string{}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gen.Specs {
			v, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			if typ, ok := v.Type.(*ast.Ident); ok && typ.Name == "Key" && gen.Tok == token.CONST {
				for i, name := range v.Names {
					consts[name.Name] = stringLit(t, v.Values[i])
				}
			}
			if len(v.Names) == 1 && v.Names[0].Name == "english" {
				for _, elt := range v.Values[0].(*ast.CompositeLit).Elts {
					kv := elt.(*ast.KeyValueExpr)
					english[kv.Key.(*ast.Ident).Name] = stringLit(t, kv.Value)
				}
			}
		}
	}
	if len(consts) == 0 {
		t.Fatal("messages.go: no Key constants read")
	}
	byValue := map[string]string{}
	for name, text := range english {
		value, ok := consts[name]
		if !ok {
			t.Errorf("messages.go: english names %s, which is not a Key constant", name)
		}
		byValue[value] = text
	}
	return consts, byValue
}

// stringLit is the value of a string literal or a sum of them.
func stringLit(t *testing.T, e ast.Expr) string {
	t.Helper()
	switch e := e.(type) {
	case *ast.BasicLit:
		s, err := strconv.Unquote(e.Value)
		if err != nil {
			t.Fatal(err)
		}
		return s
	case *ast.BinaryExpr:
		return stringLit(t, e.X) + stringLit(t, e.Y)
	}
	t.Fatalf("not a string literal: %T", e)
	return ""
}

// Every sentence the server names by key is in the page's English
// catalogue, with the very text the server sends along in English: the
// page can draw every key it is sent, and one wording holds on both sides.
func TestServerKeysAreInThePagesCatalogue(t *testing.T) {
	t.Parallel()
	root := moduleRoot(t)
	catalogue := pageCatalogue(t, root)
	consts, english := panelKeys(t, root)
	for name, value := range consts {
		text, ok := english[value]
		if !ok {
			t.Errorf("messages.go: %s has no English text", name)
			continue
		}
		switch page, ok := catalogue[value]; {
		case !ok:
			t.Errorf("web/src/i18n/en.ts lacks %q (panel.%s)", value, name)
		case page != text:
			t.Errorf("%q: the page says %q, the server %q", value, page, text)
		}
	}
}

// Every preset the server offers has its name and description in the
// page's English catalogue under its id, with the very text the server
// sends: the page shows a preset in its own language by id, and the
// server's text is what a page without the key falls back to.
func TestPresetsAreInThePagesCatalogue(t *testing.T) {
	t.Parallel()
	catalogue := pageCatalogue(t, moduleRoot(t))
	for _, p := range rulestore.Presets() {
		for field, text := range map[string]string{"name": p.Name, "description": p.Description} {
			key := "preset." + p.ID + "." + field
			switch page, ok := catalogue[key]; {
			case !ok:
				t.Errorf("web/src/i18n/en.ts lacks %q (the preset %s)", key, p.ID)
			case page != text:
				t.Errorf("%q: the page says %q, the server %q", key, page, text)
			}
		}
	}
}

// keyTakers are the functions whose argument at the index is the key of
// the answer: a literal there would compile, being an untyped constant, and
// name a key no catalogue holds.
var keyTakers = map[string]int{"writeError": 2, "writeErrorWith": 2, "refuse": 5}

// Every error answer and every notice names its sentence by one of the
// Key constants, never by a string: the set of keys is the one the page's
// catalogue is held to above.
func TestErrorsAndNoticesNameAKeyConstant(t *testing.T) {
	t.Parallel()
	root := moduleRoot(t)
	consts, _ := panelKeys(t, root)
	isConst := func(e ast.Expr) bool {
		switch e := e.(type) {
		case *ast.Ident:
			_, ok := consts[e.Name]
			return ok
		case *ast.SelectorExpr:
			pkg, ok := e.X.(*ast.Ident)
			_, known := consts[e.Sel.Name]
			return ok && pkg.Name == "panel" && known
		}
		return false
	}
	calls, notices := 0, 0
	for _, dir := range []string{"internal/panel", "cmd/ha-airlock"} {
		paths, err := filepath.Glob(filepath.Join(root, dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range paths {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			// A function that takes the key passes its own parameter "key" of
			// type Key on, inside its body: its callers are checked in its
			// place.
			var forwarding *ast.BlockStmt
			// elided are the element literals of a []Notice, whose type the
			// source leaves out.
			elided := map[*ast.CompositeLit]bool{}
			ast.Inspect(file, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.FuncDecl:
					forwarding = nil
					if _, ok := keyTakers[n.Name.Name]; ok && takesKey(n.Type) {
						forwarding = n.Body
					}
				case *ast.AssignStmt:
					for i, lhs := range n.Lhs {
						if sel, ok := lhs.(*ast.SelectorExpr); ok && sel.Sel.Name == "Key" && i < len(n.Rhs) && !isConst(n.Rhs[i]) {
							if _, lit := n.Rhs[i].(*ast.BasicLit); lit {
								t.Errorf("%s: a key is set to a literal", fset.Position(n.Pos()))
							}
						}
					}
				case *ast.CallExpr:
					name := ""
					switch fun := n.Fun.(type) {
					case *ast.Ident:
						name = fun.Name
					case *ast.SelectorExpr:
						name = fun.Sel.Name
					}
					if i, ok := keyTakers[name]; ok && len(n.Args) > i {
						calls++
						if id, ok := n.Args[i].(*ast.Ident); ok && id.Name == "key" && forwarding != nil &&
							n.Pos() >= forwarding.Pos() && n.End() <= forwarding.End() {
							return true
						}
						if !isConst(n.Args[i]) {
							t.Errorf("%s: %s names its key by something other than a Key constant", fset.Position(n.Pos()), name)
						}
					}
				case *ast.CompositeLit:
					if arr, ok := n.Type.(*ast.ArrayType); ok && isNoticeType(arr.Elt) {
						for _, elt := range n.Elts {
							if lit, ok := elt.(*ast.CompositeLit); ok && lit.Type == nil {
								elided[lit] = true
							}
						}
					}
					if !isNoticeType(n.Type) && !elided[n] {
						return true
					}
					notices++
					keyed := false
					for _, elt := range n.Elts {
						if kv, ok := elt.(*ast.KeyValueExpr); ok && kv.Key.(*ast.Ident).Name == "Key" {
							keyed = isConst(kv.Value)
						}
					}
					if !keyed {
						t.Errorf("%s: a Notice names its key by something other than a Key constant", fset.Position(n.Pos()))
					}
				}
				return true
			})
		}
	}
	if calls == 0 || notices == 0 {
		t.Fatalf("read %d error answers and %d notices: the guard reads nothing", calls, notices)
	}
}

// takesKey tells whether a function has a parameter "key" of type Key.
func takesKey(f *ast.FuncType) bool {
	for _, field := range f.Params.List {
		if typ, ok := field.Type.(*ast.Ident); ok && typ.Name == "Key" {
			for _, name := range field.Names {
				if name.Name == "key" {
					return true
				}
			}
		}
	}
	return false
}

func isNoticeType(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name == "Notice"
	case *ast.SelectorExpr:
		pkg, ok := e.X.(*ast.Ident)
		return ok && pkg.Name == "panel" && e.Sel.Name == "Notice"
	}
	return false
}

// Every decision the gate records is in the page's catalogue as a stop:
// the in-force view and the what-if name it where a call stops before the
// rules, and the page draws it in its own language. The decisions are read
// where the gate writes them: a literal assigned to a Decision, given as
// decision or Decision in a literal, or passed to stop.
func TestGateDecisionsAreInThePagesCatalogue(t *testing.T) {
	t.Parallel()
	root := moduleRoot(t)
	catalogue := pageCatalogue(t, root)
	paths, err := filepath.Glob(filepath.Join(root, "internal", "gate", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	decisions := map[string]string{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		note := func(e ast.Expr) {
			if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				s, _ := strconv.Unquote(lit.Value)
				decisions[s] = fset.Position(lit.Pos()).String()
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for i, lhs := range n.Lhs {
					if sel, ok := lhs.(*ast.SelectorExpr); ok && sel.Sel.Name == "Decision" && i < len(n.Rhs) {
						note(n.Rhs[i])
					}
				}
			case *ast.KeyValueExpr:
				if key, ok := n.Key.(*ast.Ident); ok && (key.Name == "decision" || key.Name == "Decision") {
					note(n.Value)
				}
			case *ast.CallExpr:
				if fun, ok := n.Fun.(*ast.Ident); ok && fun.Name == "stop" && len(n.Args) > 0 {
					note(n.Args[0])
				}
			}
			return true
		})
	}
	if len(decisions) < 10 {
		t.Fatalf("read %d decisions of the gate: the guard reads too little", len(decisions))
	}
	for decision, at := range decisions {
		if _, ok := catalogue["stop."+decision]; !ok {
			t.Errorf("%s: the gate decides %q, and web/src/i18n/en.ts lacks stop.%s", at, decision, decision)
		}
	}
}
