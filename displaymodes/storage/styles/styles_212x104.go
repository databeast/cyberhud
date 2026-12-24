package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 212x104 panels (landscape).

var GrayscaleSlow212x104Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildGrayscaleSlow212x104},
}

func buildGrayscaleSlow212x104(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow212x104BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow212x104Bars},
}

func buildGrayscaleSlow212x104Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow212x104FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow212x104Focus},
}

func buildGrayscaleSlow212x104Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow212x104Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildColorSlow212x104},
}

func buildColorSlow212x104(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow212x104BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow212x104Bars},
}

func buildColorSlow212x104Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow212x104FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow212x104Focus},
}

func buildColorSlow212x104Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow212x104HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow212x104Hardware},
}

func buildGrayscaleSlow212x104Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow212x104DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow212x104Devices},
}

func buildGrayscaleSlow212x104Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow212x104HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow212x104Hardware},
}

func buildColorSlow212x104Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow212x104DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow212x104Devices},
}

func buildColorSlow212x104Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
