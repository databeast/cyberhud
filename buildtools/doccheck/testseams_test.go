package doccheck

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// seamRoots are the source trees whose production files the test-seam gate
// reads.
var seamRoots = []string{"display", "hardware", "runtime", "internal", "cmd", "buildtools", "examples"}

// isTestSeam reports whether name is a test-only identifier: one containing
// ForTest, or an exported one starting with Test.
func isTestSeam(name string) bool {
	if strings.Contains(name, "ForTest") {
		return true
	}
	return strings.HasPrefix(name, "Test") && len(name) > 4 && ast.IsExported(name)
}

// TestNoTestSeamsInProductionFiles fails on a function, method, type, var or
// const named as a test seam (ForTest, or exported Test*) in a non-test file
// outside internal/testkit. Test-only hooks belong in export_test.go or a
// package's own test files, so they never reach the binary (Req 17.5).
func TestNoTestSeamsInProductionFiles(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	for _, dir := range seamRoots {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, path)
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				if rel == "internal/testkit" || d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			for _, name := range declaredNames(f) {
				if isTestSeam(name.Name) {
					t.Errorf("%s:%d: %s is a test seam in a production file; move it to export_test.go or a _test.go file",
						rel, fset.Position(name.Pos()).Line, name.Name)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// isModeFixtureName reports whether name is a test fixture name that task 5.1
// moved out of display/modes production files: an exported Mock*, SetTest* or
// ResetTest* identifier.
func isModeFixtureName(name string) bool {
	if !ast.IsExported(name) {
		return false
	}
	return strings.HasPrefix(name, "Mock") ||
		strings.HasPrefix(name, "SetTest") ||
		strings.HasPrefix(name, "ResetTest")
}

// TestNoTestFixturesInModeProductionFiles fails when a non-test file under
// display/modes declares a Mock*, SetTest* or ResetTest* name, a package-level
// Seed or Reset function, or is named test_exports.go or test_helpers.go.
// Such fixtures belong in _test.go files (Req 10.3).
func TestNoTestFixturesInModeProductionFiles(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	err := filepath.WalkDir(filepath.Join(root, "display", "modes"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if d.Name() == "test_exports.go" || d.Name() == "test_helpers.go" {
			t.Errorf("%s: test fixture file in production code; move its contents to a _test.go file", rel)
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, name := range declaredNames(f) {
			if isModeFixtureName(name.Name) {
				t.Errorf("%s:%d: %s is a test fixture in a production file; move it to a _test.go file",
					rel, fset.Position(name.Pos()).Line, name.Name)
			}
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && fn.Recv == nil && (fn.Name.Name == "Seed" || fn.Name.Name == "Reset") {
				t.Errorf("%s:%d: package-level %s is a test fixture in a production file; move it to a _test.go file",
					rel, fset.Position(fn.Name.Pos()).Line, fn.Name.Name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// declaredNames is every top-level name f declares, methods included.
func declaredNames(f *ast.File) []*ast.Ident {
	var out []*ast.Ident
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			out = append(out, d.Name)
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					out = append(out, s.Name)
				case *ast.ValueSpec:
					out = append(out, s.Names...)
				}
			}
		}
	}
	return out
}
