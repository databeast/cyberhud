package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 300x400 panels (portrait).

var GrayscaleSlow300x400Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400},
	p:  Params{BuildFn: buildGrayscaleSlow300x400},
}

func buildGrayscaleSlow300x400(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow300x400BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow300x400Bars},
}

func buildGrayscaleSlow300x400Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow300x400FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow300x400Focus},
}

func buildGrayscaleSlow300x400Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow300x400Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400},
	p:  Params{BuildFn: buildColorSlow300x400},
}

func buildColorSlow300x400(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow300x400BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow300x400Bars},
}

func buildColorSlow300x400Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow300x400FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow300x400Focus},
}

func buildColorSlow300x400Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow300x400HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow300x400Hardware},
}

func buildGrayscaleSlow300x400Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow300x400DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow300x400Devices},
}

func buildGrayscaleSlow300x400Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow300x400HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow300x400Hardware},
}

func buildColorSlow300x400Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow300x400DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow300x400Devices},
}

func buildColorSlow300x400Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
