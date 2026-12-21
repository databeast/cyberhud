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

// modesPrefix is the import path every display mode lives under.
const modesPrefix = "github.com/databeast/cyberhud/display/modes/"

// shared are the packages under display/modes that are not modes: any mode
// may import them.
var shared = map[string]bool{
	"all": true, "attractkit": true, "modekit": true, "tests": true,
}

// TestModesReadNoHostDirectly is the host-read gate: a display mode reads the
// machine only through runtime/host. It fails on any of these in a mode's
// non-test code: a "/proc/" or "/sys/" string literal, os.Hostname or
// net.Interfaces, an mdlayher/wifi import, or an import of another mode's
// package.
func TestModesReadNoHostDirectly(t *testing.T) {
	fset := token.NewFileSet()
	root := ".."
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		parts := strings.Split(filepath.ToSlash(rel), "/")
		if d.IsDir() {
			if d.Name() == "testdata" || d.Name() == "snapshots" || (len(parts) == 1 && shared[parts[0]]) {
				return filepath.SkipDir
			}
			return nil
		}
		if len(parts) < 2 || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil // the shared root package, or not mode source
		}
		mode := parts[0]
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, v := range hostReadViolations(file, fset, mode) {
			t.Error(v)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// hostReadViolations lists what the gate forbids in one file of mode.
func hostReadViolations(file *ast.File, fset *token.FileSet, mode string) []string {
	var out []string
	names := map[string]string{} // local import name -> path
	for _, imp := range file.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		pos := fset.Position(imp.Pos()).String()
		if p == "github.com/mdlayher/wifi" {
			out = append(out, pos+": imports mdlayher/wifi — use host.Wifi")
		}
		if rest, ok := strings.CutPrefix(p, modesPrefix); ok {
			other, _, _ := strings.Cut(rest, "/")
			if other != mode && !shared[other] {
				out = append(out, pos+": imports mode "+other+" — a mode reads only its own packages and shared ones")
			}
		}
		name := p[strings.LastIndex(p, "/")+1:]
		if imp.Name != nil {
			name = imp.Name.Name
		}
		names[name] = p
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.BasicLit:
			if x.Kind == token.STRING && (strings.Contains(x.Value, "/proc/") || strings.Contains(x.Value, "/sys/")) {
				out = append(out, fset.Position(x.Pos()).String()+": "+x.Value+" — host reads go through runtime/host")
			}
		case *ast.SelectorExpr:
			pkg, ok := x.X.(*ast.Ident)
			if !ok {
				return true
			}
			switch {
			case names[pkg.Name] == "os" && x.Sel.Name == "Hostname":
				out = append(out, fset.Position(x.Pos()).String()+": os.Hostname — use host.Hostname")
			case names[pkg.Name] == "net" && x.Sel.Name == "Interfaces":
				out = append(out, fset.Position(x.Pos()).String()+": net.Interfaces — use host.IPv4s")
			}
		}
		return true
	})
	return out
}
