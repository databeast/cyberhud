package source

import (
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// OnExit is what the mode does when the launched process ends.
type OnExit string

const (
	OnExitHold    OnExit = "hold"    // keep the last output and exit status on screen
	OnExitRestart OnExit = "restart" // start the process again after Restart
)

// OnExits is the on_exit codec.
var OnExits = policykit.Enum(OnExitHold, OnExitRestart)

// Policy controls the launched process and how much of its output is kept.
type Policy struct {
	Command  string        // executable path followed by its arguments (shell-style quoting)
	OnExit   OnExit        // OnExitHold or OnExitRestart
	Restart  time.Duration // delay before a restart when OnExit is OnExitRestart
	MaxLines int           // how many recent output lines to keep
}

const (
	DefaultRestart  = 2 * time.Second
	DefaultMaxLines = 100
)

// DefaultPolicy returns baseline launch behavior: no command, hold on exit.
func DefaultPolicy() Policy {
	return Policy{OnExit: OnExitHold, Restart: DefaultRestart, MaxLines: DefaultMaxLines}
}

// commandCodec is command: empty (nothing runs) or a command line that splits
// into an executable and arguments.
func commandCodec() policykit.Codec[string] {
	c := policykit.String(func(v string) string {
		if v == "" {
			return ""
		}
		if _, err := Split(v); err != nil {
			return "invalid command: " + err.Error()
		}
		return ""
	})
	c.Usage = "path [args...]"
	c.Normalize = func(v, _ string) string { return strings.TrimSpace(v) }
	return c
}

// linesCodec is lines: at least 1; a stored value below it is the default.
func linesCodec() policykit.Codec[int] {
	c := policykit.IntMin(1)
	c.Normalize = func(v, def int) int {
		if v < 1 {
			return def
		}
		return v
	}
	return c
}

// Keys is the policy's declaration.
var Keys = []policykit.Key[Policy]{
	policykit.Field("command", commandCodec(), func(p *Policy) *string { return &p.Command },
		"Executable path followed by its arguments (shell-style quoting). Runs while the mode is active."),
	policykit.Field("on_exit", OnExits, func(p *Policy) *OnExit { return &p.OnExit },
		"What to do when the process ends: keep its output on screen, or start it again."),
	policykit.Field("restart_ms", policykit.DurationMSAtLeast(time.Millisecond), func(p *Policy) *time.Duration { return &p.Restart },
		"Milliseconds to wait before restarting when on_exit is restart."),
	policykit.Field("lines", linesCodec(), func(p *Policy) *int { return &p.MaxLines },
		"How many recent output lines to keep."),
}
