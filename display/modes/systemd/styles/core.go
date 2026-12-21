package styles

// Core assembly for systemd styles.
//
// Every per-resolution style in this package is declared in that resolution's
// file, styles_<W>x<H>.go, as a def value: a name, the surface
// requirements it targets, and a Params block, together with its own build
// function (Params.BuildFn). Each build function calls one adaptive engine,
// ladderBuild (ladder.go), which picks the richest layout form that fits the
// panel. Tune a panel through its Params, add calls after the engine in its
// build function, or replace the engine call there with a bespoke layout.
// pattern.go has worked examples.

import (
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// Form is a layout form of the boot ladder, from richest to most compact.
type Form int

const (
	// FormAuto picks the richest form that fits the panel (the zero value).
	FormAuto Form = iota
	// FormLadder is every rung, a spacer, then the footer.
	FormLadder
	// FormTight is every rung then the footer, no spacer.
	FormTight
	// FormFocus is the stage pips, the current rung, and the footer.
	FormFocus
	// FormPips is the stage pips alone, for panels too small for text.
	FormPips
)

// Params holds the hand-tweakable knobs for a single per-resolution style. The
// zero value is the adaptive engine with every flourish the panel supports.
type Params struct {
	// Form forces a layout form; FormAuto picks the richest that fits. A forced
	// form that does not fit falls back to the next more compact one.
	Form Form

	// MaxTier caps the font size. Zero means tiercatalog.TierHuge.
	MaxTier tiercatalog.Tier

	// NoChrome drops the corner brackets.
	NoChrome bool

	// Decor is this style's decoration defaults (border frame, wallpaper),
	// layered over the mode's. Nil leaves the mode's defaults in charge; set
	// wallpaper.Use(wallpaper.None) to drop the wallpaper from a style.
	Decor decorations.Defaults

	// BuildFn is the style's own build function and its entry point. Every
	// shipped style sets one (see the styles_WxH.go files): it calls ladderBuild with
	// these Params first, then may add its own calls to the view, or it may
	// skip the engine and lay the panel out by hand.
	BuildFn func(v source.View, ctx style.StyleContext, d def) style.ViewData
}

// def is the declaration form of a systemd style: its identity (capability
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

func (d def) Requirements() style.SurfaceRequirements {
	return style.SurfaceRequirements{MinWidth: d.id.W, MinHeight: d.id.H, Capability: d.id.Cap}
}

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

// Build runs the style's own build function. A def declared without one (not
// the case for any shipped style) still renders, through the shared engine.
func (d def) Build(v source.View, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(v, ctx, d)
	}
	return ladderBuild(v, ctx, d.p)
}
