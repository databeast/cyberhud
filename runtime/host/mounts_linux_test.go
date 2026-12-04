//go:build linux

package host

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/prometheus/procfs"
)

func TestUnescapeMount(t *testing.T) {
	cases := map[string]string{
		`/plain`:          "/plain",
		`/mnt/my\040disk`: "/mnt/my disk",
		`/a\011b`:         "/a\tb",
		`/back\134slash`:  `/back\slash`,
		`/bad\9zz`:        `/bad\9zz`, // not octal: kept verbatim
	}
	for in, want := range cases {
		if got := unescapeMount(in); got != want {
			t.Errorf("unescapeMount(%q) = %q, want %q", in, got, want)
		}
	}
}

// writeMountinfo builds a proc root whose self/mountinfo holds lines.
func writeMountinfo(t *testing.T, lines ...string) procfs.FS {
	t.Helper()
	proc := t.TempDir()
	if err := os.MkdirAll(filepath.Join(proc, "self"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proc, "self", "mountinfo"), []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := procfs.NewFS(proc)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// mi formats one mountinfo line.
func mi(id int, majmin, root, mountpoint, fstype, source string) string {
	return fmt.Sprintf("%d 1 %s %s %s rw,relatime shared:1 - %s %s rw", id, majmin, root, mountpoint, fstype, source)
}

func TestMountsFSReadsMountinfo(t *testing.T) {
	real1, real2, real3, real4, pseudo := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	spaced := filepath.Join(t.TempDir(), "my disk")
	if err := os.Mkdir(spaced, 0o755); err != nil {
		t.Fatal(err)
	}
	f := writeMountinfo(t,
		mi(20, "8:1", "/", real1, "ext4", "/dev/sda1"),
		mi(21, "8:1", "/", real1, "ext4", "/dev/sda1"), // same mountpoint again
		mi(22, "8:17", "/", real2, "ext4", "/dev/sdb1"),
		mi(23, "0:30", "/", pseudo, "tmpfs", "tmpfs"),
		mi(24, "8:1", "/", real3, "ext4", "/dev/sda1"),    // bind mount of sda1's root
		mi(25, "8:1", "/sub", real4, "ext4", "/dev/sda1"), // bind mount of a subdirectory
		mi(26, "8:33", "/", strings.ReplaceAll(spaced, " ", `\040`), "ext4", "/dev/sdc1"),
	)

	mounts, err := mountsFS(f, false)
	if err != nil {
		t.Fatalf("mountsFS(showAll=false): %v", err)
	}
	got := map[string]Mount{}
	for _, m := range mounts {
		got[m.Mountpoint] = m
	}
	want := []string{real1, real2, spaced}
	if len(mounts) != len(want) {
		t.Fatalf("got %d mounts, want %d (repeat, binds and tmpfs hidden): %+v", len(mounts), len(want), mounts)
	}
	for _, mp := range want {
		if _, ok := got[mp]; !ok {
			t.Errorf("mount %q missing from %+v", mp, mounts)
		}
	}
	if m := got[real1]; m.Dev != (DeviceID{Major: 8, Minor: 1}) || m.Device != "/dev/sda1" || m.Fstype != "ext4" || m.TotalBytes == 0 {
		t.Errorf("real1 = %+v", m)
	}

	mounts, err = mountsFS(f, true)
	if err != nil {
		t.Fatalf("mountsFS(showAll=true): %v", err)
	}
	if len(mounts) != len(want)+1 {
		t.Fatalf("got %d mounts, want %d (tmpfs shown)", len(mounts), len(want)+1)
	}
}

func TestMountsFSMissingMountinfo(t *testing.T) {
	f, err := procfs.NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mountsFS(f, false); err == nil {
		t.Fatal("expected an error for a missing mountinfo")
	}
}

func TestParseMajorMinor(t *testing.T) {
	cases := map[string]struct {
		want DeviceID
		ok   bool
	}{
		"179:2": {DeviceID{Major: 179, Minor: 2}, true},
		"0:30":  {DeviceID{Minor: 30}, true},
		"bad":   {DeviceID{}, false},
		"8:x":   {DeviceID{}, false},
		"":      {DeviceID{}, false},
	}
	for in, c := range cases {
		got, ok := parseMajorMinor(in)
		if got != c.want || ok != c.ok {
			t.Errorf("parseMajorMinor(%q) = %v, %v; want %v, %v", in, got, ok, c.want, c.ok)
		}
	}
}
