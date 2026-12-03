package systemd_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/systemd"
	"github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/display/style"
)

// snapshotOutputDir is the persistent directory where systemd snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("snapshots")

// categoryFromCapability maps a style's declared hardware Capability to the
// appropriate testsnapshot.DisplayCategory. Derived from the style's own
// SurfaceRequirements rather than name heuristics, so new styles registered
// in the registry are handled automatically.
func categoryFromCapability(cap style.Capability) testsnapshot.DisplayCategory {
	switch cap {
	case style.MonoSlow:
		return testsnapshot.CategoryEink
	case style.MonoFast:
		return testsnapshot.CategoryMono
	case style.GrayscaleSlow, style.GrayscaleFast:
		return testsnapshot.CategoryGrayscale
	case style.ColorSlow, style.ColorFast:
		return testsnapshot.CategoryColor
	default:
		return testsnapshot.CategoryColor
	}
}

// TestSystemdPNGSnapshots enumerates all registered systemd styles and generates
// a snapshot PNG for each via the full production render pipeline using the
// snapshottest framework.
//
// Output PNGs are written to snapshots/ for visual inspection.
//

func TestSystemdPNGSnapshots(t *testing.T) {
	styles := systemd.SystemdRegistryExported.Enumerate()
	if len(styles) == 0 {
		t.Fatal("systemdRegistry contains zero styles")
	}

	// Ensure the output directory exists and is clean.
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
			if reqs.MinWidth == 0 || reqs.MinHeight == 0 {
				t.Skip("skipping: style has unconstrained dimensions")
			}

			// Derive display category from the style's declared capability.
			category := categoryFromCapability(reqs.Capability)

			// Build a policy that targets the current style.
			p := systemd.DefaultPolicy()
			p.Style = s.Name()

			// Render through the snapshottest framework.
			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode("systemd"),
				testsnapshot.WithDimensions(reqs.MinWidth, reqs.MinHeight),
				testsnapshot.WithDisplayCategory(category),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(func() {
					systemd.SetPolicy(systemd.DefaultPolicy())
					source.ResetStateForTest()
					source.SetScriptForTest(midBootScript)
				}),
				testsnapshot.WithPreRender(func() {
					systemd.SetPolicy(p)
				}),
				// Long enough for the entrance animation to settle, on a frame where
				// the active rung's blinking marker is lit.
				testsnapshot.WithFrameCount(40),
			)

			// Verify output using the framework's verification helpers.
			testsnapshot.VerifyAll(t, pngPath, reqs.MinWidth, reqs.MinHeight)
		})
	}
	source.SetScriptForTest(nil)
}

// midBootScript is a boot frozen partway: the first two targets reached, basic
// activating, the rest pending. Stills show the in-progress state, which is the
// state the mode exists for, rather than whatever the build host reports.
func midBootScript(time.Time) source.Sample {
	return source.Sample{
		Desired: "multi-user.target",
		Loading: "basic.target",
		Stages: []source.StageState{
			source.StageDone, source.StageDone, source.StageActive,
			source.StagePending, source.StagePending,
		},
		Uptime: 4200 * time.Millisecond,
	}
}

// Boot timeline for the animated snapshot, relative to the snapshot clock's
// start. cyberhud comes up 3.1s after the kernel, with local-fs already reached.
var (
	bootUptimeAtStart = 3100 * time.Millisecond
	// stageDone[i] is when ladder rung i is reached; it is active from the
	// previous rung's time until then.
	stageDone = []time.Duration{
		0,
		900 * time.Millisecond,
		2000 * time.Millisecond,
		3300 * time.Millisecond,
		4400 * time.Millisecond,
	}
)

// scriptedBoot plays the boot timeline against the frame instant.
func scriptedBoot(now time.Time) source.Sample {
	at := now.Sub(testsnapshot.FrameClockStart)
	s := source.Sample{Desired: "multi-user.target", Uptime: bootUptimeAtStart + at}
	s.Stages = make([]source.StageState, len(stageDone))
	for i, done := range stageDone {
		var prev time.Duration
		if i > 0 {
			prev = stageDone[i-1]
		}
		switch {
		case at >= done:
			s.Stages[i] = source.StageDone
		case at >= prev:
			s.Stages[i] = source.StageActive
			s.Loading = []string{"local-fs.target", "sysinit.target", "basic.target", "network.target", "multi-user.target"}[i]
		}
	}
	if last := stageDone[len(stageDone)-1]; at >= last {
		s.Complete = true
		s.BootTime = bootUptimeAtStart + last
	}
	return s
}

// TestSystemdGIFSnapshots records a whole scripted boot on the 240x240 ladder:
// the entrance, each target resolving as it is reached, the live T+ counter,
// the boot time resolving on completion, and the start of the fade-out at the
// end of the hold. It stops just before the runtime would hand the region on.
// It runs after the PNG test, which clears snapshots/.
func TestSystemdGIFSnapshots(t *testing.T) {
	t.Cleanup(func() {
		source.SetScriptForTest(nil)
		systemd.SetPolicy(systemd.DefaultPolicy())
	})
	// One style per layout form and per animated panel class: full ladder on
	// color, grayscale and mono, the focus form on a strip and a narrow
	// portrait, and the pips-only form on an LED matrix.
	names := append(append([]string{}, testsnapshot.StandardGIFStyles...),
		"color-fast-128x32", "mono-fast-32x128", "color-fast-13x9")
	capture := stageDone[len(stageDone)-1] + source.BootHold - 400*time.Millisecond
	for _, s := range testsnapshot.SelectGIFStyles(systemd.SystemdRegistryExported.Enumerate(), names...) {
		s := s
		testsnapshot.RenderGIFSet(t, "systemd", snapshotOutputDir,
			[]testsnapshot.GIFStyle{s},
			testsnapshot.WithFrameCount(int(capture/testsnapshot.DefaultGIFInterval)),
			testsnapshot.WithReset(func() {
				source.ResetStateForTest()
				source.SetScriptForTest(scriptedBoot)
			}),
			testsnapshot.WithPreRender(func() {
				p := systemd.DefaultPolicy()
				p.Style = s.Name
				systemd.SetPolicy(p)
			}),
		)
	}
}
