package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 64x128 panels (portrait).

var MonoFast64x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128},
	p:  Params{BuildFn: buildMonoFast64x128},
}

func buildMonoFast64x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoFast64x128BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast64x128Bars},
}

func buildMonoFast64x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast64x128FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "focus"},
	p:  Params{BuildFn: buildMonoFast64x128Focus},
}

func buildMonoFast64x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow64x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildMonoSlow64x128},
}

func buildMonoSlow64x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow64x128BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow64x128Bars},
}

func buildMonoSlow64x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow64x128FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: "focus"},
	p:  Params{BuildFn: buildMonoSlow64x128Focus},
}

func buildMonoSlow64x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow64x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow64x128},
}

func buildGrayscaleSlow64x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow64x128BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow64x128Bars},
}

func buildGrayscaleSlow64x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow64x128FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: "focus"},
	p:  Params{BuildFn: buildGrayscaleSlow64x128Focus},
}

func buildGrayscaleSlow64x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow64x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildColorSlow64x128},
}

func buildColorSlow64x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow64x128BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow64x128Bars},
}

func buildColorSlow64x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow64x128FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: "focus"},
	p:  Params{BuildFn: buildColorSlow64x128Focus},
}

func buildColorSlow64x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}
