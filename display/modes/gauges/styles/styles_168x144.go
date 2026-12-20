package styles

import (
	"github.com/databeast/cyberhud/display/modes/gauges/source"
	"github.com/databeast/cyberhud/display/style"
)

// Gauges style declarations for 168x144 panels (landscape).

var MonoFast168x144Style = def{
	id: style.ID{Cap: style.MonoFast, W: 168, H: 144},
	p:  Params{BuildFn: buildMonoFast168x144},
}

func buildMonoFast168x144(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}
