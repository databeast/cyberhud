package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 13x9 panels (LED matrix).

var ColorFast13x9Style = def{
	id: style.ID{Cap: style.ColorFast, W: 13, H: 9},
	p:  Params{BuildFn: buildColorFast13x9},
}

func buildColorFast13x9(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast13x9BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 13, H: 9, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast13x9Bars},
}

func buildColorFast13x9Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast13x9FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 13, H: 9, Sub: "focus"},
	p:  Params{BuildFn: buildColorFast13x9Focus},
}

func buildColorFast13x9Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}
