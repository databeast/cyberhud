package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 250x122 panels (landscape).

var GrayscaleSlow250x122Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildGrayscaleSlow250x122},
}

func buildGrayscaleSlow250x122(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow250x122BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow250x122Bars},
}

func buildGrayscaleSlow250x122Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow250x122FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "focus"},
	p:  Params{BuildFn: buildGrayscaleSlow250x122Focus},
}

func buildGrayscaleSlow250x122Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow250x122Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildColorSlow250x122},
}

func buildColorSlow250x122(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow250x122BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow250x122Bars},
}

func buildColorSlow250x122Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow250x122FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "focus"},
	p:  Params{BuildFn: buildColorSlow250x122Focus},
}

func buildColorSlow250x122Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}
