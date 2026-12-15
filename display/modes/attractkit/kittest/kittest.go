// Package kittest is the snapshot tests every single-scene attract mode shares:
// a still per registered style through the production pipeline, and the
// scene's full run as a GIF on the standard panels.
package kittest

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
)

// OutputDir is where snapshot PNGs and GIFs are written, under the mode's
// package directory.
var OutputDir = filepath.Join("snapshots")


// stillDwell is the shortest run, so a still lands mid-scene in few frames.
const stillDwell = kit.MinDwell

// stillFrames and stillInterval land the stills about four seconds into the
// run: past its entrance and near the scene's poster moment.
const (
	stillFrames   = 21
	stillInterval = 200 * time.Millisecond
)

// PNGSnapshots renders one still per registered style of m into snapshots/,
// clearing it first.
func PNGSnapshots(t *testing.T, m *kit.Mode) {
	t.Helper()
	styles := m.Registry().Enumerate()
	if len(styles) == 0 {
		t.Fatal("mode registry contains zero styles")
	}
	if err := os.RemoveAll(OutputDir); err != nil {
		t.Fatalf("clean snapshot dir: %v", err)
	}
	if err := os.MkdirAll(OutputDir, 0o755); err != nil {
		t.Fatalf("create snapshot dir: %v", err)
	}
	t.Cleanup(func() { m.SetPolicy(kit.DefaultPolicy()) })
	// The snapshots below select each style by its own panel alone: an attract
	// mode has no sub-styles to pin.
	testsnapshot.AssertSubstylePins(t, m.ID(), m.Registry())
	for _, s := range styles {
		s := s
		t.Run(s.Name(), func(t *testing.T) {
			reqs := s.Requirements()
			path := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode(m.ID()),
				testsnapshot.WithDimensions(reqs.MinWidth, reqs.MinHeight),
				testsnapshot.WithDisplayCategory(testsnapshot.CategoryFor(reqs.Capability)),
				testsnapshot.WithOutputDir(OutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(func() { m.SetPolicy(kit.DefaultPolicy()) }),
				testsnapshot.WithPreRender(func() {
					p := kit.DefaultPolicy()
					p.Dwell = stillDwell
					// No glitch while the still is taken: a burst could land on it.
					p.Effects.NoGlitch = true
					m.SetPolicy(p)
				}),
				testsnapshot.WithFrameCount(stillFrames),
				testsnapshot.WithFrameInterval(stillInterval),
			)
			testsnapshot.VerifyAll(t, path, reqs.MinWidth, reqs.MinHeight)
		})
	}
}

// GIFSnapshots records the scene's full run, entrance to exit, on the
// standard panels. It runs after PNGSnapshots, which clears snapshots/.
func GIFSnapshots(t *testing.T, m *kit.Mode) {
	t.Helper()
	t.Cleanup(func() { m.SetPolicy(kit.DefaultPolicy()) })
	const (
		interval = 50 * time.Millisecond
		dwell    = 12
	)
	frames := int((dwell*time.Second + 2*time.Second) / interval)
	for _, s := range testsnapshot.SelectGIFStyles(m.Registry().Enumerate(), testsnapshot.StandardGIFStyles...) {
		s := s
		testsnapshot.RenderGIFSet(t, m.ID(), OutputDir,
			[]testsnapshot.GIFStyle{s},
			testsnapshot.WithFrameCount(frames),
			testsnapshot.WithFrameInterval(interval),
			testsnapshot.WithPreRender(func() {
				p := kit.DefaultPolicy()
				p.Dwell = dwell
				m.SetPolicy(p)
			}),
		)
	}
}
