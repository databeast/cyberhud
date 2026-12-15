package launch

import (
	"github.com/databeast/cyberhud/display/modes/launch/source"
	"github.com/databeast/cyberhud/display/style"
)

// Registry exposes the style registry to the snapshot tests.
func Registry() *style.StyleRegistry[source.Snapshot, source.Policy] { return launchRegistry }

// SetSnapshotForTest installs a fixed output state without starting a process.
func SetSnapshotForTest(s Snapshot, p Policy) { source.SetSnapshotForTest(s, p) }

// ResetForTest stops any process and clears the mode's state.
func ResetForTest() { source.ResetForTest() }
