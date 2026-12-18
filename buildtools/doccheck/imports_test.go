package doccheck

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
)

const modulePath = "github.com/databeast/cyberhud/"

// importGraph maps each module package (path relative to the module root) to
// the module packages it imports directly, test files excluded.
type importGraph map[string][]string

var (
	importsOnce sync.Once
	imports     importGraph
	importsErr  string
)

// loadImports runs go list once per test binary; it is slow on a large tree.
func loadImports(t *testing.T) importGraph {
	t.Helper()
	importsOnce.Do(func() { imports, importsErr = listImports() })
	if importsErr != "" {
		t.Fatal(importsErr)
	}
	return imports
}

func listImports() (importGraph, string) {
	cmd := exec.Command("go", "list", "-f", `{{.ImportPath}} {{join .Imports " "}}`,
		"./display/...", "./hardware/...", "./runtime/...", "./internal/...", "./cmd/...", "./buildtools/...", "./examples/...")
	cmd.Dir = filepath.Join("..", "..")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, "go list: " + err.Error() + "\n" + stderr.String()
	}
	g := importGraph{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 0 {
			continue
		}
		pkg := strings.TrimPrefix(fields[0], modulePath)
		g[pkg] = nil
		for _, imp := range fields[1:] {
			if rel, ok := strings.CutPrefix(imp, modulePath); ok {
				g[pkg] = append(g[pkg], rel)
			}
		}
	}
	return g, ""
}

// under reports whether pkg is dir or inside it.
func under(pkg, dir string) bool {
	return pkg == dir || strings.HasPrefix(pkg, dir+"/")
}

// importRule forbids imports from packages under From of packages under To,
// except imports of packages under one of Except.
type importRule struct {
	From, To string
	Except   []string
	Why      string
}

// importRules are the forbidden edges of design.md section 3 (Req 33.6).
var importRules = []importRule{
	{From: "hardware", To: "display", Why: "hardware must not depend on display"},
	{From: "display/region", To: "runtime", Why: "the region engine must not depend on the runtime"},
	{From: "runtime", To: "display/modes/", Why: "the runtime reaches modes only through runtime ports"},
	{From: "cmd/cyberhudctl", To: "display", Why: "clients speak the console protocol only"},
	{From: "cmd/cyberhudctl", To: "runtime", Why: "clients speak the console protocol only"},
	{From: "cmd/cyberhudctl", To: "hardware", Except: []string{"hardware/panels", "hardware/panels/all"}, Why: "ctl may list panels (D11), nothing more"},
	{From: "cmd/cyberhudweb", To: "display", Why: "clients speak the console protocol only"},
	{From: "cmd/cyberhudweb", To: "runtime", Why: "clients speak the console protocol only"},
	{From: "cmd/cyberhudweb", To: "hardware", Why: "the web UI has no hardware access"},
}

// importAllowlist holds the forbidden edges that exist today, each with the
// requirement that removes it. An entry is "importer imported"; the importer
// may end in "/*" to cover every package directly under a directory. The gate
// fails on an entry that no longer matches anything, so the list only shrinks.
var importAllowlist = map[string]string{
	"hardware/driver/* display/surface/textlayout":        "Req 45/46: drivers return textlayout.TextHints",
	"hardware/panels/* display/style":                     "Req 45/46: panel packages register style aliases",
	"hardware/panels/pngpanel display/surface/textlayout": "Req 45/46: pngpanel returns textlayout.TextHints",
}

func allowlisted(importer, imported string) (string, bool) {
	if _, ok := importAllowlist[importer+" "+imported]; ok {
		return importer + " " + imported, true
	}
	dir := importer[:max(strings.LastIndex(importer, "/"), 0)]
	key := dir + "/* " + imported
	_, ok := importAllowlist[key]
	return key, ok
}

// TestImportGate fails on any import that design.md section 3 forbids
// (Req 33.6).
func TestImportGate(t *testing.T) {
	g := loadImports(t)
	used := map[string]bool{}
	var violations []string
	for pkg, imports := range g {
		for _, imp := range imports {
			for _, r := range importRules {
				if !under(pkg, r.From) || !(under(imp, r.To) || (strings.HasSuffix(r.To, "/") && strings.HasPrefix(imp, r.To))) {
					continue
				}
				excepted := false
				for _, e := range r.Except {
					excepted = excepted || imp == e
				}
				if excepted {
					continue
				}
				if key, ok := allowlisted(pkg, imp); ok {
					used[key] = true
					continue
				}
				violations = append(violations, pkg+" imports "+imp+": "+r.Why)
			}
		}
	}
	sort.Strings(violations)
	for _, v := range violations {
		t.Error(v)
	}
	for key, why := range importAllowlist {
		if !used[key] {
			t.Errorf("allowlist entry %q (%s) matches no import; delete it", key, why)
		}
	}
}

// mermaidNode matches a node definition such as REGION[display/region] or
// REGION[display/region<br/>engine]; the first line of the label is the
// package path the node stands for.
var mermaidNode = regexp.MustCompile(`^\s*([A-Za-z0-9_]+)\[([^\]<]+)`)

// mermaidEdge matches an edge A --> B.
var mermaidEdge = regexp.MustCompile(`^\s*([A-Za-z0-9_]+)\s*-->\s*([A-Za-z0-9_]+)\s*$`)

// TestArchitectureMapMatchesImports checks the component map in
// ghpages/docs/reference/architecture.md against the import graph (Req 33.5).
// Each node names a package directory and stands for every package under it
// that no more specific node claims. An edge A --> B must exist exactly when
// some package of A imports some package of B.
func TestArchitectureMapMatchesImports(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "ghpages", "docs", "reference", "architecture.md"))
	if err != nil {
		t.Fatal(err)
	}
	block, ok := firstMermaidBlock(string(data))
	if !ok {
		t.Fatal("architecture.md has no mermaid component map")
	}

	nodes := map[string]string{} // id -> package dir
	docEdges := map[[2]string]bool{}
	for _, line := range strings.Split(block, "\n") {
		if m := mermaidEdge.FindStringSubmatch(line); m != nil {
			docEdges[[2]string{m[1], m[2]}] = true
			continue
		}
		if m := mermaidNode.FindStringSubmatch(line); m != nil {
			nodes[m[1]] = strings.TrimSpace(m[2])
		}
	}
	for e := range docEdges {
		for _, id := range e {
			if _, ok := nodes[id]; !ok {
				t.Errorf("edge %s --> %s uses undefined node %s", e[0], e[1], id)
			}
		}
	}

	owner := func(pkg string) string {
		best, bestLen := "", -1
		for id, dir := range nodes {
			if under(pkg, dir) && len(dir) > bestLen {
				best, bestLen = id, len(dir)
			}
		}
		return best
	}
	g := loadImports(t)
	real := map[[2]string]bool{}
	for pkg, imports := range g {
		from := owner(pkg)
		if from == "" {
			continue
		}
		for _, imp := range imports {
			if to := owner(imp); to != "" && to != from {
				real[[2]string{from, to}] = true
			}
		}
	}

	var missing, extra []string
	for e := range real {
		if !docEdges[e] {
			missing = append(missing, "    "+e[0]+" --> "+e[1])
		}
	}
	for e := range docEdges {
		if !real[e] {
			extra = append(extra, "    "+e[0]+" --> "+e[1])
		}
	}
	sort.Strings(missing)
	sort.Strings(extra)
	if len(missing) > 0 {
		t.Errorf("architecture.md is missing these imports:\n%s", strings.Join(missing, "\n"))
	}
	if len(extra) > 0 {
		t.Errorf("architecture.md shows edges with no import behind them:\n%s", strings.Join(extra, "\n"))
	}
}

func firstMermaidBlock(doc string) (string, bool) {
	_, rest, ok := strings.Cut(doc, "```mermaid")
	if !ok {
		return "", false
	}
	block, _, ok := strings.Cut(rest, "```")
	return block, ok
}
