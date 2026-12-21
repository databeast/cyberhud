package styles

import (
	"github.com/databeast/cyberhud/display/modes/gauges/source"
	"github.com/databeast/cyberhud/display/style"
)

// Gauges style declarations for 176x264 panels (portrait).

var GrayscaleSlow176x264Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildGrayscaleSlow176x264},
}

func buildGrayscaleSlow176x264(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}

var ColorSlow176x264Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildColorSlow176x264},
}

func buildColorSlow176x264(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}
