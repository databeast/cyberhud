package doccheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// styleFileName is a per-resolution style file's name.
var styleFileName = regexp.MustCompile(`^styles_\d+x\d+(_test)?\.go$`)

// TestModeFileLayout enforces the mode file rules in
// display/modes/CODINGSTYLE.md:
//   - in a styles package, a file named styles_* is a per-resolution file,
//     styles_<W>x<H>.go (core.go and <engine>.go take any other name);
//   - a mode's command file is cmd.go;
//   - no style code lives under a tests/ directory (a non-test file there
//     that imports display/style).
func TestModeFileLayout(t *testing.T) {
	modesDir := filepath.Join("..", "..", "display", "modes")
	err := filepath.Walk(modesDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if info.Name() == "snapshots" || info.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		name := info.Name()
		if !strings.HasSuffix(name, ".go") {
			return nil
		}
		rel, _ := filepath.Rel(modesDir, path)
		parts := strings.Split(filepath.ToSlash(rel), "/")
		if len(parts) < 2 {
			return nil // the shared root package
		}
		dir := parts[len(parts)-2]

		if dir == "styles" && strings.HasPrefix(name, "styles_") && !styleFileName.MatchString(name) {
			t.Errorf("%s: a styles_* file is a per-resolution file, styles_<W>x<H>.go", rel)
		}
		if len(parts) == 2 && !strings.HasSuffix(name, "_test.go") && name != "cmd.go" &&
			(strings.Contains(name, "command") || strings.Contains(name, "cmd")) {
			t.Errorf("%s: a mode's command file is cmd.go", rel)
		}
		if !strings.HasSuffix(name, "_test.go") && inTestsDir(parts) {
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if strings.Contains(string(b), `"github.com/databeast/cyberhud/display/style"`) {
				t.Errorf("%s: style code lives in the mode's styles package, not under tests/", rel)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// inTestsDir reports whether a path's directories include tests/.
func inTestsDir(parts []string) bool {
	for _, p := range parts[:len(parts)-1] {
		if p == "tests" {
			return true
		}
	}
	return false
}
