package attract_slogans

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// stillSlogan is the slogan every still shows: long enough to wrap on most
// panels, short enough to be set large.
const stillSlogan = "Brain the size of a planet and I'm used for this?"

// stillFrames lands the stills in the first slogan's hold, after its entrance
// has finished, on every panel.
const stillFrames = 100

// TestSlogansStylePins checks that each style is the one drawn on its own
// panel, so its snapshot shows it.
func TestSlogansStylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, modeID, slogansRegistry)
}

// restore returns the mode to its own slogans and default policy.
func restore() {
	source.UseSlogans(nil)
	SetPolicy(DefaultPolicy())
}

// snapshotMode is slogans' snapshots: one still per style in the first
// slogan's hold, and three slogans' full programs as GIFs, each with a
// different entrance and exit, at the shortest dwell.
func snapshotMode() snapshot.Mode {
	styles := snapshot.FromRegistry(slogansRegistry)
	const interval = 50 * time.Millisecond
	return snapshot.Mode{
		ID:     modeID,
		Styles: styles,
		Reset: func() {
			SetPolicy(DefaultPolicy())
			source.UseSlogans([]string{stillSlogan})
		},
		Prepare: func(snapshot.StyleInfo) func() {
			p := DefaultPolicy()
			// No glitch while the still is taken: a burst could land on it.
			p.Effects.NoGlitch = true
			return func() { SetPolicy(p) }
		},
		Options: func(snapshot.StyleInfo) []snapshot.SnapshotOption {
			return []snapshot.SnapshotOption{snapshot.WithFrameCount(stillFrames)}
		},
		GIFs: snapshot.StandardGIFs(styles,
			snapshot.WithFrameCount(int(15*time.Second/interval)),
			snapshot.WithFrameInterval(interval),
			snapshot.WithReset(func() { source.UseSlogans(gifSlogans) }),
			snapshot.WithPreRender(func() {
				p := DefaultPolicy()
				p.Order = "sequential"
				p.Dwell = source.MinDwell
				SetPolicy(p)
			}),
		),
	}
}

func TestSnapshotsPNG(t *testing.T) {
	t.Cleanup(restore)
	snapshot.Run(t, snapshotMode())
}

func TestSnapshotsGIF(t *testing.T) {
	t.Cleanup(restore)
	snapshot.RunGIFs(t, snapshotMode())
}

// gifSlogans are the slogans the animated snapshots play: a short shout, a
// two-line boot prompt and a long line that wraps.
var gifSlogans = []string{
	"HACK THE PLANET!",
	"64K RAM SYSTEM\nREADY >",
	"The Sky was the color of television, tuned to a dead channel",
}
