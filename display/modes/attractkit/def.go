package attractkit

import (
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// How a single-scene attract mode declares its styles.
//
// Every supported resolution has its own file in the mode's styles package,
// styles_<W>x<H>.go, holding one declaration (a Def) and one build function per
// capability at that size. A Def and its function are the unit of change:
// editing one panel's look touches that pair in one file and nothing else.
//
// Each build function calls the mode's engine first (the mode's stageBuild,
// which runs Stage on the mode's scene) and returns its view; anything after
// that call is this panel's own. For example, to add something to a big panel:
//
//	func buildColorFast800x480(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
//		vd := stageBuild(snap, pol, ctx, d.Params)
//		// A big panel has room for more.
//		return vd
//	}
//
// The scene itself is drawn in the mode's scene package, sized to the panel from
// the canvas it is given; a style does not draw it, it places the finished
// picture and chooses which effects the panel gets.

// Params holds the hand-tweakable knobs for a single per-resolution style. The
// zero value is the engine with every effect the panel supports.
type Params struct {
	// Decor is this style's decoration defaults (border frame, wallpaper),
	// layered over the mode's. Nil leaves the mode's defaults in charge.
	Decor decorations.Defaults
	// BuildFn is the style's own build function and its entry point.
	BuildFn func(snap Snapshot, pol Policy, ctx style.StyleContext, d Def) style.ViewData
}

// Def is the declaration form of a style: a name, the surface requirements it
// targets, and its Params. It implements style.Style[Snapshot, Policy].
type Def struct {
	StyleName string
	Reqs      style.SurfaceRequirements
	Params    Params
}

var _ style.Style[Snapshot, Policy] = Def{}

func (d Def) Name() string { return d.StyleName }

// DecorationDefaults implements style.DecorationDefaulter.
func (d Def) DecorationDefaults() decorations.Defaults { return d.Params.Decor }

func (d Def) Requirements() style.SurfaceRequirements { return d.Reqs }

func (d Def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Reqs, hints)
}

// Build runs the style's build function. A Def declared without one draws
// nothing.
func (d Def) Build(snap Snapshot, pol Policy, ctx style.StyleContext) style.ViewData {
	if d.Params.BuildFn == nil {
		vd := style.ViewData{}
		style.GuardEmptyItems(&vd)
		return vd
	}
	return d.Params.BuildFn(snap, pol, ctx, d)
}
