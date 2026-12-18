package gpio_control

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/gpio_control/source"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestGpioControlSubstylePins guards the snapshot tests: pinning a style's
// sub-style on its own panel must select that style.
func TestGpioControlSubstylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "gpio-control", gpioControlRegistry)
}

// mockSnapshotter implements source.Snapshotter for test injection.
type mockSnapshotter struct {
	pins []gpiomgr.PinState
}

func (m *mockSnapshotter) Snapshot() []gpiomgr.PinState {
	return m.pins
}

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

// framesPerReading paces the story GIF: two readings a second at 33 ms frames.
const framesPerReading = 15

// snapshotMode is gpio_control's snapshots: every style over the fixed pins
// with the cursor on GPIO4 (a toggleable output), and the story on the
// square median panel as a GIF, one scripted reading every framesPerReading
// frames.
func snapshotMode() snapshot.Mode {
	mgr := &mockSnapshotter{pins: storyPins(0)}
	return snapshot.Mode{
		ID:     "gpio-control",
		Styles: snapshot.FromRegistry(Registry()),
		// By name: the named "grid" style is drawn on a full color panel.
		Category: func(s snapshot.StyleInfo) snapshot.DisplayCategory { return snapshot.CategoryForName(s.Name) },
		Reset:    func() { source.SetGPIOControlManager(&mockSnapshotter{testGpioPins()}) },
		Prepare: func(s snapshot.StyleInfo) func() {
			p := DefaultPolicy()
			p.Substyle = s.Substyle
			return func() { SetPolicy(p) }
		},
		GIFs: []snapshot.GIFSpec{{Style: "color-fast-240x240", Options: []snapshot.SnapshotOption{
			snapshot.WithFrameCount(framesPerReading * storyReadings),
			snapshot.WithReset(func() {
				mgr.pins = storyPins(0)
				source.SetGPIOControlManager(mgr)
			}),
			snapshot.WithPreRender(func() {
				p := DefaultPolicy()
				p.Substyle = ""
				SetPolicy(p)
			}),
			snapshot.WithBeforeFrame(func(frame int) {
				mgr.pins = storyPins(min(frame/framesPerReading, storyReadings-1))
			}),
		}}},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }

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
