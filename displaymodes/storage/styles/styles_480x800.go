package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 480x800 panels (portrait).

var GrayscaleFast480x800Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800},
	p:  Params{BuildFn: buildGrayscaleFast480x800},
}

func buildGrayscaleFast480x800(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast480x800BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast480x800Bars},
}

func buildGrayscaleFast480x800Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast480x800FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleFast480x800Focus},
}

func buildGrayscaleFast480x800Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow480x800Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800},
	p:  Params{BuildFn: buildGrayscaleSlow480x800},
}

func buildGrayscaleSlow480x800(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow480x800BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow480x800Bars},
}

func buildGrayscaleSlow480x800Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow480x800FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow480x800Focus},
}

func buildGrayscaleSlow480x800Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast480x800Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800},
	p:  Params{BuildFn: buildColorFast480x800},
}

func buildColorFast480x800(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast480x800BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast480x800Bars},
}

func buildColorFast480x800Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast480x800FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorFast480x800Focus},
}

func buildColorFast480x800Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow480x800Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800},
	p:  Params{BuildFn: buildColorSlow480x800},
}

func buildColorSlow480x800(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow480x800BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow480x800Bars},
}

func buildColorSlow480x800Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow480x800FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow480x800Focus},
}

func buildColorSlow480x800Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast480x800HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleFast480x800Hardware},
}

func buildGrayscaleFast480x800Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleFast480x800DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleFast480x800Devices},
}

func buildGrayscaleFast480x800Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleSlow480x800HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow480x800Hardware},
}

func buildGrayscaleSlow480x800Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow480x800DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow480x800Devices},
}

func buildGrayscaleSlow480x800Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorFast480x800HardwareStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorFast480x800Hardware},
}

func buildColorFast480x800Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorFast480x800DevicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "devices"},
	p:  Params{BuildFn: buildColorFast480x800Devices},
}

func buildColorFast480x800Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow480x800HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow480x800Hardware},
}

func buildColorSlow480x800Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow480x800DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow480x800Devices},
}

func buildColorSlow480x800Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
