package styles

import (
	"github.com/databeast/cyberhud/display/modes/gauges/source"
	"github.com/databeast/cyberhud/display/style"
)

// Gauges style declarations for 80x160 panels (portrait).

var MonoSlow80x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildMonoSlow80x160},
}

func buildMonoSlow80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}

var GrayscaleSlow80x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildGrayscaleSlow80x160},
}

func buildGrayscaleSlow80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}

var GrayscaleFast80x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160},
	p:  Params{BuildFn: buildGrayscaleFast80x160},
}

func buildGrayscaleFast80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}

var ColorSlow80x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildColorSlow80x160},
}

func buildColorSlow80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}

var ColorFast80x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160},
	p:  Params{BuildFn: buildColorFast80x160},
}

func buildColorFast80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}
