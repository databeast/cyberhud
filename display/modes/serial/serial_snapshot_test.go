package serial_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/databeast/cyberhud/display/modes/serial"
	"github.com/databeast/cyberhud/display/modes/serial/tests"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
)

// snapshotOutputDir is the persistent directory where serial snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("snapshots")

// TestSerialStylePins guards the snapshot tests: serial has no sub-styles,
// so each style's own panel alone must select it.
func TestSerialStylePins(t *testing.T) {
	testsnapshot.AssertSubstylePins(t, "serial", serial.Registry())
}

// TestSerialPNGSnapshots enumerates all registered serial styles and renders
// a snapshot PNG for each through the full production pipeline using the
// snapshottest framework.
//
// Styles without explicit pixel dimensions (MinWidth/MinHeight == 0) use a
// standard 128×128 default since they are text-only styles with no dimensional
// constraints.
//

func TestSerialPNGSnapshots(t *testing.T) {
	styles := tests.SerialRegistryExported.Enumerate()
	if len(styles) == 0 {
		t.Fatal("serialRegistry contains zero styles")
	}

	// Ensure the output directory exists and is clean.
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

			// Use explicit dimensions from requirements, clamped to a minimum of
			// 128×128 to ensure the tier catalog can build successfully. Smaller
			// dimensions (e.g., 32×32) prevent any registered font from fitting
			// the width constraint, leaving the catalog zero-valued and causing
			// panics in resolveFaceFromCatalog.
			width := reqs.MinWidth
			height := reqs.MinHeight
			if width < 128 {
				width = 128
			}
			if height < 128 {
				height = 128
			}

			category := testsnapshot.CategoryForName(s.Name())

			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithDimensions(width, height),
				testsnapshot.WithMode("serial"),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithDisplayCategory(category),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(tests.ResetTestState),
				testsnapshot.WithPreRender(func() {
					tests.SeedTestState(s.Name())
				}),
			)

			testsnapshot.VerifyAll(t, pngPath, width, height)
		})
	}
}

// TestSerialGIFSnapshots records the console on the square median panel as
// the story's lines arrive (tests.StoryLines): normal telemetry, a motor
// stalling into a warning and a fault, and its recovery, one line every
// framesPerLine frames. Runs after the PNG test, which clears the snapshot
// directory.
func TestSerialGIFSnapshots(t *testing.T) {
	const framesPerLine = 15 // two lines a second at 33 ms frames
	const name = "color-fast-240x240"
	t.Cleanup(tests.ResetTestState)
	testsnapshot.RenderGIFSet(t, "serial", snapshotOutputDir,
		testsnapshot.SelectGIFStyles(tests.SerialRegistryExported.Enumerate(), name),
		testsnapshot.WithFrameCount(framesPerLine*(len(tests.StoryLines)+2)),
		testsnapshot.WithReset(tests.ResetTestState),
		testsnapshot.WithPreRender(func() { tests.SeedStoryState(name, 1) }),
		testsnapshot.WithBeforeFrame(func(frame int) {
			if frame > 0 && frame%framesPerLine == 0 {
				tests.SeedStoryState(name, 1+frame/framesPerLine)
			}
		}),
	)
}
