package styles

// Core assembly for hacking styles.
//
// Every per-resolution style is declared in that resolution's file,
// styles_<W>x<H>.go, as a def: a name, the surface requirements it targets,
// and a Params block with its own build function (Params.BuildFn). Each build
// function calls one engine, stageBuild (stage.go), which draws the frame's
// scene at the panel's size and runs the frame's effects over it. Tune a panel
// through its Params, add calls after the engine in its build function, or
// replace the engine call with a bespoke layout. styles_pattern.go has worked
// examples.

import (
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modes/attract_hacking/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Params holds the hand-tweakable knobs for a single per-resolution style. The
// zero value is the engine with every effect the panel supports.
type Params struct {
	// Decor is this style's decoration defaults (border frame, wallpaper),
	// layered over the mode's. Nil leaves the mode's defaults in charge.
	Decor decorations.Defaults
	// BuildFn is the style's own build function and its entry point. Every
	// shipped style sets one: it calls stageBuild with these Params first,
	// then may add its own calls to the view, or lay the panel out by hand.
	BuildFn func(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData
}

// def is the declaration form of a hacking style. It implements
// style.Style[source.Snapshot, source.Policy].
type def struct {
	name string
	reqs style.SurfaceRequirements
	p    Params
}

var _ style.Style[source.Snapshot, source.Policy] = def{}

func (d def) Name() string { return d.name }

// DecorationDefaults implements style.DecorationDefaulter.
func (d def) DecorationDefaults() decorations.Defaults { return d.p.Decor }

func (d def) Requirements() style.SurfaceRequirements { return d.reqs }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.reqs, hints)
}

// Build runs the style's own build function, or the shared engine for a def
// declared without one.
func (d def) Build(snap source.Snapshot, pol source.Policy, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(snap, pol, ctx, d)
	}
	return stageBuild(snap, pol, ctx, d.p)
}
