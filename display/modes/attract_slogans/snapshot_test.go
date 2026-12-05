package attract_slogans

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/display/style"
)

// snapshotOutputDir is where snapshot PNGs and GIFs are written.
var snapshotOutputDir = filepath.Join("snapshots")

func categoryFromCapability(cap style.Capability) testsnapshot.DisplayCategory {
	switch cap {
	case style.MonoSlow:
		return testsnapshot.CategoryEink
	case style.MonoFast:
		return testsnapshot.CategoryMono
	case style.GrayscaleSlow, style.GrayscaleFast:
		return testsnapshot.CategoryGrayscale
	default:
		return testsnapshot.CategoryColor
	}
}

// stillSlogan is the slogan every still shows: long enough to wrap on most
// panels, short enough to be set large.
const stillSlogan = "Brain the size of a planet and I'm used for this?"

// stillFrames lands the stills in the first slogan's hold, after its entrance
// has finished, on every panel.
const stillFrames = 100

// TestSlogansPNGSnapshots renders one still per registered style through the
// production pipeline into snapshots/.
func TestSlogansPNGSnapshots(t *testing.T) {
	styles := slogansRegistry.Enumerate()
	if len(styles) == 0 {
		t.Fatal("slogansRegistry contains zero styles")
	}
	if err := os.RemoveAll(snapshotOutputDir); err != nil {
		t.Fatalf("clean snapshot dir: %v", err)
	}
	if err := os.MkdirAll(snapshotOutputDir, 0o755); err != nil {
		t.Fatalf("create snapshot dir: %v", err)
	}
	t.Cleanup(func() {
		source.SetSlogansForTest(nil)
		SetPolicy(DefaultPolicy())
	})
	for _, s := range styles {
		s := s
		t.Run(s.Name(), func(t *testing.T) {
			reqs := s.Requirements()
			p := DefaultPolicy()
			p.Style = s.Name()
			// No glitch while the still is taken: a burst could land on it.
			p.Effects.NoGlitch = true
			path := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode(modeID),
				testsnapshot.WithDimensions(reqs.MinWidth, reqs.MinHeight),
				testsnapshot.WithDisplayCategory(categoryFromCapability(reqs.Capability)),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(func() {
					SetPolicy(DefaultPolicy())
					source.SetSlogansForTest([]string{stillSlogan})
				}),
				testsnapshot.WithPreRender(func() { SetPolicy(p) }),
				testsnapshot.WithFrameCount(stillFrames),
			)
			testsnapshot.VerifyAll(t, path, reqs.MinWidth, reqs.MinHeight)
		})
	}
}

// gifSlogans are the slogans the animated snapshots play: a short shout, a
// two-line boot prompt and a long line that wraps.
var gifSlogans = []string{
	"HACK THE PLANET!",
	"64K RAM SYSTEM\nREADY >",
	"The Sky was the color of television, tuned to a dead channel",
}

// TestSlogansGIFSnapshots records three slogans' full programs, each with a
// different entrance and exit, at the shortest dwell. It runs after the PNG
// test, which clears snapshots/.
func TestSlogansGIFSnapshots(t *testing.T) {
	t.Cleanup(func() {
		source.SetSlogansForTest(nil)
		SetPolicy(DefaultPolicy())
	})
	const interval = 50 * time.Millisecond
	frames := int(15 * time.Second / interval)
	for _, s := range testsnapshot.SelectGIFStyles(slogansRegistry.Enumerate(), testsnapshot.StandardGIFStyles...) {
		s := s
		testsnapshot.RenderGIFSet(t, modeID, snapshotOutputDir,
			[]testsnapshot.GIFStyle{s},
			testsnapshot.WithFrameCount(frames),
			testsnapshot.WithFrameInterval(interval),
			testsnapshot.WithReset(func() {
				source.SetSlogansForTest(gifSlogans)
			}),
			testsnapshot.WithPreRender(func() {
				p := DefaultPolicy()
				p.Style = s.Name
				p.Order = "sequential"
				p.Dwell = source.MinDwell
				SetPolicy(p)
			}),
		)
	}
}
