package load_test

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/load"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestLoadStylePins guards the snapshot test: load has no sub-styles, so each
// style's own panel alone must select it.
func TestLoadStylePins(t *testing.T) {
	t.Cleanup(func() { load.SetPolicy(load.DefaultPolicy()) })
	snapshot.AssertPins(t, snapshot.FromStyles(load.RegistryEnumerate()), func(h textlayout.TextHints, _ string) string {
		return load.BuildView(h).StyleReport.Name
	})
}

// snapshotMode is load's snapshots: every style after a minute of fake
// readings, and the story as GIFs on the representative fast panels.
func snapshotMode() snapshot.Mode {
	gifs := make([]snapshot.GIFSpec, len(gifStyles))
	for i, n := range gifStyles {
		gifs[i] = snapshot.GIFSpec{Style: n, Options: storyGIFOptions()}
	}
	return snapshot.Mode{
		ID:     "load",
		Styles: snapshot.FromStyles(load.RegistryEnumerate()),
		Reset:  func() { load.SetPolicy(load.DefaultPolicy()) },
		Prepare: func(snapshot.StyleInfo) func() {
			return func() {
				load.SetPolicy(load.Policy{Font: "auto"})
				load.SetSamplerForTest(load.NewFakeSampler())
				// A minute of readings: severities settle and the load
				// sparkline fills, so the snapshot shows the sustained
				// state the mode exists to flag.
				load.AdvanceForTest(60)
			}
		},
		GIFs: gifs,
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }

// gifStyles are the representative styles worth animating: the panels where
// something moves (the alarm pulse runs on fast grayscale and color panels).
// Mono panels and the bar-only tiny form do not pulse, so a GIF of them would
// only repeat the PNG.
var gifStyles = []string{
	"color-fast-240x240",     // square, the median panel
	"grayscale-fast-240x240", // the pulse as luminance
	"color-fast-320x240",     // landscape
	"color-fast-80x160",      // narrow portrait
}

// GIF capture: the mode's own animation tick, and a time-lapse of the story
// at one reading (one second of the box's life) every framesPerReading
// frames. The alarm pulse runs at real speed on the frame clock.
const (
	gifFrame         = 50 * time.Millisecond
	framesPerReading = 2
)

// storyGIFOptions record the mode's story: a calm box, a runaway process
// taking the centre as its severity climbs, the machine rising into alarm
// (the pulse), then recovery, with entries lingering and leaving until the
// box is calm again (load.NewStorySampler). The GIF owns sampling and feeds
// one scripted reading every framesPerReading frames.
func storyGIFOptions() []snapshot.SnapshotOption {
	return []snapshot.SnapshotOption{
		snapshot.WithFrameInterval(gifFrame),
		snapshot.WithFrameCount(framesPerReading * (load.StoryReadings - 1)),
		snapshot.WithPreRender(func() {
			load.SetSamplerForTest(load.NewStorySampler()) // reading 0
		}),
		snapshot.WithBeforeFrame(func(frame int) {
			if frame%framesPerReading == 1 {
				load.AdvanceForTest(1)
			}
		}),
	}
}
