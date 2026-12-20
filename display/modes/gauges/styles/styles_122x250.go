package styles

import (
	"github.com/databeast/cyberhud/display/modes/gauges/source"
	"github.com/databeast/cyberhud/display/style"
)

// Gauges style declarations for 122x250 panels (portrait).

var GrayscaleSlow122x250Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildGrayscaleSlow122x250},
}

func buildGrayscaleSlow122x250(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}

var ColorSlow122x250Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildColorSlow122x250},
}

func buildColorSlow122x250(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}
