package styles

// Core assembly for thermal styles.
//
// Every per-resolution style in this package is declared in that resolution's
// file, styles_<W>x<H>.go, as a def value: its style.ID and a Params block,
// together with its own build function
// (Params.BuildFn). Each build function calls one layout engine, the
// style_<layout>.go file that matches the style's variant. pattern.go
// has the full pattern and worked examples.

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Params holds the hand-tweakable knobs for a single thermal style.
type Params struct {
	// BuildFn is the style's own build function and its entry point. Every
	// shipped style sets one (see the styles_WxH.go files): it calls a layout
	// engine, then may add its own calls to the view, or it may skip the
	// engine and lay the panel out by hand.
	BuildFn func(v source.View, ctx style.StyleContext, d def) style.ViewData
}

// def is the declaration form of a thermal style: its identity (capability,
// size and layout variant, from which its name and requirements both come)
// and its layout tweaks. It implements style.Style[source.View].
type def struct {
	id style.ID
	p  Params
}

var _ style.Style[source.View] = def{}

func (d def) ID() style.ID { return d.id }

func (d def) Requirements() style.SurfaceRequirements {
	return style.SurfaceRequirements{MinWidth: d.id.W, MinHeight: d.id.H, Capability: d.id.Cap}
}

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

// Build runs the style's own build function. A def declared without one (not
// the case for any shipped style) still renders, through the overview layout.
func (d def) Build(v source.View, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(v, ctx, d)
	}
	return buildOverviewStyle(v, ctx, d)
}
