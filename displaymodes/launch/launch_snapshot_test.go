package launch_test

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/displaymodes/launch"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestLaunchStylePins guards the snapshot tests: launch has no sub-styles, so
// each style's own panel alone must select it.
func TestLaunchStylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "launch", launch.Registry())
}

// The run GIF shows one more line of the run log every linesEvery frames of
// runStep, then holds runHold frames on the exit status.
const (
	linesEvery = 8
	runHold    = 20
	runStep    = 100 * time.Millisecond
)

// snapshotMode is the launch snapshots: every style showing a finished
// script's output, each on at least a 128x128 panel (the tier catalog needs
// that much to build), and the script as it runs on a color panel as a GIF.
func snapshotMode() snapshot.Mode {
	styles := snapshot.FromRegistry(launch.Registry())
	for i := range styles {
		styles[i].Width = max(styles[i].Width, 128)
		styles[i].Height = max(styles[i].Height, 128)
	}
	return snapshot.Mode{
		ID:      "launch",
		Styles:  styles,
		Reset:   launch.ResetTestState,
		Prepare: func(snapshot.StyleInfo) func() { return launch.SeedTestState },
		GIFs: []snapshot.GIFSpec{{Style: "color-fast-240x240", Options: []snapshot.SnapshotOption{
			snapshot.WithFrameCount(launch.RunLogLenForTest()*linesEvery + runHold),
			snapshot.WithFrameInterval(runStep),
			snapshot.WithPreRender(func() { launch.SeedRunLogForTest(0) }),
			snapshot.WithBeforeFrame(func(n int) { launch.SeedRunLogForTest(n/linesEvery + 1) }),
		}}},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
