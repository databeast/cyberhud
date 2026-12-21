package cyberhudd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/hardware/panels"
)

const hpOverlay = "dtoverlay=vc4-kms-dpi-hyperpixel4"

func TestMissingBootLines(t *testing.T) {
	want := []string{hpOverlay}
	cases := []struct {
		name    string
		content string
		missing bool
	}{
		{"absent", "dtoverlay=vc4-kms-v3d\nmax_framebuffers=2\n", true},
		{"present", "dtoverlay=vc4-kms-v3d\n" + hpOverlay + "\n", false},
		{"present with params", "dtoverlay=vc4-kms-dpi-hyperpixel4,rotate=90\n", false},
		{"commented out", "#" + hpOverlay + "\n", true},
		{"under a board filter", "[cm4]\n" + hpOverlay + "\n[all]\n", true},
		{"under all after a filter", "[pi4]\narm_boost=1\n[all]\n" + hpOverlay + "\n", false},
		{"different overlay with the same prefix", "dtoverlay=vc4-kms-dpi-hyperpixel4sq\n", true},
		{"crlf line endings", "dtoverlay=vc4-kms-v3d\r\n" + hpOverlay + "\r\n", false},
	}
	for _, tc := range cases {
		got := missingBootLines(tc.content, want)
		if (len(got) == 1) != tc.missing {
			t.Errorf("%s: missing = %v, want missing=%v", tc.name, got, tc.missing)
		}
	}
}

func TestApplyBootConfigAddsBlockAndBacksUp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.txt")
	original := "dtoverlay=vc4-kms-v3d\n[cm4]\notg_mode=1" // no trailing newline, ends in a filter
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 14, 9, 30, 0, 0, time.UTC)

	added, backup, err := applyBootConfig(path, "pimoroni-hyperpixel-4.0", []string{hpOverlay}, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 1 || added[0] != hpOverlay {
		t.Errorf("added = %v", added)
	}
	if backup != path+".cyberhud-20261214-093000.bak" {
		t.Errorf("backup = %q", backup)
	}
	if b, _ := os.ReadFile(backup); string(b) != original {
		t.Errorf("backup holds %q, want the original", b)
	}

	got, _ := os.ReadFile(path)
	want := original + "\n\n# Added by cyberhud for the pimoroni-hyperpixel-4.0 display panel.\n[all]\n" + hpOverlay + "\n"
	if string(got) != want {
		t.Errorf("config.txt =\n%s\nwant\n%s", got, want)
	}
	if m := missingBootLines(string(got), []string{hpOverlay}); len(m) != 0 {
		t.Errorf("after apply, still missing %v", m)
	}

	// A second run changes nothing and writes no new backup.
	again, b2, err := applyBootConfig(path, "pimoroni-hyperpixel-4.0", []string{hpOverlay}, now.Add(time.Hour))
	if err != nil || len(again) != 0 || b2 != "" {
		t.Errorf("second apply: added %v, backup %q, err %v", again, b2, err)
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(after, got) {
		t.Error("second apply changed the file")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 2 {
		t.Errorf("directory holds %d files, want config.txt and one backup", len(entries))
	}
}

func TestRunBootConfigCheckAndApply(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.txt")
	if err := os.WriteFile(path, []byte("dtoverlay=vc4-kms-v3d\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	want := []string{hpOverlay}

	var out bytes.Buffer
	if err := runBootConfig(&out, "p", want, path, false); err != nil {
		t.Fatal(err)
	}
	if out.String() != hpOverlay+"\n" {
		t.Errorf("check printed %q", out.String())
	}

	out.Reset()
	if err := runBootConfig(&out, "p", want, path, true); err != nil {
		t.Fatal(err)
	}
	report := out.String()
	for _, s := range []string{`added "` + hpOverlay + `" to ` + path, "saved as " + path + ".cyberhud-", "reboot for the p panel to work"} {
		if !strings.Contains(report, s) {
			t.Errorf("apply report %q is missing %q", report, s)
		}
	}

	out.Reset()
	if err := runBootConfig(&out, "p", want, path, false); err != nil || out.Len() != 0 {
		t.Errorf("check after apply printed %q, err %v", out.String(), err)
	}
}

func TestRunBootConfigWithoutLinesOrFile(t *testing.T) {
	var out bytes.Buffer
	if err := runBootConfig(&out, "p", nil, "", true); err != nil || out.Len() != 0 {
		t.Errorf("panel with no boot config: printed %q, err %v", out.String(), err)
	}

	old := bootConfigPaths
	bootConfigPaths = []string{filepath.Join(t.TempDir(), "missing.txt")}
	t.Cleanup(func() { bootConfigPaths = old })
	if err := runBootConfig(&out, "p", []string{hpOverlay}, "", false); err != nil || out.String() != hpOverlay+"\n" {
		t.Errorf("check with no config.txt: printed %q, err %v", out.String(), err)
	}
	if err := runBootConfig(&out, "p", []string{hpOverlay}, "", true); err == nil {
		t.Error("apply with no config.txt: want an error")
	}
}

func TestHyperPixelDeclaresItsOverlay(t *testing.T) {
	def, err := panels.Get("pimoroni-hyperpixel-4.0")
	if err != nil {
		t.Fatal(err)
	}
	if len(def.BootConfig) != 1 || def.BootConfig[0] != hpOverlay {
		t.Errorf("BootConfig = %v", def.BootConfig)
	}
}
