package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 15x7 panels (LED matrix).

var GrayscaleFast15x7Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7},
	p:  Params{BuildFn: buildGrayscaleFast15x7},
}

func buildGrayscaleFast15x7(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast15x7BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast15x7Bars},
}

func buildGrayscaleFast15x7Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast15x7FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleFast15x7Focus},
}

func buildGrayscaleFast15x7Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast15x7HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleFast15x7Hardware},
}

func buildGrayscaleFast15x7Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleFast15x7DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleFast15x7Devices},
}

func buildGrayscaleFast15x7Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
