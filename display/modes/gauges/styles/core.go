package styles

import (
	"github.com/databeast/cyberhud/display/modes/gauges/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// Params tunes the shared gauge engine for one panel. BuildFn is the style's
// own build function; it calls the engine (gaugeBuild) and may add to or
// replace what it builds.
type Params struct {
	// LabelTier is the largest font tier a label is drawn in when the
	// policy's label_tier is auto; the zero value is TierNormal. A value is
	// drawn one tier larger.
	LabelTier tiercatalog.Tier

	BuildFn func(source.View, style.StyleContext, def) style.ViewData
}

// def is the declaration form of a gauges style: one panel's capability and
// size, and its tweaks.
type def struct {
	id style.ID
	p  Params
}

var _ style.Style[source.View] = def{}

func (d def) ID() style.ID                            { return d.id }
func (d def) Requirements() style.SurfaceRequirements { return d.id.Requirements() }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d def) Build(v source.View, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(v, ctx, d)
	}
	return gaugeBuild(v, ctx, d.p)
}
