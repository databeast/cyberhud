package gpio

import (
	"fmt"
	"testing"

	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// fakeGPIOManager is a deterministic, hardware-free GPIO source for snapshots.
//
// The real *gpiomgr.Manager sources pin state from the periph gpioreg registry,
// which is empty on a dev/CI host with no Pi hardware: every pin comes back
// ModeUnknown/Low, so BuildView takes its "GPIO unavailable"/"GPIO idle" path
// and every snapshot renders the same empty message instead of a real layout.
// This fake returns a fixed, representative roster so each style renders actual
// content and the snapshot corpus is stable across runs and machines.
type fakeGPIOManager struct{ pins []gpiomgr.PinState }

func (f fakeGPIOManager) Snapshot() []gpiomgr.PinState { return f.pins }

// snapshotPins is the deterministic pin roster used across all GPIO snapshots.
// It models a realistic headless deployment so the live-functions view is fully
// exercised by a single render: a few STANDALONE digital pins (outputs and
// inputs, HIGH and LOW) that render individually, plus two active BUSES — I2C1
// (2 pins) and SPI0 (5 pins) — that must COLLAPSE to one row each, plus DEAD
// unconfigured pins that must be dropped entirely. Pin numbers and bus
// assignments follow the real BCM pinmux (I2C1 on 2/3, SPI0 on 7–11).
var snapshotPins = []gpiomgr.PinState{
	// Active I2C1 bus (two pins → one "I2C1 up" row).
	{Number: 2, Name: "GPIO2", Mode: gpiomgr.ModeAlt, Func: "I2C1_SDA"},
	{Number: 3, Name: "GPIO3", Mode: gpiomgr.ModeAlt, Func: "I2C1_SCL"},
	// Active SPI0 bus (five pins → one "SPI0 up" row).
	{Number: 7, Name: "GPIO7", Mode: gpiomgr.ModeAlt, Func: "SPI0_CE1"},
	{Number: 8, Name: "GPIO8", Mode: gpiomgr.ModeAlt, Func: "SPI0_CE0"},
	{Number: 9, Name: "GPIO9", Mode: gpiomgr.ModeAlt, Func: "SPI0_MISO"},
	{Number: 10, Name: "GPIO10", Mode: gpiomgr.ModeAlt, Func: "SPI0_MOSI"},
	{Number: 11, Name: "GPIO11", Mode: gpiomgr.ModeAlt, Func: "SPI0_SCLK"},
	// Standalone digital pins (each its own row, level is the signal).
	{Number: 17, Name: "GPIO17", Mode: gpiomgr.ModeOutput, Level: true, Func: "Out"},
	{Number: 22, Name: "GPIO22", Mode: gpiomgr.ModeOutput, Level: false, Func: "Out"},
	{Number: 27, Name: "GPIO27", Mode: gpiomgr.ModeInput, Level: true, Func: "In"},
	// Dead/unconfigured pins (must be dropped — no row).
	{Number: 4, Name: "GPIO4", Mode: gpiomgr.ModeUnknown},
	{Number: 23, Name: "GPIO23", Mode: gpiomgr.ModeUnknown},
}

// testGpioPolicy returns the deterministic policy used across all GPIO snapshot tests.
func testGpioPolicy() Policy {
	return Policy{
		Color:   true,
		FGColor: "cyan",
	}
}

func categoryString(category snapshot.DisplayCategory) string {
	switch category {
	case snapshot.CategoryMono:
		return "mono"
	case snapshot.CategoryMonoSlow:
		return "mono-slow"
	case snapshot.CategoryGrayscale:
		return "grayscale"
	case snapshot.CategoryGrayscaleSlow:
		return "grayscale-slow"
	case snapshot.CategoryColorSlow:
		return "color-slow"
	default:
		return "color"
	}
}

// TestGpioStylePins guards the snapshot tests: each style must be the one
// selected on its own panel, so its snapshot shows it.
func TestGpioStylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "gpio", gpioRegistry)
}

// framesPerReading paces the story GIF: two readings a second at 33 ms frames.
const framesPerReading = 15

// snapshotMode is gpio's snapshots: every style over the fixed roster, named
// {width}x{height}_{style}_{category}_0001.png, and the story on the square
// median panel as a GIF, one scripted reading every framesPerReading frames.
//
// The deterministic fake manager is registered in Reset, BEFORE the instance
// is constructed: the gpio instance captures source.GPIOManager() at
// construction, so a fake set in the pre-render step would be too late.
func snapshotMode() snapshot.Mode {
	mgr := &storyGPIOManager{}
	story := testGpioPolicy()
	story.FGColor = DefaultPolicy().FGColor
	return snapshot.Mode{
		ID:     "gpio",
		Styles: snapshot.FromRegistry(Registry()),
		Basename: func(s snapshot.StyleInfo) string {
			return formatBasename(s.Width, s.Height, s.Name, categoryString(s.Category()))
		},
		Reset:   func() { SetGPIOManager(fakeGPIOManager{pins: snapshotPins}) },
		Prepare: func(snapshot.StyleInfo) func() { return func() { SetPolicy(testGpioPolicy()) } },
		GIFs: []snapshot.GIFSpec{{Style: "color-fast-240x240", Options: []snapshot.SnapshotOption{
			snapshot.WithFrameCount(framesPerReading * storyReadings),
			snapshot.WithReset(func() {
				mgr.reading = 0
				SetGPIOManager(mgr)
			}),
			snapshot.WithPreRender(func() { SetPolicy(story) }),
			snapshot.WithBeforeFrame(func(frame int) {
				mgr.reading = min(frame/framesPerReading, storyReadings-1)
			}),
		}}},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }

// storyGPIOManager plays a scripted pin roster, one reading at a time.
type storyGPIOManager struct{ reading int }

func (m *storyGPIOManager) Snapshot() []gpiomgr.PinState { return storyPins(m.reading) }

// storyReadings is the length of the GPIO story, in readings.
const storyReadings = 12

// storyPins is reading i of the story, over the snapshot roster: the status
// LED on GPIO17 blinks every reading, the button on GPIO27 is pressed (the
// input pulled LOW) for a few readings, and the relay on GPIO22 latches on
// in response and stays on.
func storyPins(i int) []gpiomgr.PinState {
	pins := append([]gpiomgr.PinState(nil), snapshotPins...)
	for k := range pins {
		switch pins[k].Number {
		case 17:
			pins[k].Level = i%2 == 0
		case 27:
			pins[k].Level = i < 4 || i > 6
		case 22:
			pins[k].Level = i >= 5
		}
	}
	return pins
}

// formatBasename produces the output filename prefix:
//
//	{width}x{height}_{style}_{category}
func formatBasename(width, height int, styleName, category string) string {
	return fmt.Sprintf("%dx%d_%s_%s", width, height, styleName, category)
}
