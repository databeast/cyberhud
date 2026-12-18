// Package golden compares test output against checked-in golden files.
//
// A golden file holds the expected output of a test. Assert fails the test
// when the output differs. Running the tests with CYBERHUD_UPDATE_GOLDEN=1
// rewrites the golden files from the current output instead.
//
// Only test files import this package.
package golden

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// UpdateEnv is the environment variable that switches Assert from comparing
// to rewriting.
const UpdateEnv = "CYBERHUD_UPDATE_GOLDEN"

// Updating reports whether golden files are being rewritten.
func Updating() bool { return os.Getenv(UpdateEnv) == "1" }

// Assert compares got with the golden file at path. With CYBERHUD_UPDATE_GOLDEN=1
// it writes got to path instead.
func Assert(t testing.TB, path string, got []byte) {
	t.Helper()
	if Updating() {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("golden: create %s: %v", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatalf("golden: write %s: %v", path, err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("golden: read %s: %v (run with %s=1 to create it)", path, err, UpdateEnv)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("golden: %s differs from the current output (run with %s=1 to accept the change)\n%s",
			path, UpdateEnv, firstDiff(want, got))
	}
}

// diffContext is how many lines around the first difference firstDiff shows.
const diffContext = 3

// firstDiff describes where got first departs from want: the line number and
// a few lines of each side around it. A whole-file dump buries the change.
func firstDiff(want, got []byte) string {
	w := strings.Split(string(want), "\n")
	g := strings.Split(string(got), "\n")
	i := 0
	for i < len(w) && i < len(g) && w[i] == g[i] {
		i++
	}
	differing := 0
	for j := 0; j < max(len(w), len(g)); j++ {
		if j >= len(w) || j >= len(g) || w[j] != g[j] {
			differing++
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "first difference at line %d of %d differing lines (want %d lines, got %d)\n", i+1, differing, len(w), len(g))
	side := func(label string, lines []string) {
		b.WriteString("--- " + label + "\n")
		for j := max(0, i-diffContext); j < min(len(lines), i+diffContext+1); j++ {
			marker := "  "
			if j == i {
				marker = "> "
			}
			fmt.Fprintf(&b, "%s%4d | %s\n", marker, j+1, lines[j])
		}
	}
	side("want", w)
	side("got", g)
	return b.String()
}

// AssertJSON marshals v as indented JSON and compares it with the golden file
// at path.
func AssertJSON(t testing.TB, path string, v any) {
	t.Helper()
	got, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatalf("golden: marshal %s: %v", path, err)
	}
	Assert(t, path, append(got, '\n'))
}
