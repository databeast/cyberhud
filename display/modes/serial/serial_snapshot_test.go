package serial_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/serial"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestSerialStylePins guards the snapshot tests: serial has no sub-styles,
// so each style's own panel alone must select it.
func TestSerialStylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "serial", serial.Registry())
}

// framesPerLine paces the GIF: two lines a second at 33 ms frames.
const framesPerLine = 15

// consoleGIF records the console on the named style as the story's lines
// arrive (serial.StoryLines): normal telemetry, a motor stalling into a
// warning and a fault, and its recovery, one line every framesPerLine frames.
func consoleGIF(name string) snapshot.GIFSpec {
	return snapshot.GIFSpec{Style: name, Options: []snapshot.SnapshotOption{
		snapshot.WithFrameCount(framesPerLine * (len(serial.StoryLines) + 2)),
		snapshot.WithPreRender(func() { serial.SeedStoryState(name, 1) }),
		snapshot.WithBeforeFrame(func(frame int) {
			if frame > 0 && frame%framesPerLine == 0 {
				serial.SeedStoryState(name, 1+frame/framesPerLine)
			}
		}),
	}}
}

// snapshotMode is serial's snapshots: every style over the seeded console,
// each on at least a 128x128 panel (smaller leaves no registered font fitting
// the width, so the tier catalog cannot build), and the story on the square
// median panel as a GIF.
func snapshotMode() snapshot.Mode {
	styles := snapshot.FromRegistry(serial.Registry())
	for i := range styles {
		styles[i].Width = max(styles[i].Width, 128)
		styles[i].Height = max(styles[i].Height, 128)
	}
	return snapshot.Mode{
		ID:     "serial",
		Styles: styles,
		Reset:  serial.ResetTestState,
		Prepare: func(s snapshot.StyleInfo) func() {
			return func() { serial.SeedTestState(s.Name) }
		},
		GIFs: []snapshot.GIFSpec{consoleGIF("color-fast-240x240")},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
