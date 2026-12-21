package launch_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/launch"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestLaunchStylePins guards the snapshot tests: launch has no sub-styles, so
// each style's own panel alone must select it.
func TestLaunchStylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "launch", launch.Registry())
}

// TestSnapshotsPNG renders every launch style showing a failed build's
// output, each on at least a 128x128 panel: the tier catalog needs that
// much to build.
func TestSnapshotsPNG(t *testing.T) {
	styles := snapshot.FromRegistry(launch.Registry())
	for i := range styles {
		styles[i].Width = max(styles[i].Width, 128)
		styles[i].Height = max(styles[i].Height, 128)
	}
	snapshot.Run(t, snapshot.Mode{
		ID:      "launch",
		Styles:  styles,
		Reset:   launch.ResetTestState,
		Prepare: func(snapshot.StyleInfo) func() { return launch.SeedTestState },
	})
}
