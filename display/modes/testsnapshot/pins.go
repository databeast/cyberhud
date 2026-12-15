package testsnapshot

import (
	"image"
	"testing"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface"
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
	})
	resolveColorMode(cfg)
	panel := createPanel(t, cfg)
	bounds := image.Rect(0, 0, width, height)
	screen := region.ScreenPosition{Bounds: bounds, HintProvider: hintProviderFor(cfg, panel)}
	return region.NewRegionWithScreens("test", bounds, surface.New(bounds), []region.ScreenPosition{screen}, "", 0, 0).TextHints()
}

// PinnedStyle is a style a snapshot test selects: its name and the panel size
// its snapshot renders at.
type PinnedStyle struct {
	Name          string
	Width, Height int
}

// PinnedStyles lists the styles of a registry the way snapshot tests render
// them, skipping styles without a size as the snapshot tests do.
func PinnedStyles[S any, P catalog.ConfigPolicy](styles []style.Style[S, P]) []PinnedStyle {
	var out []PinnedStyle
	for _, s := range styles {
		reqs := s.Requirements()
		if reqs.MinWidth == 0 || reqs.MinHeight == 0 {
			continue
		}
		out = append(out, PinnedStyle{Name: s.Name(), Width: reqs.MinWidth, Height: reqs.MinHeight})
	}
	return out
}

// AssertPins checks the way snapshot tests select a style: setting the mode's
// substyle to the style's sub-style and rendering on a panel of the style's
// size and capability. resolve returns the name of the style the mode draws
// for those hints and sub-style. It fails for every style this does not
// select, since its snapshot would draw a different style under its name.
func AssertPins(t *testing.T, pins []PinnedStyle, resolve func(hints textlayout.TextHints, substyle string) string) {
	t.Helper()
	for _, p := range pins {
		hints := SnapshotHints(t, p.Name, p.Width, p.Height)
		sub := style.SubstyleOf(p.Name)
		if got := resolve(hints, sub); got != p.Name {
			t.Errorf("%s: substyle %q on its own %dx%d panel draws %s", p.Name, sub, p.Width, p.Height, got)
		}
	}
}

// AssertSubstylePins is AssertPins for a test that can reach the mode's
// registry: it resolves with style.ResolveStyle directly.
func AssertSubstylePins[S any, P catalog.ConfigPolicy](t *testing.T, modeID string, reg *style.StyleRegistry[S, P]) {
	t.Helper()
	AssertPins(t, PinnedStyles(reg.Enumerate()), func(hints textlayout.TextHints, sub string) string {
		s, _ := style.ResolveStyle(reg, hints, modeID, sub)
		return s.Name()
	})
}
