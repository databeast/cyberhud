package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 176x264 panels (portrait).

var GrayscaleSlow176x264Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildGrayscaleSlow176x264},
}

func buildGrayscaleSlow176x264(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow176x264BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow176x264Bars},
}

func buildGrayscaleSlow176x264Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow176x264FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow176x264Focus},
}

func buildGrayscaleSlow176x264Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow176x264Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildColorSlow176x264},
}

func buildColorSlow176x264(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow176x264BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow176x264Bars},
}

func buildColorSlow176x264Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow176x264FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow176x264Focus},
}

func buildColorSlow176x264Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow176x264HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow176x264Hardware},
}

func buildGrayscaleSlow176x264Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow176x264DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow176x264Devices},
}

func buildGrayscaleSlow176x264Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow176x264HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow176x264Hardware},
}

func buildColorSlow176x264Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow176x264DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow176x264Devices},
}

func buildColorSlow176x264Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
