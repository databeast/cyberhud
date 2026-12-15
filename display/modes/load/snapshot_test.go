package load_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/load"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// TestLoadStylePins guards the snapshot test: load has no sub-styles, so each
// style's own panel alone must select it.
func TestLoadStylePins(t *testing.T) {
	t.Cleanup(func() { load.SetPolicy(load.DefaultPolicy()) })
	testsnapshot.AssertPins(t, testsnapshot.PinnedStyles(load.RegistryEnumerate()), func(h textlayout.TextHints, _ string) string {
		return load.BuildView(h).StyleReport.Name
	})
}

// snapshotOutputDir is the directory where load snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("snapshots")


// TestLoadPNGSnapshots renders one deterministic PNG per registered style at
// the panel resolution the style declares.
func TestLoadPNGSnapshots(t *testing.T) {
	styles := load.RegistryEnumerate()
	if len(styles) == 0 {
		t.Fatal("load registry contains zero styles")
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
			width, height := reqs.MinWidth, reqs.MinHeight
			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode("load"),
				testsnapshot.WithDimensions(width, height),
				testsnapshot.WithDisplayCategory(testsnapshot.CategoryForName(s.Name())),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(func() { load.SetPolicy(load.DefaultPolicy()) }),
				testsnapshot.WithPreRender(func() {
					load.SetPolicy(load.Policy{Font: "auto"})
					load.SetSamplerForTest(load.NewFakeSampler())
					// A minute of readings: severities settle and the load
					// sparkline fills, so the snapshot shows the sustained
					// state the mode exists to flag.
					load.AdvanceForTest(60)
				}),
			)
			testsnapshot.VerifyAll(t, pngPath, width, height)
		})
	}
}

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

// TestLoadGIFSnapshots records the mode's story on representative fast
// panels: a calm box, a runaway process taking the centre as its severity
// climbs, the machine rising into alarm (the pulse), then recovery, with
// entries lingering and leaving until the box is calm again
// (load.NewStorySampler). The test owns sampling and feeds one scripted
// reading every framesPerReading frames. Runs after the PNG test, which
// clears the snapshot directory.
func TestLoadGIFSnapshots(t *testing.T) {
	t.Cleanup(func() { load.SetPolicy(load.DefaultPolicy()) })
	testsnapshot.RenderGIFSet(t, "load", snapshotOutputDir,
		testsnapshot.SelectGIFStyles(load.RegistryEnumerate(), gifStyles...),
		testsnapshot.WithFrameInterval(gifFrame),
		testsnapshot.WithFrameCount(framesPerReading*(load.StoryReadings-1)),
		testsnapshot.WithReset(func() { load.SetPolicy(load.DefaultPolicy()) }),
		testsnapshot.WithPreRender(func() {
			load.SetSamplerForTest(load.NewStorySampler()) // reading 0
		}),
		testsnapshot.WithBeforeFrame(func(frame int) {
			if frame%framesPerReading == 1 {
				load.AdvanceForTest(1)
			}
		}),
	)
}
