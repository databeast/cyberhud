package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 400x300 panels (landscape).

var GrayscaleSlow400x300Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300},
	p:  Params{BuildFn: buildGrayscaleSlow400x300},
}

func buildGrayscaleSlow400x300(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow400x300BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow400x300Bars},
}

func buildGrayscaleSlow400x300Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow400x300FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300, Sub: "focus"},
	p:  Params{BuildFn: buildGrayscaleSlow400x300Focus},
}

func buildGrayscaleSlow400x300Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow400x300Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300},
	p:  Params{BuildFn: buildColorSlow400x300},
}

func buildColorSlow400x300(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow400x300BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow400x300Bars},
}

func buildColorSlow400x300Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow400x300FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300, Sub: "focus"},
	p:  Params{BuildFn: buildColorSlow400x300Focus},
}

func buildColorSlow400x300Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}
