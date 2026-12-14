//go:build linux

package wayland

import (
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestHelperFakeCage is not a test: it is the fake cage the launcher tests
// run, by re-executing the test binary. It behaves like cage with a
// placeholder application: it creates its socket in XDG_RUNTIME_DIR, then
// runs until its stdin reaches end of file.
func TestHelperFakeCage(t *testing.T) {
	switch os.Getenv("FAKE_CAGE") {
	case "":
		return
	case "fail":
		os.Stderr.WriteString("[backend/session] Could not take control of session\n")
		os.Exit(1)
	}
	l, err := net.Listen("unix", filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), "wayland-0"))
	if err != nil {
		os.Exit(2)
	}
	defer l.Close()
	_, _ = io.Copy(io.Discard, os.Stdin)
	os.Exit(0)
}

func useFakeCage(t *testing.T, mode string) {
	t.Helper()
	old := cageCommand
	cageCommand = func() (*exec.Cmd, error) {
		cmd := exec.Command(os.Args[0], "-test.run=^TestHelperFakeCage$")
		cmd.Env = append(os.Environ(), "FAKE_CAGE="+mode)
		return cmd, nil
	}
	t.Cleanup(func() { cageCommand = old })
}

func TestStartCageFindsSocketAndStops(t *testing.T) {
	useFakeCage(t, "run")
	p, socket, err := startCage()
	if err != nil {
		t.Fatalf("startCage: %v", err)
	}
	if filepath.Dir(socket) != p.dir || filepath.Base(socket) != "wayland-0" {
		t.Errorf("socket = %q in dir %q", socket, p.dir)
	}
	if err := p.exitErr(); err != nil {
		t.Errorf("cage reported exited while running: %v", err)
	}
	start := time.Now()
	p.stop()
	if time.Since(start) >= stopTimeout {
		t.Error("cage did not exit when its stdin closed; stop fell back to signals")
	}
	if _, err := os.Stat(p.dir); !os.IsNotExist(err) {
		t.Errorf("runtime directory %s not removed", p.dir)
	}
}

func TestStartCageReportsEarlyExit(t *testing.T) {
	useFakeCage(t, "fail")
	_, _, err := startCage()
	if err == nil {
		t.Fatal("want an error when cage exits before creating its socket")
	}
	if !strings.Contains(err.Error(), "Could not take control of session") {
		t.Errorf("error does not include cage's output: %v", err)
	}
}

func TestCageEnvReplacesDisplayVariables(t *testing.T) {
	env := cageEnv([]string{
		"PATH=/bin", "XDG_RUNTIME_DIR=/run/user/1000", "WAYLAND_DISPLAY=wayland-1",
		"WAYLAND_SOCKET=3", "DISPLAY=:0", "HOME=/root",
	}, "/tmp/x")
	got := strings.Join(env, " ")
	if got != "PATH=/bin HOME=/root XDG_RUNTIME_DIR=/tmp/x" {
		t.Errorf("env = %q", got)
	}
}

func TestFindSocketIgnoresLockFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "wayland-0.lock"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := findSocket(dir); ok {
		t.Error("a lock file is not a socket")
	}
	l, err := net.Listen("unix", filepath.Join(dir, "wayland-0"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if p, ok := findSocket(dir); !ok || filepath.Base(p) != "wayland-0" {
		t.Errorf("findSocket = %q, %v", p, ok)
	}
}

func TestExistingDisplay(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", "")
	if _, ok, err := existingDisplay(); ok || err != nil {
		t.Error("unset WAYLAND_DISPLAY: want no display")
	}
	t.Setenv("WAYLAND_DISPLAY", "wayland-1")
	t.Setenv("XDG_RUNTIME_DIR", "/run/user/1000")
	if p, ok, _ := existingDisplay(); !ok || p != "/run/user/1000/wayland-1" {
		t.Errorf("got %q", p)
	}
	t.Setenv("WAYLAND_DISPLAY", "/tmp/sock")
	if p, _, _ := existingDisplay(); p != "/tmp/sock" {
		t.Errorf("absolute path: got %q", p)
	}
	t.Setenv("WAYLAND_DISPLAY", "wayland-1")
	t.Setenv("XDG_RUNTIME_DIR", "")
	if _, _, err := existingDisplay(); err == nil {
		t.Error("relative name without XDG_RUNTIME_DIR: want an error")
	}
}
