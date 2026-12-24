package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 250x122 panels (landscape).

var GrayscaleSlow250x122Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildGrayscaleSlow250x122},
}

func buildGrayscaleSlow250x122(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow250x122BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow250x122Bars},
}

func buildGrayscaleSlow250x122Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow250x122FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow250x122Focus},
}

func buildGrayscaleSlow250x122Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow250x122Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildColorSlow250x122},
}

func buildColorSlow250x122(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow250x122BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow250x122Bars},
}

func buildColorSlow250x122Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow250x122FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow250x122Focus},
}

func buildColorSlow250x122Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow250x122HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow250x122Hardware},
}

func buildGrayscaleSlow250x122Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow250x122DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow250x122Devices},
}

func buildGrayscaleSlow250x122Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow250x122HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow250x122Hardware},
}

func buildColorSlow250x122Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow250x122DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow250x122Devices},
}

func buildColorSlow250x122Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
