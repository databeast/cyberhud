package launch_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/databeast/cyberhud/display/modes/launch"
	"github.com/databeast/cyberhud/display/modes/launch/tests"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
)

// snapshotOutputDir is the directory where launch snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("snapshots")

// TestLaunchStylePins guards the snapshot tests: launch has no sub-styles, so
// each style's own panel alone must select it.
func TestLaunchStylePins(t *testing.T) {
	testsnapshot.AssertSubstylePins(t, "launch", launch.Registry())
}

// TestLaunchPNGSnapshots renders a snapshot PNG for every registered launch
// style through the production pipeline, showing a failed build's output.
func TestLaunchPNGSnapshots(t *testing.T) {
	styles := tests.LaunchRegistryExported.Enumerate()
	if len(styles) == 0 {
		t.Fatal("launchRegistry contains zero styles")
	}
	if err := os.RemoveAll(snapshotOutputDir); err != nil {
		t.Fatalf("failed to clean snapshot output directory: %v", err)
	}
	if err := os.MkdirAll(snapshotOutputDir, 0o755); err != nil {
		t.Fatalf("failed to create snapshot output directory: %v", err)
	}

	for _, s := range styles {
		s := s
		t.Run(s.Name(), func(t *testing.T) {
			reqs := s.Requirements()
			// The tier catalog needs at least 128x128 to build.
			width := max(reqs.MinWidth, 128)
			height := max(reqs.MinHeight, 128)

			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithDimensions(width, height),
				testsnapshot.WithMode("launch"),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithDisplayCategory(testsnapshot.CategoryForName(s.Name())),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(tests.ResetTestState),
				testsnapshot.WithPreRender(tests.SeedTestState),
			)
			testsnapshot.VerifyAll(t, pngPath, width, height)
		})
	}
}
