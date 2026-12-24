//go:build linux

package host

import (
	"os"
	"path/filepath"
	"testing"
)

// fakeProc builds a /proc with a tcp table naming socket inodes 12345 (port 22,
// all addresses) and 22222 (port 8080, loopback), and one process, pid 77 named
// sshd, that holds the first of them.
func fakeProc(t *testing.T) string {
	t.Helper()
	littleEndianOnly(t)
	root := t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(root, "net"), 0o755))
	must(os.WriteFile(filepath.Join(root, "net", "tcp"), []byte(tcpTable), 0o644))
	must(os.MkdirAll(filepath.Join(root, "77", "fd"), 0o755))
	must(os.WriteFile(filepath.Join(root, "77", "comm"), []byte("sshd\n"), 0o644))
	must(os.Symlink("socket:[12345]", filepath.Join(root, "77", "fd", "3")))
	must(os.Symlink("/dev/null", filepath.Join(root, "77", "fd", "0")))
	// A process the reader may not look into: no fd directory at all.
	must(os.MkdirAll(filepath.Join(root, "88"), 0o755))
	return root
}

func TestListenersNameTheProcessHoldingTheSocket(t *testing.T) {
	got, err := listenersAt(fakeProc(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d listeners, want 2: %+v", len(got), got)
	}
	if got[0].Port != 22 || got[0].Process != "sshd" {
		t.Errorf("port 22 listener = %+v, want process sshd", got[0])
	}
	if got[1].Port != 8080 || got[1].Process != "" {
		t.Errorf("port 8080 listener = %+v, want no process: nothing visible holds it", got[1])
	}
}

func TestListenersWithoutASocketTable(t *testing.T) {
	if _, err := listenersAt(t.TempDir()); err != ErrNoSockets {
		t.Fatalf("err = %v, want ErrNoSockets", err)
	}
}

func TestSocketInode(t *testing.T) {
	for target, want := range map[string]uint64{"socket:[12345]": 12345} {
		if got, ok := socketInode(target); !ok || got != want {
			t.Errorf("socketInode(%q) = %d, %v; want %d", target, got, ok, want)
		}
	}
	for _, target := range []string{"/dev/null", "pipe:[9]", "socket:[x]", "socket:[1"} {
		if _, ok := socketInode(target); ok {
			t.Errorf("socketInode(%q) accepted", target)
		}
	}
}
