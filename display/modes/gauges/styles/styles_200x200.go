package styles

import (
	"github.com/databeast/cyberhud/display/modes/gauges/source"
	"github.com/databeast/cyberhud/display/style"
)

// Gauges style declarations for 200x200 panels (square).

var GrayscaleSlow200x200Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildGrayscaleSlow200x200},
}

func buildGrayscaleSlow200x200(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}

var ColorSlow200x200Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildColorSlow200x200},
}

func buildColorSlow200x200(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}
