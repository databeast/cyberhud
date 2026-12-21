package doccheck

import (
	"bufio"
	"bytes"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// libraryOwners names the one package allowed to import each third-party
// rendering library (or any sub-package of it).
var libraryOwners = map[string]string{
	"github.com/fogleman/gg":     "display/widgets/ggrender",
	"github.com/srwiley/oksvg":   "display/widgets/svgrender",
	"github.com/srwiley/rasterx": "display/widgets/svgrender",
}

// TestThirdPartyRenderLibrariesAreIsolated fails on any non-test package that
// imports a listed rendering library other than its owner. Test files are not
// checked, since go list's .Imports excludes them.
func TestThirdPartyRenderLibrariesAreIsolated(t *testing.T) {
	cmd := exec.Command("go", "list", "-f", `{{.ImportPath}} {{join .Imports " "}}`, "./...")
	cmd.Dir = filepath.Join("..", "..")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, stderr.String())
	}
	var violations []string
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 0 {
			continue
		}
		pkg := strings.TrimPrefix(fields[0], modulePath)
		for _, imp := range fields[1:] {
			for lib, owner := range libraryOwners {
				if under(imp, lib) && pkg != owner {
					violations = append(violations, pkg+" imports "+imp+"; only "+owner+" may import "+lib)
				}
			}
		}
	}
	sort.Strings(violations)
	for _, v := range violations {
		t.Error(v)
	}
}
