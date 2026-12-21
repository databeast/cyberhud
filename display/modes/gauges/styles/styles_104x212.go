package styles

import (
	"github.com/databeast/cyberhud/display/modes/gauges/source"
	"github.com/databeast/cyberhud/display/style"
)

// Gauges style declarations for 104x212 panels (portrait).

var GrayscaleSlow104x212Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212},
	p:  Params{BuildFn: buildGrayscaleSlow104x212},
}

func buildGrayscaleSlow104x212(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}

var ColorSlow104x212Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212},
	p:  Params{BuildFn: buildColorSlow104x212},
}

func buildColorSlow104x212(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}
