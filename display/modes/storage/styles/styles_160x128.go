package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 160x128 panels (landscape).

var MonoFast160x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128},
	p:  Params{BuildFn: buildMonoFast160x128},
}

func buildMonoFast160x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast160x128BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast160x128Bars},
}

func buildMonoFast160x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast160x128FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128, Sub: "focus"},
	p:  Params{BuildFn: buildMonoFast160x128Focus},
}

func buildMonoFast160x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow160x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildMonoSlow160x128},
}

func buildMonoSlow160x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow160x128BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow160x128Bars},
}

func buildMonoSlow160x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow160x128FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128, Sub: "focus"},
	p:  Params{BuildFn: buildMonoSlow160x128Focus},
}

func buildMonoSlow160x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast160x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast160x128},
}

func buildGrayscaleFast160x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast160x128BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast160x128Bars},
}

func buildGrayscaleFast160x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast160x128FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128, Sub: "focus"},
	p:  Params{BuildFn: buildGrayscaleFast160x128Focus},
}

func buildGrayscaleFast160x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow160x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow160x128},
}

func buildGrayscaleSlow160x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow160x128BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow160x128Bars},
}

func buildGrayscaleSlow160x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow160x128FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128, Sub: "focus"},
	p:  Params{BuildFn: buildGrayscaleSlow160x128Focus},
}

func buildGrayscaleSlow160x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast160x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128},
	p:  Params{BuildFn: buildColorFast160x128},
}

func buildColorFast160x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast160x128BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast160x128Bars},
}

func buildColorFast160x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast160x128FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128, Sub: "focus"},
	p:  Params{BuildFn: buildColorFast160x128Focus},
}

func buildColorFast160x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow160x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildColorSlow160x128},
}

func buildColorSlow160x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow160x128BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow160x128Bars},
}

func buildColorSlow160x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow160x128FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128, Sub: "focus"},
	p:  Params{BuildFn: buildColorSlow160x128Focus},
}

func buildColorSlow160x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}
