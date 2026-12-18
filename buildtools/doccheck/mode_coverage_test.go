package doccheck

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TestModeCoverageCompleteness checks every registered display mode, the
// hardware test modes included, has its page (display-modes/<DocSlug>.md) on
// disk and in the mkdocs.yml navigation, and every navigation entry under
// display-modes/ exists on disk.
func TestModeCoverageCompleteness(t *testing.T) {
	projectRoot := filepath.Join("..", "..")
	docsDir := filepath.Join(projectRoot, "ghpages", "docs")
	nav := extractNavPages(t, filepath.Join(projectRoot, "ghpages", "mkdocs.yml"), `display-modes/[^\s]+\.md`)

	for page := range nav {
		if _, err := os.Stat(filepath.Join(docsDir, page)); os.IsNotExist(err) {
			t.Errorf("mkdocs.yml navigation lists %s, which does not exist", page)
		}
	}

	modes := userModes()
	if len(modes) == 0 {
		t.Fatal("no display modes registered")
	}
	for _, m := range modes {
		page := "display-modes/" + m.DocSlug() + ".md"
		if _, err := os.Stat(filepath.Join(docsDir, page)); os.IsNotExist(err) {
			t.Errorf("mode %q has no documentation page (expected %s)", m.ID, page)
		}
		if !nav[page] {
			t.Errorf("mode %q has no navigation entry in mkdocs.yml (expected %s)", m.ID, page)
		}
	}
}

// extractNavPages is the set of page paths in mkdocs.yml's nav section
// matching pattern. Other sections (exclude_docs globs, comments) name paths
// that are not pages.
func extractNavPages(t *testing.T, mkdocsPath, pattern string) map[string]bool {
	t.Helper()
	f, err := os.Open(mkdocsPath)
	if err != nil {
		t.Fatalf("cannot open mkdocs.yml: %v", err)
	}
	defer f.Close()

	re := regexp.MustCompile(pattern)
	topKey := regexp.MustCompile(`^[A-Za-z_]+:`)
	out := map[string]bool{}
	inNav := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if topKey.MatchString(line) {
			inNav = strings.HasPrefix(line, "nav:")
			continue
		}
		if !inNav {
			continue
		}
		if m := re.FindString(line); m != "" {
			out[m] = true
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("error reading mkdocs.yml: %v", err)
	}
	return out
}

// sortedKeys returns the keys of a map sorted alphabetically.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
