//go:build linux

package host

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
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

func TestMountsFromReadsMountTable(t *testing.T) {
	real1 := t.TempDir()
	real2 := t.TempDir()
	pseudo := t.TempDir()

	table := filepath.Join(t.TempDir(), "mounts")
	content := fmt.Sprintf("devA %s ext4 rw 0 0\n", real1) +
		fmt.Sprintf("devA %s ext4 rw 0 0\n", real1) + // duplicate mountpoint
		fmt.Sprintf("devB %s ext4 rw 0 0\n", real2) +
		fmt.Sprintf("tmpfs %s tmpfs rw 0 0\n", pseudo) +
		"short line\n"
	if err := os.WriteFile(table, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	mounts, err := mountsFrom(table, false)
	if err != nil {
		t.Fatalf("mountsFrom(showAll=false): %v", err)
	}
	if len(mounts) != 2 {
		t.Fatalf("got %d mounts, want 2 (duplicate and tmpfs hidden): %+v", len(mounts), mounts)
	}
	for _, m := range mounts {
		if m.TotalBytes == 0 || m.Fstype != "ext4" {
			t.Errorf("unexpected mount %+v", m)
		}
	}

	mounts, err = mountsFrom(table, true)
	if err != nil {
		t.Fatalf("mountsFrom(showAll=true): %v", err)
	}
	if len(mounts) != 3 {
		t.Fatalf("got %d mounts, want 3 (tmpfs shown)", len(mounts))
	}
}

func TestMountsFromMissingTable(t *testing.T) {
	if _, err := mountsFrom(filepath.Join(t.TempDir(), "nope"), false); err == nil {
		t.Fatal("expected an error for a missing mount table")
	}
}
