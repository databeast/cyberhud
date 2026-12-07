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

// timeReads are the time functions that read the wall clock. No display mode
// calls them: animation reads the hosting Region's frameclock.Clock, and real
// time of day comes from runtime/host.Now.
var timeReads = map[string]bool{
	"Now":   true,
	"Since": true,
	"Until": true,
}

// timeTimers schedule work against the wall clock. They are allowed only in
// data packages, whose samplers and receivers poll at real cadence regardless
// of animation speed. Animation and sequencing check deadlines on render.
var timeTimers = map[string]bool{
	"After":     true,
	"AfterFunc": true,
	"NewTicker": true,
	"NewTimer":  true,
	"Tick":      true,
}

// dataPackageDirs are the directory names that hold a mode's data
// acquisition: samplers, fetchers, and stream receivers.
var dataPackageDirs = map[string]bool{
	"source":  true,
	"content": true,
}

// TestModesKeepTimeDiscipline enforces how display modes may use time, so the
// region clock stays the single source of animation time.
func TestModesKeepTimeDiscipline(t *testing.T) {
	fset := token.NewFileSet()
	var violations []string

	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "frameclock", "testdata", "snapshots":
				// frameclock is the clock itself and must read real time.
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		timeName := importName(file, "time")
		if timeName == "" {
			return nil
		}
		inData := inDataPackage(path)

		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if !ok || pkg.Name != timeName {
				return true
			}
			name := sel.Sel.Name
			pos := fset.Position(call.Pos())
			switch {
			case timeReads[name]:
				violations = append(violations,
					pos.String()+": time."+name+" — use the region clock for animation, host.Now for time of day")
			case timeTimers[name] && !inData:
				violations = append(violations,
					pos.String()+": time."+name+" outside a data package — check a deadline against the region clock on render")
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range violations {
		t.Error(v)
	}
}

// importName returns the local name a file binds the given import path to,
// or "" when the file does not import it. Dot and blank imports are ignored.
func importName(file *ast.File, path string) string {
	for _, imp := range file.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil || p != path {
			continue
		}
		if imp.Name == nil {
			return filepath.Base(p)
		}
		if imp.Name.Name == "_" || imp.Name.Name == "." {
			return ""
		}
		return imp.Name.Name
	}
	return ""
}

// inDataPackage reports whether path lies under a data package directory.
func inDataPackage(path string) bool {
	for _, part := range strings.Split(filepath.ToSlash(filepath.Dir(path)), "/") {
		if dataPackageDirs[part] {
			return true
		}
	}
	return false
}
