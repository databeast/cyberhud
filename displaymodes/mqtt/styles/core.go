package styles

import (
	"github.com/databeast/cyberhud/display/feedkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Params holds a style's own build function.
type Params struct {
	BuildFn func(feedkit.Data, style.StyleContext, def) style.ViewData
}

// def is the declaration form of an MQTT style. The feed data is the view:
// mqtt's styles read no policy.
type def struct {
	id style.ID
	p  Params
}

var _ style.Style[feedkit.Data] = def{}

func (d def) ID() style.ID { return d.id }

func (d def) Requirements() style.SurfaceRequirements { return d.id.Requirements() }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d def) Build(data feedkit.Data, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(data, ctx, d)
	}
	return style.ViewData{}
}
