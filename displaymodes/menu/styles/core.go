package styles

import (
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Params is one menu style's declaration beyond its identity.
type Params struct {
	// BuildFn lays the style out. It is the style's own function, named
	// build<CapabilitySpeedWxH>; see pattern.go.
	BuildFn func(source.MenuSnapshot, style.StyleContext, def) style.ViewData
	// Decor is this style's decoration defaults (border frame, wallpaper),
	// layered over the mode's. Nil leaves the mode's defaults in charge.
	Decor decorations.Defaults
}

// def is the declaration form of a menu style. The snapshot is the view:
// menu's styles read no policy.
type def struct {
	id style.ID
	p  Params
}

var _ style.Style[source.MenuSnapshot] = def{}

func (d def) ID() style.ID { return d.id }

// DecorationDefaults implements style.DecorationDefaulter.
func (d def) DecorationDefaults() decorations.Defaults { return d.p.Decor }

func (d def) Requirements() style.SurfaceRequirements { return d.id.RequirementsWith(style.TextNeed{}) }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d def) Build(data source.MenuSnapshot, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(data, ctx, d)
	}
	return style.ViewData{}
}
