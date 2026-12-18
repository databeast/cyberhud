package doccheck

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// TestPanelCoverageCompleteness checks every registered panel has its page
// (getting-started/<DocPage>.md) on disk and in the mkdocs.yml navigation.
func TestPanelCoverageCompleteness(t *testing.T) {
	projectRoot := filepath.Join("..", "..")
	docsDir := filepath.Join(projectRoot, "ghpages", "docs")
	nav := extractNavPages(t, filepath.Join(projectRoot, "ghpages", "mkdocs.yml"), `getting-started/[^\s]+\.md`)

	all := allPanels()
	if len(all) == 0 {
		t.Fatal("no panels registered")
	}
	for _, p := range all {
		page := "getting-started/" + p.DocPage() + ".md"
		if _, err := os.Stat(filepath.Join(docsDir, page)); os.IsNotExist(err) {
			t.Errorf("panel %q has no documentation page (expected %s)", p.Name, page)
		}
		if !nav[page] {
			t.Errorf("panel %q has no navigation entry in mkdocs.yml (expected %s)", p.Name, page)
		}
	}
}

// notModes are the display/modes subdirectories that are not modes: shared
// code the modes build on, and the package that registers them all.
var notModes = map[string]bool{
	"all":        true, // registers every mode
	"attractkit": true, // the attract-mode kit
	"modekit":    true, // mode-logic helpers
	"tests":      true, // cross-mode gates
}

// TestUnclassifiedDirectoryDetection checks every display/modes subdirectory
// holding Go source is a mode that display/modes/all registers, or one of
// notModes. A new mode left out of all.go never reaches the daemon.
func TestUnclassifiedDirectoryDetection(t *testing.T) {
	modesDir := filepath.Join("..", "..", "display", "modes")
	registered := allImports(t, filepath.Join(modesDir, "all", "all.go"))

	entries, err := os.ReadDir(modesDir)
	if err != nil {
		t.Fatalf("cannot read display/modes: %v", err)
	}
	var unclassified []string
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || notModes[name] || registered[name] || !hasGoSource(t, filepath.Join(modesDir, name)) {
			continue
		}
		unclassified = append(unclassified, name)
	}
	sort.Strings(unclassified)
	for _, dir := range unclassified {
		t.Errorf("display/modes/%s holds Go source but display/modes/all does not import it and it is not in notModes", dir)
	}
	for dir := range registered {
		if notModes[dir] {
			t.Errorf("display/modes/all imports %s, which notModes lists as not a mode", dir)
		}
	}
}

// allImports is the display/modes subdirectories the file at path imports.
func allImports(t *testing.T, path string) map[string]bool {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	const prefix = modulePath + "display/modes/"
	out := map[string]bool{}
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			t.Fatalf("%s: bad import path %s", path, imp.Path.Value)
		}
		if rest, ok := strings.CutPrefix(p, prefix); ok && !strings.Contains(rest, "/") {
			out[rest] = true
		}
	}
	return out
}

// hasGoSource reports whether dir directly holds a non-test Go file.
func hasGoSource(t *testing.T, dir string) bool {
	t.Helper()
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("cannot read %s: %v", dir, err)
	}
	for _, f := range files {
		n := f.Name()
		if !f.IsDir() && strings.HasSuffix(n, ".go") && !strings.HasSuffix(n, "_test.go") {
			return true
		}
	}
	return false
}
