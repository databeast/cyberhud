package source

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"time"
)

// waitDelay bounds how long Wait lingers for output pipes to drain after the
// process is killed.
const waitDelay = 2 * time.Second

// launcher is the launched process and its output. The mode's instances share
// one: the process runs while at least one region has the mode active.
type launcher struct {
	sync.Mutex
	policy  Policy
	lines   []Line
	seq     uint64
	refs    int    // regions that currently have the mode active
	gen     uint64 // identifies the current run; output from older runs is dropped
	running bool
	cancel  context.CancelFunc
}

var state = &launcher{policy: DefaultPolicy()}

// PolicySnapshot returns the current policy.
func PolicySnapshot() Policy {
	state.Lock()
	defer state.Unlock()
	return state.policy
}

// SetPolicy applies a policy. Changing the command while the mode is active
// restarts the process with the new command.
func SetPolicy(p Policy) {
	state.Lock()
	defer state.Unlock()
	p = NormalizePolicy(p)
	prev := state.policy
	state.policy = p
	state.trimLocked()
	state.seq++
	if state.refs > 0 && prev.Command != p.Command {
		state.stopLocked()
		state.lines = nil
		state.startLocked()
	}
}

// Activate records a region entering the mode. The first one starts the process.
func Activate() {
	state.Lock()
	defer state.Unlock()
	state.refs++
	if state.refs == 1 {
		state.startLocked()
	}
}

// Deactivate records a region leaving the mode. The last one stops the process
// and discards its output.
func Deactivate() {
	state.Lock()
	defer state.Unlock()
	if state.refs == 0 {
		return
	}
	state.refs--
	if state.refs == 0 {
		state.stopLocked()
		state.lines = nil
		state.seq++
	}
}

// Clear discards the buffered output.
func Clear() {
	state.Lock()
	defer state.Unlock()
	state.lines = nil
	state.seq++
}

// SnapshotNow returns the current process state and output.
func SnapshotNow() Snapshot {
	state.Lock()
	defer state.Unlock()
	return Snapshot{
		Sequence: state.seq,
		Command:  state.policy.Command,
		Running:  state.running,
		Lines:    append([]Line(nil), state.lines...),
	}
}

func (l *launcher) trimLocked() {
	if n := len(l.lines) - l.policy.MaxLines; n > 0 {
		l.lines = append([]Line(nil), l.lines[n:]...)
	}
}

func (l *launcher) appendLocked(text string, kind Kind) {
	l.lines = append(l.lines, Line{Text: text, Kind: kind})
	l.trimLocked()
	l.seq++
}

// startLocked launches the configured command. It does nothing when no command
// is set or no region is active.
func (l *launcher) startLocked() {
	if l.refs == 0 || l.policy.Command == "" {
		return
	}
	argv, err := Split(l.policy.Command)
	if err != nil || len(argv) == 0 {
		msg := "empty command"
		if err != nil {
			msg = err.Error()
		}
		l.appendLocked("[bad command: "+Sanitize(msg)+"]", KindStatus)
		return
	}
	l.gen++
	gen := l.gen
	if l.cancel != nil {
		l.cancel() // release the finished run's context
	}
	ctx, cancel := context.WithCancel(context.Background())
	l.cancel = cancel
	l.running = true
	l.seq++
	go l.run(ctx, gen, argv)
}

// stopLocked kills the current run, if any, and orphans its goroutines so they
// cannot touch the buffer again.
func (l *launcher) stopLocked() {
	if l.cancel != nil {
		l.cancel()
		l.cancel = nil
	}
	l.gen++
	l.running = false
}

// run executes one process to completion, then applies the on_exit policy.
func (l *launcher) run(ctx context.Context, gen uint64, argv []string) {
	status := l.execute(ctx, gen, argv)

	l.Lock()
	if l.gen != gen {
		l.Unlock()
		return
	}
	l.running = false
	l.appendLocked(status, KindStatus)
	restart := l.policy.OnExit == OnExitRestart && l.refs > 0
	delay := time.Duration(l.policy.RestartMS) * time.Millisecond
	l.Unlock()
	if !restart {
		return
	}

	select {
	case <-ctx.Done():
		return
	case <-time.After(delay):
	}
	l.Lock()
	defer l.Unlock()
	if l.gen == gen && l.refs > 0 {
		l.startLocked()
	}
}

// execute runs argv, streaming its output into the buffer, and returns the
// status line describing how it ended.
func (l *launcher) execute(ctx context.Context, gen uint64, argv []string) string {
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	isolate(cmd)
	cmd.WaitDelay = waitDelay
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return failed(err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return failed(err)
	}
	if err := cmd.Start(); err != nil {
		return failed(err)
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); l.pump(gen, stdout, KindOut) }()
	go func() { defer wg.Done(); l.pump(gen, stderr, KindErr) }()
	wg.Wait()
	err = cmd.Wait()

	var exit *exec.ExitError
	switch {
	case err == nil:
		return "[exit 0]"
	case errors.As(err, &exit):
		if code := exit.ExitCode(); code >= 0 {
			return fmt.Sprintf("[exit %d]", code)
		}
		return "[" + Sanitize(exit.ProcessState.String()) + "]"
	default:
		return failed(err)
	}
}

func failed(err error) string {
	return "[failed: " + Sanitize(err.Error()) + "]"
}

// pump reads r a line at a time into the buffer until it closes. A line longer
// than the read buffer is delivered in pieces.
func (l *launcher) pump(gen uint64, r io.Reader, kind Kind) {
	br := bufio.NewReaderSize(r, 4096)
	for {
		chunk, err := br.ReadSlice('\n')
		if len(chunk) > 0 {
			text := string(chunk)
			for len(text) > 0 && (text[len(text)-1] == '\n') {
				text = text[:len(text)-1]
			}
			l.add(gen, Sanitize(text), kind)
		}
		if err != nil && !errors.Is(err, bufio.ErrBufferFull) {
			return
		}
	}
}

func (l *launcher) add(gen uint64, text string, kind Kind) {
	l.Lock()
	defer l.Unlock()
	if l.gen != gen {
		return
	}
	l.appendLocked(text, kind)
}
