package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 240x240 panels (square).

var MonoFast240x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 240},
	p:  Params{BuildFn: buildMonoFast240x240},
}

func buildMonoFast240x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast240x240BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast240x240Bars},
}

func buildMonoFast240x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast240x240FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildMonoFast240x240Focus},
}

func buildMonoFast240x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow240x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240},
	p:  Params{BuildFn: buildMonoSlow240x240},
}

func buildMonoSlow240x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow240x240BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow240x240Bars},
}

func buildMonoSlow240x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow240x240FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildMonoSlow240x240Focus},
}

func buildMonoSlow240x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast240x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast240x240},
}

func buildGrayscaleFast240x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast240x240BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast240x240Bars},
}

func buildGrayscaleFast240x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast240x240FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildGrayscaleFast240x240Focus},
}

func buildGrayscaleFast240x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow240x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240},
	p:  Params{BuildFn: buildGrayscaleSlow240x240},
}

func buildGrayscaleSlow240x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow240x240BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow240x240Bars},
}

func buildGrayscaleSlow240x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow240x240FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildGrayscaleSlow240x240Focus},
}

func buildGrayscaleSlow240x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast240x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240},
	p:  Params{BuildFn: buildColorFast240x240},
}

func buildColorFast240x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast240x240BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast240x240Bars},
}

func buildColorFast240x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast240x240FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildColorFast240x240Focus},
}

func buildColorFast240x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow240x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240},
	p:  Params{BuildFn: buildColorSlow240x240},
}

func buildColorSlow240x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow240x240BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow240x240Bars},
}

func buildColorSlow240x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow240x240FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildColorSlow240x240Focus},
}

func buildColorSlow240x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}
