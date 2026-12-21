package styles

// Core assembly for slogans styles.
//
// Every per-resolution style is declared in that resolution's file,
// styles_<W>x<H>.go, as a def: its id (the panel it targets) and a Params
// block with its own build function (Params.BuildFn). Each build
// function calls one adaptive engine, billboardBuild (billboard.go), which sets
// the slogan as large as the panel allows and runs the frame's effects over
// it. Tune a panel through its Params, add calls after the engine in its build
// function, or replace the engine call with a bespoke layout.
// pattern.go has worked examples.

import (
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Form is how a slogan is set on the panel.
type Form int

const (
	// FormAuto sets the slogan whole, word-wrapped, at the largest size that
	// fits, and scrolls it past as a marquee when nothing fits (the zero value).
	FormAuto Form = iota
	// FormMarquee always scrolls the slogan past on one line.
	FormMarquee
)

// Params holds the hand-tweakable knobs for a single per-resolution style. The
// zero value is the adaptive engine with every effect the panel supports.
type Params struct {
	// Form forces a form; FormAuto picks by fit.
	Form Form

	// MaxScale caps how many times the largest font may be blown up for a
	// short slogan on a large panel. Zero means defaultMaxScale; 1 never scales.
	MaxScale int

	// Decor is this style's decoration defaults (border frame, wallpaper),
	// layered over the mode's. Nil leaves the mode's defaults in charge.
	Decor decorations.Defaults

	// BuildFn is the style's own build function and its entry point. Every
	// shipped style sets one: it calls billboardBuild with these Params first,
	// then may add its own calls to the view, or lay the panel out by hand.
	BuildFn func(v source.View, ctx style.StyleContext, d def) style.ViewData
}

// def is the declaration form of a slogans style. It implements
// style.Style[source.View].
type def struct {
	id style.ID
	p  Params
}

var _ style.Style[source.View] = def{}

func (d def) ID() style.ID { return d.id }

// DecorationDefaults implements style.DecorationDefaulter.
func (d def) DecorationDefaults() decorations.Defaults { return d.p.Decor }

func (d def) Requirements() style.SurfaceRequirements { return d.id.Requirements() }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

// Build runs the style's own build function, or the shared engine for a def
// declared without one.
func (d def) Build(v source.View, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(v, ctx, d)
	}
	return billboardBuild(v, ctx, d.p)
}
