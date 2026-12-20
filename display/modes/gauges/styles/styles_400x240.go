package styles

import (
	"github.com/databeast/cyberhud/display/modes/gauges/source"
	"github.com/databeast/cyberhud/display/style"
)

// Gauges style declarations for 400x240 panels (landscape).

var MonoFast400x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 240},
	p:  Params{BuildFn: buildMonoFast400x240},
}

func buildMonoFast400x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}
