package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 264x176 panels (landscape).

var GrayscaleSlow264x176Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildGrayscaleSlow264x176},
}

func buildGrayscaleSlow264x176(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow264x176BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow264x176Bars},
}

func buildGrayscaleSlow264x176Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow264x176FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: "focus"},
	p:  Params{BuildFn: buildGrayscaleSlow264x176Focus},
}

func buildGrayscaleSlow264x176Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow264x176Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildColorSlow264x176},
}

func buildColorSlow264x176(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow264x176BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow264x176Bars},
}

func buildColorSlow264x176Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow264x176FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: "focus"},
	p:  Params{BuildFn: buildColorSlow264x176Focus},
}

func buildColorSlow264x176Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}
