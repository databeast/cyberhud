package styles

// Core assembly for thermal styles.
//
// Every per-resolution style in this package is declared in that resolution's
// file, styles_<W>x<H>.go, as a def value: a name, the surface requirements it
// targets, and a Params block, together with its own build function
// (Params.BuildFn). Each build function calls one layout engine, the
// style_<layout>.go file that matches the style's variant. styles_pattern.go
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
	BuildFn func(snapshot source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData
}

// def is the declaration form of a thermal style: name + surface requirements
// + layout tweaks. It implements style.Style[source.ThermalSnapshot, source.Policy].
type def struct {
	name string
	reqs style.SurfaceRequirements
	p    Params
}

var _ style.Style[source.ThermalSnapshot, source.Policy] = def{}

func (d def) Name() string { return d.name }

func (d def) Requirements() style.SurfaceRequirements { return d.reqs }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.reqs, hints)
}

// Build runs the style's own build function. A def declared without one (not
// the case for any shipped style) still renders, through the overview layout.
func (d def) Build(snapshot source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(snapshot, pol, ctx, d)
	}
	return buildOverviewStyle(snapshot, pol, ctx, d)
}
