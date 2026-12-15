package system_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/databeast/cyberhud/display/modes/system"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// snapshotOutputDir is the persistent directory where system snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("snapshots")


// dimensionsFromRequirements renders each style at its own declared panel
// resolution. Post-refactor every system style is resolution-specific (its
// MinWidth/MinHeight is the WxH encoded in its name), so the snapshot is drawn
// at exactly the panel the style targets — matching the thermal/clock snapshot
// pattern. Falls back to a sane default only for an unconstrained style.
func dimensionsFromRequirements(reqs style.SurfaceRequirements) (int, int) {
	width, height := reqs.MinWidth, reqs.MinHeight
	if width == 0 {
		width = reqs.PreferredWidth
	}
	if height == 0 {
		height = reqs.PreferredHeight
	}
	if width == 0 {
		width = 240
	}
	if height == 0 {
		height = 320
	}
	return width, height
}

// TestSystemPNGSnapshots enumerates all registered system styles and renders
// one deterministic PNG for each through the production snapshot pipeline.
func TestSystemPNGSnapshots(t *testing.T) {
	styles := system.SystemRegistryEnumerate()
	if len(styles) == 0 {
		t.Fatal("system registry contains zero styles")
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
			width, height := dimensionsFromRequirements(reqs)

			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode("system"),
				testsnapshot.WithDimensions(width, height),
				testsnapshot.WithDisplayCategory(testsnapshot.CategoryFor(reqs.Capability)),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(func() {
					system.SetPolicy(system.DefaultPolicy())
				}),
				testsnapshot.WithPreRender(func() {
					system.SetPolicy(system.Policy{Substyle: style.SubstyleOf(s.Name()), Font: "auto"})
				}),
			)

			testsnapshot.VerifyAll(t, pngPath, width, height)
		})
	}
}

// TestSystemSubstylePins guards the snapshot test above: pinning a style's
// sub-style on its own panel must draw that style.
func TestSystemSubstylePins(t *testing.T) {
	t.Cleanup(func() { system.SetPolicy(system.DefaultPolicy()) })
	testsnapshot.AssertPins(t, testsnapshot.PinnedStyles(system.SystemRegistryEnumerate()), func(h textlayout.TextHints, sub string) string {
		system.SetPolicy(system.Policy{Substyle: sub, Font: "auto"})
		return system.BuildView(h, nil).StyleReport.Name
	})
}
