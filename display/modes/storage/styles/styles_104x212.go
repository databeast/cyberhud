package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 104x212 panels (portrait).

var GrayscaleSlow104x212Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212},
	p:  Params{BuildFn: buildGrayscaleSlow104x212},
}

func buildGrayscaleSlow104x212(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow104x212BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow104x212Bars},
}

func buildGrayscaleSlow104x212Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow104x212FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: "focus"},
	p:  Params{BuildFn: buildGrayscaleSlow104x212Focus},
}

func buildGrayscaleSlow104x212Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow104x212Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212},
	p:  Params{BuildFn: buildColorSlow104x212},
}

func buildColorSlow104x212(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow104x212BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow104x212Bars},
}

func buildColorSlow104x212Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow104x212FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: "focus"},
	p:  Params{BuildFn: buildColorSlow104x212Focus},
}

func buildColorSlow104x212Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}
