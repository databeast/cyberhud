// Package kittest is the snapshot tests every single-scene attract mode shares:
// a still per registered style through the production pipeline, and the
// scene's full run as a GIF on the standard panels.
package kittest

import (
	"testing"
	"time"

	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/display/modeid"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// stillDwell is the shortest run, so a still lands mid-scene in few frames.
const stillDwell = kit.MinDwell

// stillFrames and stillInterval land the stills about four seconds into the
// run: past its entrance and near the scene's poster moment.
const (
	stillFrames   = 21
	stillInterval = 200 * time.Millisecond
)

// GIF capture: the scene's full run, entrance to exit.
const (
	gifInterval = 50 * time.Millisecond
	gifDwell    = 12
)

// Mode is m's snapshots: a still per registered style, and the scene's full
// run on the standard GIF panels.
func Mode[X any](m *kit.ModeOf[X]) snapshot.Mode {
	styles := snapshot.FromRegistry(m.Registry())
	reset := func() { m.SetPolicy(m.DefaultPolicy()) }
	return snapshot.Mode{
		ID:     m.ID(),
		Styles: styles,
		Prepare: func(snapshot.StyleInfo) func() {
			return func() {
				p := m.DefaultPolicy()
				p.Dwell = stillDwell
				// No glitch while the still is taken: a burst could land on it.
				p.Effects.NoGlitch = true
				m.SetPolicy(p)
			}
		},
		Options: func(snapshot.StyleInfo) []snapshot.SnapshotOption {
			return []snapshot.SnapshotOption{
				snapshot.WithReset(reset),
				snapshot.WithFrameCount(stillFrames),
				snapshot.WithFrameInterval(stillInterval),
			}
		},
		GIFs: snapshot.StandardGIFs(styles,
			snapshot.WithFrameCount(int((gifDwell*time.Second+2*time.Second)/gifInterval)),
			snapshot.WithFrameInterval(gifInterval),
			snapshot.WithPreRender(func() {
				p := m.DefaultPolicy()
				p.Dwell = gifDwell
				m.SetPolicy(p)
			}),
		),
	}
}

// PNGSnapshots renders one still per registered style of m. The stills
// select each style by its own panel alone: an attract mode has no
// sub-styles to pin.
func PNGSnapshots[X any](t *testing.T, m *kit.ModeOf[X]) {
	t.Helper()
	t.Cleanup(func() { m.SetPolicy(m.DefaultPolicy()) })
	snapshot.AssertSubstylePins(t, modeid.ID(m.ID()), m.Registry())
	snapshot.Run(t, Mode(m))
}

// GIFSnapshots records the scene's full run, entrance to exit, on the
// standard panels.
func GIFSnapshots[X any](t *testing.T, m *kit.ModeOf[X]) {
	t.Helper()
	t.Cleanup(func() { m.SetPolicy(m.DefaultPolicy()) })
	snapshot.RunGIFs(t, Mode(m))
}
