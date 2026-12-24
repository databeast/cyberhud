package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 320x480 panels (portrait).

var MonoSlow320x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480},
	p:  Params{BuildFn: buildMonoSlow320x480},
}

func buildMonoSlow320x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow320x480BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow320x480Bars},
}

func buildMonoSlow320x480Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow320x480FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoSlow320x480Focus},
}

func buildMonoSlow320x480Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast320x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480},
	p:  Params{BuildFn: buildGrayscaleFast320x480},
}

func buildGrayscaleFast320x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast320x480BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast320x480Bars},
}

func buildGrayscaleFast320x480Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast320x480FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleFast320x480Focus},
}

func buildGrayscaleFast320x480Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow320x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480},
	p:  Params{BuildFn: buildGrayscaleSlow320x480},
}

func buildGrayscaleSlow320x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow320x480BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow320x480Bars},
}

func buildGrayscaleSlow320x480Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow320x480FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow320x480Focus},
}

func buildGrayscaleSlow320x480Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast320x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480},
	p:  Params{BuildFn: buildColorFast320x480},
}

func buildColorFast320x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast320x480BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast320x480Bars},
}

func buildColorFast320x480Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast320x480FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorFast320x480Focus},
}

func buildColorFast320x480Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow320x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480},
	p:  Params{BuildFn: buildColorSlow320x480},
}

func buildColorSlow320x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow320x480BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow320x480Bars},
}

func buildColorSlow320x480Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow320x480FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow320x480Focus},
}

func buildColorSlow320x480Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow320x480HardwareStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoSlow320x480Hardware},
}

func buildMonoSlow320x480Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoSlow320x480DevicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "devices"},
	p:  Params{BuildFn: buildMonoSlow320x480Devices},
}

func buildMonoSlow320x480Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleFast320x480HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleFast320x480Hardware},
}

func buildGrayscaleFast320x480Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleFast320x480DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleFast320x480Devices},
}

func buildGrayscaleFast320x480Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleSlow320x480HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow320x480Hardware},
}

func buildGrayscaleSlow320x480Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow320x480DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow320x480Devices},
}

func buildGrayscaleSlow320x480Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorFast320x480HardwareStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorFast320x480Hardware},
}

func buildColorFast320x480Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorFast320x480DevicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "devices"},
	p:  Params{BuildFn: buildColorFast320x480Devices},
}

func buildColorFast320x480Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow320x480HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow320x480Hardware},
}

func buildColorSlow320x480Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow320x480DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow320x480Devices},
}

func buildColorSlow320x480Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
