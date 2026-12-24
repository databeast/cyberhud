package styles

// Core assembly for power styles.
//
// Every per-resolution style in this package is declared in that resolution's
// file, styles_<W>x<H>.go, as a def value: a capability and a panel size. A
// plain style is the overview; the battery, rails, events and usb sub-styles
// of each panel are declared beside it with subOf. Every one is built by the
// one adaptive engine in engine.go, which places the headline and rows the
// mode resolved for the sub-style. Params.BuildFn remains as the hook for a
// bespoke layout of one panel.

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Params holds the hand-tweakable knobs for a single per-resolution style. The
// zero value is the adaptive engine with everything the panel can show.
type Params struct {
	// MaxTier caps the font size. Zero means tiercatalog.TierHuge.
	MaxTier tiercatalog.Tier

	// NoGraph drops the battery voltage graph.
	NoGraph bool

	// NoGlyph drops the large status glyph, NoPips the pip strip, and
	// NoChrome the corner brackets.
	NoGlyph, NoPips, NoChrome bool

	// BuildFn is the style's own build function. When set it replaces the
	// engine; it may call [build] and add to the view it returns.
	BuildFn func(v source.View, ctx style.StyleContext, d def) style.ViewData
}

// def is the declaration form of a power style: its identity (capability,
// panel size and optional sub-style) and its layout tweaks. It implements
// style.Style[source.View].
type def struct {
	id style.ID
	p  Params
}

var _ style.Style[source.View] = def{}

// subOf is the sub-style of the plain style d: the same panel, showing sub.
// Each panel's sub-styles are declared next to its plain style; replace the
// call with a def literal to tune one alone.
func subOf(d def, sub string) def {
	d.id.Sub = sub
	return d
}

func (d def) ID() style.ID { return d.id }

func (d def) Requirements() style.SurfaceRequirements { return d.id.Requirements() }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d def) Build(v source.View, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(v, ctx, d)
	}
	return build(v, ctx, d.p)
}
