package launch

import (
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/cmdutil"
	"github.com/databeast/cyberhud/display/modes/launch/source"
)

type Policy = source.Policy
type Snapshot = source.Snapshot

func DefaultPolicy() Policy { return source.DefaultPolicy() }

// PolicySnapshot returns the current launch policy.
func PolicySnapshot() Policy { return source.PolicySnapshot() }

// SetPolicy updates the launch policy. Changing the command restarts the
// process when the mode is active.
func SetPolicy(p Policy) { source.SetPolicy(p) }

// launchSnapshotter implements catalog.PolicySnapshotter for the launch mode.
type launchSnapshotter struct{}

func (launchSnapshotter) SnapshotPolicy() map[string]interface{} {
	return PolicySnapshot().ToMap()
}

func (launchSnapshotter) RestorePolicy(data map[string]interface{}) error {
	p := DefaultPolicy()
	if s, ok := data["command"].(string); ok {
		p.Command = s
	}
	if s, ok := data["on_exit"].(string); ok {
		p.OnExit = s
	}
	if n, ok := cmdutil.ToInt(data["restart_ms"]); ok {
		p.RestartMS = n
	}
	if n, ok := cmdutil.ToInt(data["lines"]); ok {
		p.MaxLines = n
	}
	SetPolicy(p)
	return nil
}

func init() {
	catalog.RegisterSnapshotter("launch", launchSnapshotter{})
}
