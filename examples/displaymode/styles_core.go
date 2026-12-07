package displaymode

// Style plumbing and the shared engine for the template.
//
// This is the same shape as the canonical example, display/modes/systemd:
// every supported panel is a def (name + surface requirements + Params) with
// its own build function, grouped one file per resolution (styles_WxH.go).
// Each build function may
//
//  1. call the shared engine, templateBuild, and return its view (the default),
//  2. call the engine and then add its own calls (see buildColorFast800x480),
//  3. ignore the shared code entirely and write its own layout from scratch
//     (see buildColorFast240x240Graphics, which calls loadWallBuild in
//     style_graphics_example.go).
//
// Params also carries knobs that tune the engine for one panel without any
// code. Keep every def's Params and build function even when they only call
// the engine: they are the hook for changing that one panel later.

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// templatePaddingPct is the inset the engine lays out against. It is passed to
// ctx.Layout and returned as ViewData.PaddingPct, so the renderer draws into the
// same content area the rows were centred in.
const templatePaddingPct = 0

// Params holds one panel's knobs and its build function.
type Params struct {
	// MaxTier caps the font size the engine picks. Zero means TierLarge.
	MaxTier tiercatalog.Tier

	// BuildFn is the style's own build function and its entry point. Every
	// def in the styles_WxH.go files sets one.
	BuildFn func(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData
}

// def is the declaration form of a template style. It implements
// style.Style[Snapshot, Policy].
type def struct {
	name string
	reqs style.SurfaceRequirements
	p    Params
}

var _ style.Style[Snapshot, Policy] = def{}

func (d def) Name() string { return d.name }

func (d def) Requirements() style.SurfaceRequirements { return d.reqs }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.reqs, hints)
}

// Build runs the style's own build function. A def declared without one still
// renders, through the shared engine.
func (d def) Build(snap Snapshot, pol Policy, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(snap, pol, ctx, d)
	}
	return templateBuild(snap, pol, ctx, d.p)
}

// templateBuild is the shared engine: it lays out the mode's rows, centred,
// at the largest font that fits, following the style-layout recipe:
//
//  1. ctx.Layout for the bridge, with one padding constant;
//  2. measure with ctx.Metrics of the tier it will emit, sizing DOWN until the
//     text fits (never truncate: the fonts are ASCII-only and an ellipsis
//     renders as a missing-glyph box);
//  3. solve the rows once with LayoutRows;
//  4. return the whole solution in ViewData so the renderer re-derives nothing.
//
// The template's Snapshot is empty, so it shows one placeholder row. A real
// mode builds its rows from the snapshot, which arrives fully resolved: a
// style decides only where things go, never what the data means or when.
func templateBuild(snap Snapshot, pol Policy, ctx style.StyleContext, p Params) style.ViewData {
	bridge := ctx.Layout(templatePaddingPct)
	if bridge.AvailableContentWidth() <= 0 || bridge.AvailableContentHeight() <= 0 {
		return style.ViewData{Items: []string{"(too small)"}}
	}

	lines := []string{"(template)"}

	ceiling := p.MaxTier
	if ceiling == "" {
		ceiling = tiercatalog.TierLarge
	}
	tier := ctx.FitTierOrSmallest(lines[0], bridge.AvailableContentWidth(), ceiling)
	m := ctx.Metrics(tier)

	inputs := make([]layout.RowInput, len(lines))
	tiers := make([]tiercatalog.Tier, len(lines))
	for i, l := range lines {
		inputs[i] = layout.RowInput{TextLen: len([]rune(l)), Font: m}
		tiers[i] = tier
	}
	result := bridge.LayoutRows(inputs)

	return style.ViewData{
		Items:        lines,
		Tiers:        tiers,
		LineOffsets:  result.Offsets,
		OffsetY:      result.OffsetY,
		RowHeights:   result.RowHeights,
		Spacing:      result.Spacing,
		VisibleCount: result.VisibleCount,
		PaddingPct:   templatePaddingPct,
	}
}
