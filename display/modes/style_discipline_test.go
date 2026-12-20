package displaymodes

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

// frameclockPath is the region clock's package. A style never reads a clock:
// animated values arrive resolved in its view model, and a time-driven widget
// gets ctx.FrameTime(). (time.Now, time.Since and time.Until are banned from
// every mode package by TestModesKeepTimeDiscipline.)
const frameclockPath = "github.com/databeast/cyberhud/display/frameclock"

// widgetsPath is the widgets package, whose Framework puts a sprite at a
// depth reserved for the wallpaper and border decorations.
const widgetsPath = "github.com/databeast/cyberhud/display/widgets"

// TestStylesReadNoClock fails on a frameclock import in any styles package.
func TestStylesReadNoClock(t *testing.T) {
	walkModeSources(t, func(path string, file *ast.File, _ *token.FileSet) []string {
		if !inStylesPackage(path) {
			return nil
		}
		for _, imp := range file.Imports {
			if p, err := strconv.Unquote(imp.Path.Value); err == nil && p == frameclockPath {
				return []string{path + ": imports frameclock — a style takes its time from ctx.FrameTime()"}
			}
		}
		return nil
	})
}

// TestModesUseNoFrameworkDepth fails on a call to widgets.Framework from any
// display mode: the reserved depths belong to display/wallpaper and
// display/border, so nothing a mode draws can sort beneath the wallpaper or
// above the border.
func TestModesUseNoFrameworkDepth(t *testing.T) {
	walkModeSources(t, func(path string, file *ast.File, fset *token.FileSet) []string {
		name := importName(file, widgetsPath)
		if name == "" {
			return nil
		}
		var out []string
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Framework" {
				return true
			}
			if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == name {
				out = append(out, fset.Position(sel.Pos()).String()+": widgets.Framework — reserved for the wallpaper and border decorations")
			}
			return true
		})
		return out
	})
}

// inputPaths are the packages that name physical inputs or bind them. A mode
// knows nothing of inputs: it advertises actions, and the bindings that
// invoke them live outside it (Req 1.1, 1.3).
var inputPaths = []string{
	"github.com/databeast/cyberhud/hardware/input",
	"github.com/databeast/cyberhud/hardware/panels",
	"github.com/databeast/cyberhud/runtime/inputbindings",
}

// TestModesImportNoInputPackages fails on an import of a package that names
// a physical input from any display mode.
func TestModesImportNoInputPackages(t *testing.T) {
	walkModeSources(t, func(path string, file *ast.File, _ *token.FileSet) []string {
		var out []string
		for _, imp := range file.Imports {
			p, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				continue
			}
			for _, banned := range inputPaths {
				if p == banned || strings.HasPrefix(p, banned+"/") {
					out = append(out, path+": imports "+p+" — a mode advertises actions and knows nothing of inputs")
				}
			}
		}
		return out
	})
}

// walkModeSources parses every non-test Go file under the display modes and
// reports what check finds in each.
func walkModeSources(t *testing.T, check func(path string, file *ast.File, fset *token.FileSet) []string) {
	t.Helper()
	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "testdata", "snapshots":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly|parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		if importName(file, widgetsPath) != "" {
			// The Framework check needs the bodies, not just the imports.
			if file, err = parser.ParseFile(fset, path, nil, parser.SkipObjectResolution); err != nil {
				return err
			}
		}
		for _, v := range check(path, file, fset) {
			t.Error(v)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// inStylesPackage reports whether path lies in a styles package.
func inStylesPackage(path string) bool {
	for _, part := range strings.Split(filepath.ToSlash(filepath.Dir(path)), "/") {
		if part == "styles" {
			return true
		}
	}
	return false
}
