package styles

// Core assembly for qrcode styles.
//
// Every per-resolution style in this package is declared in that resolution's
// file, styles_<W>x<H>.go, as a def value: a name, the surface requirements it
// targets, and a Params block, together with its own build function
// (Params.BuildFn). Each build function calls the shared engine, qrBuild
// (qr.go), which draws the code as large as the panel allows and fits the
// label around it. Tune a panel through its Params, add calls after the engine
// in its build function, or replace the engine call there with a bespoke
// layout.

import (
	"github.com/databeast/cyberhud/display/modes/qrcode/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// Form is a layout form of the code and its label.
type Form int

const (
	// FormAuto picks the form that draws the code largest, with the label (the
	// zero value).
	FormAuto Form = iota
	// FormStacked is the code with the label beneath it.
	FormStacked
	// FormSide is the code with the label beside it.
	FormSide
)

// Params holds the hand-tweakable knobs for a single per-resolution style. The
// zero value is the adaptive engine.
type Params struct {
	// Form forces a layout form; FormAuto picks the best. A forced form that
	// cannot fit falls back to the other.
	Form Form

	// Quiet is the quiet zone around the code, in modules. Zero means 4, the
	// QR specification's width. The engine narrows it to 2 on a panel that
	// cannot spare it.
	Quiet int

	// MaxLabelTier caps the label's font size. Zero means tiercatalog.TierLarge.
	MaxLabelTier tiercatalog.Tier

	// BuildFn is the style's own build function and its entry point. Every
	// shipped style sets one (see the styles_WxH.go files): it calls qrBuild
	// with these Params first, then may add its own calls to the view, or it
	// may skip the engine and lay the panel out by hand.
	BuildFn func(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData
}

// def is the declaration form of a qrcode style: its identity, the text it
// needs the panel to hold, and its layout tweaks. The snapshot is the view:
// qrcode's styles read no policy.
type def struct {
	id   style.ID
	need style.TextNeed
	p    Params
}

var _ style.Style[source.Snapshot] = def{}

func (d def) ID() style.ID { return d.id }

func (d def) Requirements() style.SurfaceRequirements { return d.id.RequirementsWith(d.need) }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

// Build runs the style's own build function. A def declared without one still
// renders, through the shared engine.
func (d def) Build(snap source.Snapshot, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(snap, ctx, d)
	}
	return qrBuild(snap, ctx, d.p)
}
