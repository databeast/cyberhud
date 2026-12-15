package source

import (
	"fmt"
	"strings"

	"github.com/databeast/cyberhud/display/catalog"
)

// OnExit values: what the mode does when the launched process ends.
const (
	OnExitHold    = "hold"    // keep the last output and exit status on screen
	OnExitRestart = "restart" // start the process again after RestartMS
)

// Policy controls the launched process and how much of its output is kept.
type Policy struct {
	Command   string // executable path followed by its arguments (shell-style quoting)
	OnExit    string // OnExitHold or OnExitRestart
	RestartMS int    // delay before a restart when OnExit is OnExitRestart
	MaxLines  int    // how many recent output lines to keep
}

const (
	DefaultRestartMS = 2000
	DefaultMaxLines  = 100
)

// DefaultPolicy returns baseline launch behavior: no command, hold on exit.
func DefaultPolicy() Policy {
	return Policy{OnExit: OnExitHold, RestartMS: DefaultRestartMS, MaxLines: DefaultMaxLines}
}

// AllowedOnExit lists the valid on_exit values.
var AllowedOnExit = []string{OnExitHold, OnExitRestart}

func (p Policy) Options() []catalog.OptionDefinition {
	return []catalog.OptionDefinition{
		{Key: "command", Type: "string", Summary: "Executable path followed by its arguments (shell-style quoting). Runs while the mode is active.", Default: ""},
		{Key: "on_exit", Type: "string", Summary: "What to do when the process ends: keep its output on screen, or start it again.", Default: "hold", Allowed: AllowedOnExit},
		{Key: "restart_ms", Type: "int", Summary: "Milliseconds to wait before restarting when on_exit is restart.", Default: "2000"},
		{Key: "lines", Type: "int", Summary: "How many recent output lines to keep.", Default: "100"},
	}
}

func (p Policy) Fingerprint() string {
	return fmt.Sprintf("%s|%s|%d|%d", p.Command, p.OnExit, p.RestartMS, p.MaxLines)
}

func (p Policy) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"command":    p.Command,
		"on_exit":    p.OnExit,
		"restart_ms": p.RestartMS,
		"lines":      p.MaxLines,
	}
}

// NormalizePolicy applies source-owned defaults to unset or invalid fields.
func NormalizePolicy(p Policy) Policy {
	d := DefaultPolicy()
	p.Command = strings.TrimSpace(p.Command)
	p.OnExit = strings.ToLower(strings.TrimSpace(p.OnExit))
	if p.OnExit != OnExitHold && p.OnExit != OnExitRestart {
		p.OnExit = d.OnExit
	}
	if p.RestartMS <= 0 {
		p.RestartMS = d.RestartMS
	}
	if p.MaxLines <= 0 {
		p.MaxLines = d.MaxLines
	}
	return p
}
