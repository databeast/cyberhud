package styles

// Core layout assembly for dashboard styles.
//
// Every per-resolution style in this package is declared as a `styleDef` value
// in its styles_WxH.go file: its style.ID, the text it needs, and a Params
// block of hand-tweakable layout selection. Edit declarations there for
// display-specific tuning, or set Params.BuildFn for a fully bespoke layout.

import (
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modes/dashboard/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Layout selects the shared dashboard builder family for a declaration.
type Layout uint8

const (
	LayoutGrayscaleDashboard Layout = iota
	LayoutColorSkeleton
	LayoutColorFastSkeleton
	LayoutCompactLandscape
	LayoutCompactPortrait
)

// Params holds the hand-tweakable knobs for a single per-resolution style.
// The zero value selects the mono skeleton layout.
type Params struct {
	Layout  Layout
	BuildFn func(data source.View, ctx style.StyleContext, d styleDef) style.ViewData

	// Decor is this style's decoration defaults (border frame, wallpaper),
	// layered over the mode's. Nil leaves the mode's defaults in charge.
	Decor decorations.Defaults
}

// styleDef is the declaration form of a dashboard style: its identity, the
// text it needs the panel to hold, and its layout tweaks. It implements
// style.Style[source.View].
type styleDef struct {
	id   style.ID
	need style.TextNeed
	p    Params
}

var _ style.Style[source.View] = styleDef{}

func (d styleDef) ID() style.ID { return d.id }

// DecorationDefaults implements style.DecorationDefaulter.
func (d styleDef) DecorationDefaults() decorations.Defaults { return d.p.Decor }

func (d styleDef) Requirements() style.SurfaceRequirements { return d.id.RequirementsWith(d.need) }

func (d styleDef) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d styleDef) Build(v source.View, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(v, ctx, d)
	}
	switch d.p.Layout {
	case LayoutGrayscaleDashboard:
		return buildGrayscaleDashboard(v.DashboardContent, ctx)
	case LayoutColorSkeleton:
		return buildColorSkeleton(v.DashboardContent, ctx)
	case LayoutColorFastSkeleton:
		return buildColorFastSkeleton(v.DashboardContent, ctx)
	case LayoutCompactLandscape:
		return compactLandscapeLayout(v, ctx)
	case LayoutCompactPortrait:
		return compactPorttraitLayout(v, ctx)
	default:
		return buildMonoSkeleton(v.DashboardContent, ctx)
	}
}
