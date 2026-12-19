package tests

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const fontsImportPath = "github.com/databeast/cyberhud/display/surface/fonts"

// TestModesPickFontsThroughCatalogOrPin fails on any non-test code under
// display/modes that picks a font outside the region's catalog: a call to
// fonts.Get, List or ListAll, unless it is Get with a ...FontID
// selector argument (optionally wrapped in string(...)). It also fails on any
// NotePin call, which only display/style/fontpin may make. The testfonts mode
// shows every registered face and is exempt.
func TestModesPickFontsThroughCatalogOrPin(t *testing.T) {
	fset := token.NewFileSet()
	root := ".."
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" || d.Name() == "snapshots" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		if first, _, _ := strings.Cut(filepath.ToSlash(rel), "/"); first == "testfonts" {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, v := range fontPickViolations(file, fset) {
			t.Error(v)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// fontPickViolations lists what the font-pick gate forbids in one file.
func fontPickViolations(file *ast.File, fset *token.FileSet) []string {
	var out []string
	fontsNames := map[string]bool{}
	for _, imp := range file.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil || p != fontsImportPath {
			continue
		}
		name := "fonts"
		if imp.Name != nil {
			name = imp.Name.Name
		}
		fontsNames[name] = true
	}
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		pos := fset.Position(call.Pos()).String()
		if sel.Sel.Name == "NotePin" {
			out = append(out, pos+": NotePin — only display/style/fontpin records pins; use fontpin.Pin or fontpin.Families")
			return true
		}
		pkg, ok := sel.X.(*ast.Ident)
		if !ok || !fontsNames[pkg.Name] {
			return true
		}
		switch sel.Sel.Name {
		case "Get":
			if len(call.Args) == 1 && isFontIDArg(call.Args[0]) {
				return true
			}
			out = append(out, pos+": "+pkg.Name+".Get with an argument that is not a catalog FontID — use the catalog entry or fontpin.Pin")
		case "List", "ListAll":
			out = append(out, pos+": "+pkg.Name+"."+sel.Sel.Name+" picks a font outside the catalog — use the catalog entry or fontpin")
		}
		return true
	})
	return out
}

// isFontIDArg reports whether e is a selector ending in .FontID, optionally
// wrapped in string(...).
func isFontIDArg(e ast.Expr) bool {
	if c, ok := e.(*ast.CallExpr); ok && len(c.Args) == 1 {
		if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "string" {
			e = c.Args[0]
		}
	}
	s, ok := e.(*ast.SelectorExpr)
	return ok && s.Sel.Name == "FontID"
}
