//go:build linux

package host

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUnescapeUdev(t *testing.T) {
	cases := map[string]string{
		"rootfs":        "rootfs",
		`My\x20Disk`:    "My Disk",
		`a\x2fb`:        "a/b",
		`bad\xzzescape`: `bad\xzzescape`, // not hex: kept verbatim
		`trailing\x2`:   `trailing\x2`,   // too short: kept verbatim
	}
	for in, want := range cases {
		if got := unescapeUdev(in); got != want {
			t.Errorf("unescapeUdev(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLabelsFrom(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"rootfs", "bootfs", `My\x20Disk`, "dangling"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	devs := map[string]DeviceID{
		"rootfs":     {Major: 179, Minor: 2},
		"bootfs":     {Major: 179, Minor: 1},
		`My\x20Disk`: {Major: 8, Minor: 1},
	}
	devOf := func(path string) (DeviceID, bool) {
		id, ok := devs[filepath.Base(path)]
		return id, ok
	}

	got := labelsFrom(dir, devOf)
	want := map[DeviceID]string{
		{Major: 179, Minor: 2}: "rootfs",
		{Major: 179, Minor: 1}: "bootfs",
		{Major: 8, Minor: 1}:   "My Disk",
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for id, label := range want {
		if got[id] != label {
			t.Errorf("label for %v = %q, want %q", id, got[id], label)
		}
	}
}

func TestLabelsFromMissingDir(t *testing.T) {
	if got := labelsFrom(filepath.Join(t.TempDir(), "nope"), nodeDeviceID); len(got) != 0 {
		t.Errorf("missing dir gave labels %v", got)
	}
}
