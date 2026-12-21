package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 16x8 panels (LED matrix).

var GrayscaleFast16x8Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 16, H: 8},
	p:  Params{BuildFn: buildGrayscaleFast16x8},
}

func buildGrayscaleFast16x8(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast16x8BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 16, H: 8, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast16x8Bars},
}

func buildGrayscaleFast16x8Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast16x8FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 16, H: 8, Sub: "focus"},
	p:  Params{BuildFn: buildGrayscaleFast16x8Focus},
}

func buildGrayscaleFast16x8Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}
