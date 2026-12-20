package styles

import (
	"github.com/databeast/cyberhud/display/modes/gauges/source"
	"github.com/databeast/cyberhud/display/style"
)

// Gauges style declarations for 15x7 panels (LED matrix).

var GrayscaleFast15x7Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7},
	p:  Params{BuildFn: buildGrayscaleFast15x7},
}

func buildGrayscaleFast15x7(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}
