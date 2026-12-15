package gpio_control

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/databeast/cyberhud/display/modes/gpio_control/source"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/display/style"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

// TestGpioControlSubstylePins guards the snapshot tests: pinning a style's
// sub-style on its own panel must select that style.
func TestGpioControlSubstylePins(t *testing.T) {
	testsnapshot.AssertSubstylePins(t, "gpio-control", gpioControlRegistry)
}

// mockSnapshotter implements source.Snapshotter for test injection.
type mockSnapshotter struct {
	pins []gpiomgr.PinState
}

func (m *mockSnapshotter) Snapshot() []gpiomgr.PinState {
	return m.pins
}

// snapshotOutputDir is the persistent directory where gpio_control snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("snapshots")


// testGpioPins returns a deterministic set of 8 GPIO pins for snapshot rendering.
// Includes: 3 ModeOutput+HIGH, 2 ModeOutput+LOW, 3 ModeInput — satisfying
// Requirement 6.2 (≥2 output HIGH, ≥2 output LOW, ≥1 input).
func testGpioPins() []gpiomgr.PinState {
	return []gpiomgr.PinState{
		{Number: 4, Name: "GPIO4", Mode: gpiomgr.ModeOutput, Level: true},
		{Number: 17, Name: "GPIO17", Mode: gpiomgr.ModeOutput, Level: false},
		{Number: 27, Name: "GPIO27", Mode: gpiomgr.ModeInput, Level: true},
		{Number: 22, Name: "GPIO22", Mode: gpiomgr.ModeOutput, Level: true},
		{Number: 5, Name: "GPIO5", Mode: gpiomgr.ModeInput, Level: false},
		{Number: 6, Name: "GPIO6", Mode: gpiomgr.ModeOutput, Level: false},
		{Number: 13, Name: "GPIO13", Mode: gpiomgr.ModeOutput, Level: true},
		{Number: 19, Name: "GPIO19", Mode: gpiomgr.ModeInput, Level: true},
	}
}

// TestGpioControlPNGSnapshots exercises all registered gpio_control styles and runs
// a subtest for each, deriving render dimensions from SurfaceRequirements and display
// category from the style name prefix.
//
// Output PNGs are written to snapshots/.
func TestGpioControlPNGSnapshots(t *testing.T) {
	// Ensure the output directory exists and is clean.
	if err := os.RemoveAll(snapshotOutputDir); err != nil {
		t.Fatalf("failed to clean snapshot output directory: %v", err)
	}
	if err := os.MkdirAll(snapshotOutputDir, 0o755); err != nil {
		t.Fatalf("failed to create snapshot output directory: %v", err)
	}

	styles := Registry().Enumerate()
	if len(styles) == 0 {
		t.Fatal("gpioControlRegistry contains zero styles")
	}

	pins := testGpioPins()
	if len(pins) < 6 {
		t.Fatalf("testGpioPins returned %d pins, need at least 6", len(pins))
	}

	for _, s := range styles {
		s := s
		t.Run(s.Name(), func(t *testing.T) {
			reqs := s.Requirements()
			if reqs.MinWidth == 0 || reqs.MinHeight == 0 {
				t.Skip("skipping: style has unconstrained dimensions")
			}

			category := testsnapshot.CategoryForName(s.Name())
			policy := DefaultPolicy()
			policy.Substyle = style.SubstyleOf(s.Name())

			// Cursor set to index 0 (GPIO4, ModeOutput) — a toggleable pin.
			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithDimensions(reqs.MinWidth, reqs.MinHeight),
				testsnapshot.WithMode("gpio-control"),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithDisplayCategory(category),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(func() {
					source.SetGPIOControlManager(&mockSnapshotter{pins})
				}),
				testsnapshot.WithPreRender(func() {
					SetPolicy(policy)
				}),
			)

			testsnapshot.VerifyAll(t, pngPath, reqs.MinWidth, reqs.MinHeight)
		})
	}
}

// storyReadings is the length of the control story, in readings.
const storyReadings = 12

// storyPins is reading i of the story: the operator toggles the output under
// the cursor (GPIO4) every other reading, while the input on GPIO27 follows
// what it drives a reading later.
func storyPins(i int) []gpiomgr.PinState {
	pins := testGpioPins()
	for k := range pins {
		switch pins[k].Number {
		case 4:
			pins[k].Level = (i/2)%2 == 0
		case 27:
			pins[k].Level = ((max(i-1, 0))/2)%2 == 0
		}
	}
	return pins
}

// TestGpioControlGIFSnapshots records the story on the square median panel,
// one scripted reading every framesPerReading frames. Runs after the PNG
// test, which clears the snapshot directory.
func TestGpioControlGIFSnapshots(t *testing.T) {
	const framesPerReading = 15 // two readings a second at 33 ms frames
	const name = "color-fast-240x240"
	mgr := &mockSnapshotter{pins: storyPins(0)}
	policy := DefaultPolicy()
	policy.Substyle = style.SubstyleOf(name)
	testsnapshot.RenderGIFSet(t, "gpio-control", snapshotOutputDir,
		testsnapshot.SelectGIFStyles(Registry().Enumerate(), name),
		testsnapshot.WithFrameCount(framesPerReading*storyReadings),
		testsnapshot.WithReset(func() {
			mgr.pins = storyPins(0)
			source.SetGPIOControlManager(mgr)
		}),
		testsnapshot.WithPreRender(func() { SetPolicy(policy) }),
		testsnapshot.WithBeforeFrame(func(frame int) {
			mgr.pins = storyPins(min(frame/framesPerReading, storyReadings-1))
		}),
	)
}
