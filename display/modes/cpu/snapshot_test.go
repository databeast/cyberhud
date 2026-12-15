package cpu_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/databeast/cyberhud/display/modes/cpu"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// TestCPUSubstylePins guards the snapshot tests: pinning a style's sub-style
// on its own panel must draw that style.
func TestCPUSubstylePins(t *testing.T) {
	t.Cleanup(func() { cpu.SetPolicy(cpu.DefaultPolicy()) })
	testsnapshot.AssertPins(t, testsnapshot.PinnedStyles(cpu.RegistryEnumerate()), func(h textlayout.TextHints, sub string) string {
		cpu.SetPolicy(cpu.Policy{Substyle: sub, Font: "auto"})
		return cpu.BuildView(h).StyleReport.Name
	})
}

// snapshotOutputDir is the directory where cpu snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("snapshots")


// TestCPUPNGSnapshots renders one deterministic PNG per registered style at
// the panel resolution the style declares.
func TestCPUPNGSnapshots(t *testing.T) {
	styles := cpu.RegistryEnumerate()
	if len(styles) == 0 {
		t.Fatal("cpu registry contains zero styles")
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
				testsnapshot.WithMode("cpu"),
				testsnapshot.WithDimensions(width, height),
				testsnapshot.WithDisplayCategory(testsnapshot.CategoryForName(s.Name())),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(func() { cpu.SetPolicy(cpu.DefaultPolicy()) }),
				testsnapshot.WithPreRender(func() {
					cpu.SetPolicy(cpu.Policy{Substyle: style.SubstyleOf(s.Name()), Font: "auto"})
					cpu.SetSamplerForTest(cpu.NewFakeSampler())
				}),
			)
			testsnapshot.VerifyAll(t, pngPath, width, height)
		})
	}
}

// TestCPUGIFSnapshots records the story on the square median panel: an idle
// box, a build pegging one core then all four, and the box idling again
// (cpu.NewStorySampler). The test owns sampling and takes one scripted
// reading every framesPerReading frames. Runs after the PNG test, which
// clears the snapshot directory.
func TestCPUGIFSnapshots(t *testing.T) {
	const framesPerReading = 15 // two readings a second at 33 ms frames
	const name = "color-fast-240x240"
	t.Cleanup(func() { cpu.SetPolicy(cpu.DefaultPolicy()) })
	testsnapshot.RenderGIFSet(t, "cpu", snapshotOutputDir,
		testsnapshot.SelectGIFStyles(cpu.RegistryEnumerate(), name),
		testsnapshot.WithFrameCount(framesPerReading*cpu.StoryReadings),
		testsnapshot.WithReset(func() { cpu.SetPolicy(cpu.DefaultPolicy()) }),
		testsnapshot.WithPreRender(func() {
			cpu.SetPolicy(cpu.Policy{Substyle: style.SubstyleOf(name), Font: "auto"})
			cpu.SetSamplerForTest(cpu.NewStorySampler()) // reading 0
		}),
		testsnapshot.WithBeforeFrame(func(frame int) {
			if frame > 0 && frame%framesPerReading == 0 {
				cpu.AdvanceForTest(1)
			}
		}),
	)
}
