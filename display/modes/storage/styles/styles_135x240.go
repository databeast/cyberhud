package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 135x240 panels (portrait).

var MonoFast135x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 135, H: 240},
	p:  Params{BuildFn: buildMonoFast135x240},
}

func buildMonoFast135x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast135x240BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 135, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast135x240Bars},
}

func buildMonoFast135x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast135x240FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 135, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildMonoFast135x240Focus},
}

func buildMonoFast135x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow135x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildMonoSlow135x240},
}

func buildMonoSlow135x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow135x240BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow135x240Bars},
}

func buildMonoSlow135x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow135x240FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildMonoSlow135x240Focus},
}

func buildMonoSlow135x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast135x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast135x240},
}

func buildGrayscaleFast135x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast135x240BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast135x240Bars},
}

func buildGrayscaleFast135x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast135x240FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildGrayscaleFast135x240Focus},
}

func buildGrayscaleFast135x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow135x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildGrayscaleSlow135x240},
}

func buildGrayscaleSlow135x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow135x240BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow135x240Bars},
}

func buildGrayscaleSlow135x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow135x240FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildGrayscaleSlow135x240Focus},
}

func buildGrayscaleSlow135x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast135x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240},
	p:  Params{BuildFn: buildColorFast135x240},
}

func buildColorFast135x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast135x240BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast135x240Bars},
}

func buildColorFast135x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast135x240FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildColorFast135x240Focus},
}

func buildColorFast135x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow135x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildColorSlow135x240},
}

func buildColorSlow135x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow135x240BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow135x240Bars},
}

func buildColorSlow135x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow135x240FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildColorSlow135x240Focus},
}

func buildColorSlow135x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}
