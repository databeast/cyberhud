package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 128x128 panels (square).

var MonoFast128x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128},
	p:  Params{BuildFn: buildMonoFast128x128},
}

func buildMonoFast128x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast128x128BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast128x128Bars},
}

func buildMonoFast128x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast128x128FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128, Sub: "focus"},
	p:  Params{BuildFn: buildMonoFast128x128Focus},
}

func buildMonoFast128x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow128x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128},
	p:  Params{BuildFn: buildMonoSlow128x128},
}

func buildMonoSlow128x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow128x128BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow128x128Bars},
}

func buildMonoSlow128x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow128x128FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128, Sub: "focus"},
	p:  Params{BuildFn: buildMonoSlow128x128Focus},
}

func buildMonoSlow128x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast128x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast128x128},
}

func buildGrayscaleFast128x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast128x128BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast128x128Bars},
}

func buildGrayscaleFast128x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast128x128FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: "focus"},
	p:  Params{BuildFn: buildGrayscaleFast128x128Focus},
}

func buildGrayscaleFast128x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow128x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow128x128},
}

func buildGrayscaleSlow128x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow128x128BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow128x128Bars},
}

func buildGrayscaleSlow128x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow128x128FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128, Sub: "focus"},
	p:  Params{BuildFn: buildGrayscaleSlow128x128Focus},
}

func buildGrayscaleSlow128x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast128x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128},
	p:  Params{BuildFn: buildColorFast128x128},
}

func buildColorFast128x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast128x128BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast128x128Bars},
}

func buildColorFast128x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast128x128FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: "focus"},
	p:  Params{BuildFn: buildColorFast128x128Focus},
}

func buildColorFast128x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow128x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128},
	p:  Params{BuildFn: buildColorSlow128x128},
}

func buildColorSlow128x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow128x128BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow128x128Bars},
}

func buildColorSlow128x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow128x128FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128, Sub: "focus"},
	p:  Params{BuildFn: buildColorSlow128x128Focus},
}

func buildColorSlow128x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}
