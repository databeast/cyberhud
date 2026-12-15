//go:build linux

package wayland

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
)

// cyberhud runs its own cage compositor on the display. cage needs an
// application to run and exits when it does, so it runs a placeholder that
// never opens a window; cyberhud then connects as a second client and its
// window is the only one on screen.
//
// The placeholder is cat reading a pipe cyberhud holds open; cage passes its
// stdin to its application unchanged. When cyberhud closes the pipe, or dies,
// cat sees end of file and exits, and cage exits after it. That chain covers
// a cyberhud crash without relying only on a signal reaching cage.
//
// cage is given a private XDG_RUNTIME_DIR, so the socket it creates there is
// the only one and cyberhud can find it without cage reporting its name.

const (
	// socketTimeout bounds how long cage may take to create its socket.
	socketTimeout = 10 * time.Second
	// stopTimeout is how long cage gets to exit after SIGTERM.
	stopTimeout = 3 * time.Second
	// tailLines is how much of cage's output is kept for error messages.
	tailLines = 20
)

// cageCommand builds the cage command. Tests replace it.
var cageCommand = func() (*exec.Cmd, error) {
	cage, err := exec.LookPath("cage")
	if err != nil {
		return nil, errors.New("wayland: cage is not installed (install it with: sudo apt install cage)")
	}
	cat, err := exec.LookPath("cat")
	if err != nil {
		return nil, fmt.Errorf("wayland: no cat binary for cage to run: %w", err)
	}
	return exec.Command(cage, "--", cat), nil
}

// cageProcess is a running cage that cyberhud started.
type cageProcess struct {
	cmd     *exec.Cmd
	dir     string
	hold    *os.File // write end of the placeholder's stdin; closing it ends cage
	done    chan struct{}
	waitErr error
	tail    *lineTail
}

// startCage launches cage and returns it with the path of its socket.
func startCage() (*cageProcess, string, error) {
	cmd, err := cageCommand()
	if err != nil {
		return nil, "", err
	}
	dir, err := os.MkdirTemp("", "cyberhud-wayland-")
	if err != nil {
		return nil, "", fmt.Errorf("wayland: create runtime directory: %w", err)
	}

	p := &cageProcess{cmd: cmd, dir: dir, done: make(chan struct{}), tail: &lineTail{max: tailLines}}
	base := cmd.Env
	if base == nil {
		base = os.Environ()
	}
	cmd.Env = cageEnv(base, dir)
	// A plain pipe rather than StdoutPipe: Wait would close StdoutPipe's read
	// end and lose cage's last lines, which are the ones that explain a crash.
	out, outW, err := os.Pipe()
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, "", err
	}
	cmd.Stdout = outW
	cmd.Stderr = outW
	holdR, holdW, err := os.Pipe()
	if err != nil {
		_ = out.Close()
		_ = outW.Close()
		_ = os.RemoveAll(dir)
		return nil, "", err
	}
	cmd.Stdin = holdR
	p.hold = holdW
	// If cyberhud dies without stopping cage, the kernel stops it, so cage
	// never outlives cyberhud holding the display.
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}

	started := make(chan error, 1)
	go func() {
		// Pdeathsig fires when the thread that started the child exits, not
		// the process, so that thread must live as long as cage does. This
		// goroutine keeps it locked until cage exits.
		runtime.LockOSThread()
		if err := cmd.Start(); err != nil {
			started <- err
			return
		}
		started <- nil
		p.waitErr = cmd.Wait()
		close(p.done)
	}()
	err = <-started
	// cage has its own copies of these ends. Ours would keep the output pipe
	// from ever reaching end of file, and the placeholder from ever seeing it.
	_ = outW.Close()
	_ = holdR.Close()
	if err != nil {
		_ = out.Close()
		_ = holdW.Close()
		_ = os.RemoveAll(dir)
		return nil, "", fmt.Errorf("wayland: start cage: %w", err)
	}
	go func() {
		p.tail.copyFrom(out)
		_ = out.Close()
	}()
	log.Printf("wayland: started cage (pid %d), runtime directory %s", cmd.Process.Pid, dir)

	socket, err := p.waitForSocket(socketTimeout)
	if err != nil {
		p.stop()
		return nil, "", err
	}
	return p, socket, nil
}

// cageEnv is cyberhud's environment for cage: a private runtime directory,
// and no inherited display, so cage drives the hardware instead of nesting
// inside another compositor.
func cageEnv(environ []string, dir string) []string {
	out := make([]string, 0, len(environ)+1)
	for _, kv := range environ {
		key, _, _ := strings.Cut(kv, "=")
		switch key {
		case "XDG_RUNTIME_DIR", "WAYLAND_DISPLAY", "WAYLAND_SOCKET", "DISPLAY":
			continue
		}
		out = append(out, kv)
	}
	return append(out, "XDG_RUNTIME_DIR="+dir)
}

// waitForSocket waits for cage to create its socket, or to exit trying.
func (p *cageProcess) waitForSocket(timeout time.Duration) (string, error) {
	deadline := time.After(timeout)
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		if path, ok := findSocket(p.dir); ok {
			return path, nil
		}
		select {
		case <-p.done:
			return "", fmt.Errorf("wayland: cage exited before it was ready (%v)%s", p.waitErr, p.tail.report())
		case <-deadline:
			return "", fmt.Errorf("wayland: cage did not create a socket within %s%s", timeout, p.tail.report())
		case <-tick.C:
		}
	}
}

// findSocket returns the Wayland socket in dir, if there is one.
func findSocket(dir string) (string, bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", false
	}
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, "wayland-") && !strings.HasSuffix(name, ".lock") && e.Type()&fs.ModeSocket != 0 {
			return filepath.Join(dir, name), true
		}
	}
	return "", false
}

// exitErr reports why cage stopped, or nil while it runs.
func (p *cageProcess) exitErr() error {
	select {
	case <-p.done:
		return fmt.Errorf("wayland: cage exited (%v)%s", p.waitErr, p.tail.report())
	default:
		return nil
	}
}

// stop ends cage and removes its runtime directory. Closing the placeholder's
// stdin lets cage shut down on its own; SIGTERM and then SIGKILL follow if it
// does not.
func (p *cageProcess) stop() {
	_ = p.hold.Close()
	select {
	case <-p.done:
	case <-time.After(stopTimeout):
		_ = p.cmd.Process.Signal(syscall.SIGTERM)
		select {
		case <-p.done:
		case <-time.After(stopTimeout):
			_ = p.cmd.Process.Kill()
			<-p.done
		}
	}
	_ = os.RemoveAll(p.dir)
}

// lineTail logs a process's output line by line and keeps the last lines for
// error messages.
type lineTail struct {
	mu    sync.Mutex
	max   int
	lines []string
}

func (t *lineTail) copyFrom(r io.Reader) {
	s := bufio.NewScanner(r)
	for s.Scan() {
		line := s.Text()
		log.Printf("cage: %s", line)
		t.mu.Lock()
		t.lines = append(t.lines, line)
		if len(t.lines) > t.max {
			t.lines = t.lines[len(t.lines)-t.max:]
		}
		t.mu.Unlock()
	}
}

// report returns the kept lines as an error-message suffix.
func (t *lineTail) report() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.lines) == 0 {
		return ""
	}
	return "; cage output:\n  " + strings.Join(t.lines, "\n  ")
}
