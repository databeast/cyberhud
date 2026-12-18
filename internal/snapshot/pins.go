package snapshot

import (
	"testing"

	"github.com/databeast/cyberhud/display/modeid"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// SnapshotHints are the region hints a snapshot of the style named name gets
// on a width x height panel: the panel of the style's own capability, as
// RenderSnapshot builds it for WithDisplayCategory(CategoryForName(name)).
func SnapshotHints(t *testing.T, name string, width, height int) textlayout.TextHints {
	t.Helper()
	cfg := applyDefaults([]SnapshotOption{
		WithDimensions(width, height),
		WithDisplayCategory(CategoryForName(name)),
		WithOutputDir(t.TempDir()),
		// The region is only asked for its hints; its mode never activates.
		WithMode("snapshot-hints"),
	})
	resolveColorMode(cfg)
	return newDisplay(t, cfg, createPanel(t, cfg)).RegionManager.Regions()[0].TextHints()
}

// AssertPins checks the way snapshot tests select a style: setting the mode's
// substyle to the style's sub-style and rendering on a panel of the style's
// size and capability. resolve returns the name of the style the mode draws
// for those hints and sub-style. It fails for every style this does not
// select, since its snapshot would draw a different style under its name.
func AssertPins(t *testing.T, pins []StyleInfo, resolve func(hints textlayout.TextHints, substyle string) string) {
	t.Helper()
	for _, p := range pins {
		hints := SnapshotHints(t, p.Name, p.Width, p.Height)
		sub := p.Substyle
		if got := resolve(hints, sub); got != p.Name {
			t.Errorf("%s: substyle %q on its own %dx%d panel draws %s", p.Name, sub, p.Width, p.Height, got)
		}
	}
}

// AssertSubstylePins is AssertPins for a test that can reach the mode's
// registry: it resolves with style.ResolveStyle directly.
func AssertSubstylePins[M any](t *testing.T, modeID modeid.ID, reg *style.Registry[M]) {
	t.Helper()
	AssertPins(t, FromRegistry(reg), func(hints textlayout.TextHints, sub string) string {
		return style.ResolveStyle(reg, hints, modeID, sub).Style.ID().Name()
	})
}
