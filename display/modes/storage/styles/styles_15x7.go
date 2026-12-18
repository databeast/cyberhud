package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 15x7 panels (LED matrix).

var GrayscaleFast15x7Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7},
	p:  Params{BuildFn: buildGrayscaleFast15x7},
}

func buildGrayscaleFast15x7(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast15x7BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast15x7Bars},
}

func buildGrayscaleFast15x7Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast15x7FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7, Sub: "focus"},
	p:  Params{BuildFn: buildGrayscaleFast15x7Focus},
}

func buildGrayscaleFast15x7Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}
