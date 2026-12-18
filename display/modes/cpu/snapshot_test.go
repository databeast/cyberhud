package cpu_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/cpu"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestCPUSubstylePins guards the snapshot tests: pinning a style's sub-style
// on its own panel must draw that style.
func TestCPUSubstylePins(t *testing.T) {
	t.Cleanup(func() { cpu.SetPolicy(cpu.DefaultPolicy()) })
	snapshot.AssertPins(t, snapshot.FromStyles(cpu.RegistryEnumerate()), func(h textlayout.TextHints, sub string) string {
		cpu.SetPolicy(cpu.Policy{Substyle: sub, Font: "auto"})
		return cpu.BuildView(h).StyleReport.Name
	})
}

// framesPerReading paces the GIF story: two readings a second at 33 ms frames.
const framesPerReading = 15

// snapshotMode is cpu's snapshots: every style on the fake sampler, and the
// story on the square median panel as a GIF: an idle box, a build pegging
// one core then all four, and the box idling again (cpu.NewStorySampler).
// The GIF owns sampling and takes one scripted reading every
// framesPerReading frames.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:     "cpu",
		Styles: snapshot.FromStyles(cpu.RegistryEnumerate()),
		Reset:  func() { cpu.SetPolicy(cpu.DefaultPolicy()) },
		Prepare: func(s snapshot.StyleInfo) func() {
			return func() {
				cpu.SetPolicy(cpu.Policy{Substyle: s.Substyle, Font: "auto"})
				cpu.SetSamplerForTest(cpu.NewFakeSampler())
			}
		},
		GIFs: []snapshot.GIFSpec{{Style: "color-fast-240x240", Options: []snapshot.SnapshotOption{
			snapshot.WithFrameCount(framesPerReading * cpu.StoryReadings),
			snapshot.WithPreRender(func() {
				cpu.SetPolicy(cpu.Policy{Substyle: "", Font: "auto"})
				cpu.SetSamplerForTest(cpu.NewStorySampler()) // reading 0
			}),
			snapshot.WithBeforeFrame(func(frame int) {
				if frame > 0 && frame%framesPerReading == 0 {
					cpu.AdvanceForTest(1)
				}
			}),
		}}},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
