package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 320x240 panels (landscape).

var MonoFast320x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 240},
	p:  Params{BuildFn: buildMonoFast320x240},
}

func buildMonoFast320x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast320x240BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast320x240Bars},
}

func buildMonoFast320x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast320x240FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildMonoFast320x240Focus},
}

func buildMonoFast320x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow320x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildMonoSlow320x240},
}

func buildMonoSlow320x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow320x240BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow320x240Bars},
}

func buildMonoSlow320x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow320x240FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildMonoSlow320x240Focus},
}

func buildMonoSlow320x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast320x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast320x240},
}

func buildGrayscaleFast320x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast320x240BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast320x240Bars},
}

func buildGrayscaleFast320x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast320x240FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildGrayscaleFast320x240Focus},
}

func buildGrayscaleFast320x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow320x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildGrayscaleSlow320x240},
}

func buildGrayscaleSlow320x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow320x240BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow320x240Bars},
}

func buildGrayscaleSlow320x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow320x240FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildGrayscaleSlow320x240Focus},
}

func buildGrayscaleSlow320x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast320x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240},
	p:  Params{BuildFn: buildColorFast320x240},
}

func buildColorFast320x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast320x240BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast320x240Bars},
}

func buildColorFast320x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast320x240FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildColorFast320x240Focus},
}

func buildColorFast320x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow320x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildColorSlow320x240},
}

func buildColorSlow320x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow320x240BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow320x240Bars},
}

func buildColorSlow320x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow320x240FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240, Sub: "focus"},
	p:  Params{BuildFn: buildColorSlow320x240Focus},
}

func buildColorSlow320x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}
