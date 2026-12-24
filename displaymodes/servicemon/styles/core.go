package styles

// Core assembly for servicemon styles.
//
// Every per-resolution style in this package is declared in that resolution's
// file, styles_<W>x<H>.go, as a def value: its identity (capability and panel
// size) and a Params block, together with its own build function
// (Params.BuildFn). Each build function calls the one adaptive engine,
// listBuild (list.go), which picks the widest column set that fits the panel
// at the largest font that does. Tune a panel through its Params, add calls
// after the engine in its build function, or replace the engine call with a
// layout of its own.

import (
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
)

// Params holds the hand-tweakable knobs of one per-resolution style. The zero
// value is the adaptive engine at its default look.
type Params struct {
	// MaxTier caps the font size. Zero means the region's normal size.
	MaxTier tiercatalog.Tier

	// NoChrome drops the corner brackets.
	NoChrome bool

	// Decor is this style's decoration defaults (border frame, wallpaper),
	// layered over the mode's. Nil leaves the mode's defaults in charge.
	Decor decorations.Defaults

	// BuildFn is the style's own build function and its entry point. Every
	// shipped style sets one (see the styles_WxH.go files): it calls listBuild
	// with these Params first, then may add its own calls to the view, or it
	// may skip the engine and lay the panel out by hand.
	BuildFn func(v source.View, ctx style.StyleContext, d def) style.ViewData
}

// def is the declaration form of a servicemon style: its identity (capability
// and panel size, from which its name and requirements both come) and its
// layout tweaks. It implements style.Style[source.View].
type def struct {
	id style.ID
	p  Params
}

var _ style.Style[source.View] = def{}

func (d def) ID() style.ID { return d.id }

// DecorationDefaults implements style.DecorationDefaulter.
func (d def) DecorationDefaults() decorations.Defaults { return d.p.Decor }

func (d def) Requirements() style.SurfaceRequirements { return d.id.RequirementsWith(style.TextNeed{}) }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

// Build runs the style's own build function. A def declared without one (not
// the case for any shipped style) still renders, through the shared engine.
func (d def) Build(v source.View, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(v, ctx, d)
	}
	return listBuild(v, ctx, d.p)
}

// PageRows is how many ports a page of this style holds for v on the panel of
// ctx, which is every one of them when they all fit. The mode asks so it can
// page the list.
func (d def) PageRows(v source.View, ctx style.StyleContext) int {
	return solve(v, ctx, d.p).perPage
}
