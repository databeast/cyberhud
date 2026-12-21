package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Params holds the hand-tweakable knobs for a single storage style. BuildFn is
// the style's own build function; it calls its variant's layout (buildBarsStyle
// or buildFocusStyle) and may add to or replace it.
type Params struct {
	BuildFn func(v source.View, ctx style.StyleContext, d def) style.ViewData
}

// def is the declaration form of a storage style: its identity, the text it
// needs the panel to hold, and its layout tweaks. It implements
// style.Style[source.View].
type def struct {
	id   style.ID
	need style.TextNeed
	p    Params
}

var _ style.Style[source.View] = def{}

func (d def) ID() style.ID                            { return d.id }
func (d def) Requirements() style.SurfaceRequirements { return d.id.RequirementsWith(d.need) }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d def) Build(v source.View, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(v, ctx, d)
	}
	return buildBarsStyle(v, ctx, d)
}
