package vumeter_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/vumeter"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestVUMeterSubstylePins guards the snapshot tests: pinning a style's
// sub-style on its own panel must draw that style.
func TestVUMeterSubstylePins(t *testing.T) {
	t.Cleanup(func() { vumeter.SetPolicy(vumeter.DefaultPolicy()) })
	vumeter.SetLevelsForTest(0.5, 0.3)
	snapshot.AssertPins(t, snapshot.FromStyles(vumeter.RegistryEnumerate()), func(h textlayout.TextHints, sub string) string {
		vumeter.SetPolicy(vumeter.Policy{Substyle: sub})
		return vumeter.BuildView(h).StyleReport.Name
	})
}

// snapshotMode is vumeter's snapshots: every style reading a loud stereo
// signal (left louder than right), and the story on the square median panel
// as a GIF: a beat that builds to loud and decays to silence, played through
// the meter's smoothing and peak hold.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:     "vumeter",
		Styles: snapshot.FromStyles(vumeter.RegistryEnumerate()),
		Reset:  func() { vumeter.SetPolicy(vumeter.DefaultPolicy()) },
		Prepare: func(s snapshot.StyleInfo) func() {
			return func() {
				vumeter.SetPolicy(vumeter.Policy{Substyle: s.Substyle})
				vumeter.SetLevelsForTest(0.5, 0.22)
			}
		},
		GIFs: []snapshot.GIFSpec{{Style: "color-fast-240x240", Options: []snapshot.SnapshotOption{
			snapshot.WithFrameCount(vumeter.StoryFrames),
			snapshot.WithPreRender(func() {
				vumeter.SetPolicy(vumeter.Policy{})
				vumeter.SetLevelsForTest(vumeter.StoryLevels(0)...)
			}),
			snapshot.WithBeforeFrame(func(frame int) {
				vumeter.SetLevelsForTest(vumeter.StoryLevels(frame)...)
			}),
		}}},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
