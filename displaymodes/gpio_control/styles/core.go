package styles

import (
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/displaymodes/gpio_control/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

type Params struct {
	BuildFn func(data source.Data, ctx style.StyleContext, d def) style.ViewData

	// Decor is this style's decoration defaults (border frame, wallpaper),
	// layered over the mode's. Nil leaves the mode's defaults in charge.
	Decor decorations.Defaults
}

// def is the declaration form of a GPIO-control style. The pin data is the
// view: these styles read no policy.
type def struct {
	id   style.ID
	need style.TextNeed
	p    Params
}

var _ style.Style[source.Data] = def{}

func (d def) ID() style.ID { return d.id }

// DecorationDefaults implements style.DecorationDefaulter.
func (d def) DecorationDefaults() decorations.Defaults { return d.p.Decor }

func (d def) Requirements() style.SurfaceRequirements { return d.id.RequirementsWith(d.need) }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d def) Build(data source.Data, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(data, ctx, d)
	}
	// Every per-panel style is the list: one row per pin, with its mark.
	return rowsBuild(data, ctx, true)
}

// PageRows is how many rows one page of this style holds on the panel in
// ctx, or 0 for the grid, which scrolls itself to the cursor. The mode pages
// the rows by it.
func (d def) PageRows(ctx style.StyleContext) int {
	if d.id.Named == "grid" {
		return 0
	}
	return listCapacity(ctx)
}
