package styles

// Core assembly for stemma styles.
//
// Every per-resolution style in this package is declared in that resolution's
// file, styles_<W>x<H>.go, as a def value: a name, the surface requirements it
// targets, and a Params block, together with its own build function
// (Params.BuildFn). A build function calls one of the layout engines in this
// package, each of which places a source.Snapshot on the panel:
//
//   - listBuild (list.go): one row per device with a status icon.
//   - summaryBuild (summary.go): one line counting the devices that answered.
//   - posterBuild (poster.go): a header over a centered device list.
//
// Tune a panel through its Params, add calls after the engine in its build
// function, or replace the engine call there with a bespoke layout.
// styles_pattern.go has worked examples.
//
// Styles only place. What a row says, its color, its icon and the counts are
// all decided before a style runs, in source.NewSnapshot.

import (
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// Params holds the hand-tweakable knobs for a single per-resolution style.
type Params struct {
	// MaxTier caps the font size of the list and summary layouts. Empty
	// means tiercatalog.TierLarge.
	MaxTier tiercatalog.Tier

	// HeaderText is the poster layout's header; empty means "STEMMA QT".
	HeaderText string

	// Decor is this style's decoration defaults (border frame, wallpaper),
	// layered over the mode's. Nil leaves the mode's defaults in charge.
	Decor decorations.Defaults

	// BuildFn is the style's own build function and its entry point. Every
	// shipped style sets one (see the styles_WxH.go files): it calls a layout
	// engine with these Params first, then may add its own calls to the view,
	// or it may skip the engines and lay the panel out by hand.
	BuildFn func(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData
}

// def is the declaration form of a stemma style: name + surface requirements
// + layout tweaks. It implements style.Style[source.Snapshot, source.Policy].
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

func (d def) Build(snap source.Snapshot, pol source.Policy, ctx style.StyleContext) style.ViewData {
	return d.p.BuildFn(snap, pol, ctx, d)
}
