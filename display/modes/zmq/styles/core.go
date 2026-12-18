package styles

import (
	"github.com/databeast/cyberhud/display/modes/zmq/content"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Params holds a style's own build function.
type Params struct {
	BuildFn func(content.ZMQData, style.StyleContext, def) style.ViewData
}

// def is the declaration form of a ZMQ style. The feed data is the view: zmq's
// styles read no policy.
type def struct {
	id style.ID
	p  Params
}

var _ style.Style[content.ZMQData] = def{}

func (d def) ID() style.ID { return d.id }

func (d def) Requirements() style.SurfaceRequirements { return d.id.Requirements() }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d def) Build(data content.ZMQData, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(data, ctx, d)
	}
	return style.ViewData{}
}
