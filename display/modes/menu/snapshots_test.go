package menu_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/databeast/cyberhud/display/modes/menu"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/runtime/action"
)

// snapshotOutputDir is the persistent directory where menu snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("snapshots")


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

// TestMenuSubstylePins guards the snapshot tests: pinning a style's sub-style
// on its own panel must draw that style.
func TestMenuSubstylePins(t *testing.T) {
	t.Cleanup(func() { menu.SetPolicy(menu.DefaultPolicy()) })
	testsnapshot.AssertPins(t, testsnapshot.PinnedStyles(menu.MenuRegistryEnumerate()), func(h textlayout.TextHints, sub string) string {
		menu.SetPolicy(menu.Policy{Substyle: sub})
		return menu.BuildView(h, nil).StyleReport.Name
	})
}

// TestMenuPNGSnapshots enumerates all registered menu styles and renders one
// deterministic PNG for each through the production snapshot pipeline.
func TestMenuPNGSnapshots(t *testing.T) {
	styles := menu.MenuRegistryEnumerate()
	if len(styles) == 0 {
		t.Fatal("menu registry contains zero styles")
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
			policy := menu.DefaultPolicy()
			policy.Substyle = style.SubstyleOf(s.Name())

			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithDimensions(width, height),
				testsnapshot.WithMode("menu"),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithDisplayCategory(testsnapshot.CategoryFor(reqs.Capability)),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(func() {
					menu.SetPolicy(menu.DefaultPolicy())
				}),
				testsnapshot.WithPreRender(func() {
					menu.SetPolicy(policy)
				}),
			)

			testsnapshot.VerifyAll(t, pngPath, width, height)
		})
	}
}

// TestMenuGIFSnapshots records someone browsing the menu on the square median
// panel: the selection steps down through every entry, one press each
// framesPerPress frames, and back up to the top. Runs after the PNG test,
// which clears the snapshot directory.
func TestMenuGIFSnapshots(t *testing.T) {
	const framesPerPress = 15 // two presses a second at 33 ms frames
	const name = "color-fast-240x240"
	n := len(menu.Items())
	var presses []action.Action
	for i := 1; i < n; i++ {
		presses = append(presses, action.Down)
	}
	for i := 1; i < n; i++ {
		presses = append(presses, action.Up)
	}
	policy := menu.DefaultPolicy()
	policy.Substyle = style.SubstyleOf(name)
	t.Cleanup(func() { menu.SetPolicy(menu.DefaultPolicy()) })
	testsnapshot.RenderGIFSet(t, "menu", snapshotOutputDir,
		testsnapshot.SelectGIFStyles(menu.MenuRegistryEnumerate(), name),
		testsnapshot.WithFrameCount(framesPerPress*(len(presses)+2)),
		testsnapshot.WithReset(func() { menu.SetPolicy(menu.DefaultPolicy()) }),
		testsnapshot.WithPreRender(func() { menu.SetPolicy(policy) }),
		testsnapshot.WithActions(func(frame int) []action.Action {
			if i := frame/framesPerPress - 1; frame%framesPerPress == 0 && i >= 0 && i < len(presses) {
				return []action.Action{presses[i]}
			}
			return nil
		}),
	)
}
