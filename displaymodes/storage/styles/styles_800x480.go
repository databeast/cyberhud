package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 800x480 panels (landscape).

var MonoFast800x480Style = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480},
	p:  Params{BuildFn: buildMonoFast800x480},
}

func buildMonoFast800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast800x480BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast800x480Bars},
}

func buildMonoFast800x480Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast800x480FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoFast800x480Focus},
}

func buildMonoFast800x480Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow800x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildMonoSlow800x480},
}

func buildMonoSlow800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow800x480BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow800x480Bars},
}

func buildMonoSlow800x480Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow800x480FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoSlow800x480Focus},
}

func buildMonoSlow800x480Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast800x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
	p:  Params{BuildFn: buildGrayscaleFast800x480},
}

func buildGrayscaleFast800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast800x480BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast800x480Bars},
}

func buildGrayscaleFast800x480Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast800x480FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleFast800x480Focus},
}

func buildGrayscaleFast800x480Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow800x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildGrayscaleSlow800x480},
}

func buildGrayscaleSlow800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow800x480BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow800x480Bars},
}

func buildGrayscaleSlow800x480Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow800x480FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow800x480Focus},
}

func buildGrayscaleSlow800x480Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast800x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480},
	p:  Params{BuildFn: buildColorFast800x480},
}

func buildColorFast800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast800x480BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast800x480Bars},
}

func buildColorFast800x480Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast800x480FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorFast800x480Focus},
}

func buildColorFast800x480Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow800x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildColorSlow800x480},
}

func buildColorSlow800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow800x480BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow800x480Bars},
}

func buildColorSlow800x480Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow800x480FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow800x480Focus},
}

func buildColorSlow800x480Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoFast800x480HardwareStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoFast800x480Hardware},
}

func buildMonoFast800x480Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoFast800x480DevicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480, Sub: "devices"},
	p:  Params{BuildFn: buildMonoFast800x480Devices},
}

func buildMonoFast800x480Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var MonoSlow800x480HardwareStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoSlow800x480Hardware},
}

func buildMonoSlow800x480Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoSlow800x480DevicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: "devices"},
	p:  Params{BuildFn: buildMonoSlow800x480Devices},
}

func buildMonoSlow800x480Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleFast800x480HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleFast800x480Hardware},
}

func buildGrayscaleFast800x480Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleFast800x480DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleFast800x480Devices},
}

func buildGrayscaleFast800x480Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleSlow800x480HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow800x480Hardware},
}

func buildGrayscaleSlow800x480Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow800x480DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow800x480Devices},
}

func buildGrayscaleSlow800x480Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorFast800x480HardwareStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorFast800x480Hardware},
}

func buildColorFast800x480Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorFast800x480DevicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "devices"},
	p:  Params{BuildFn: buildColorFast800x480Devices},
}

func buildColorFast800x480Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow800x480HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow800x480Hardware},
}

func buildColorSlow800x480Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow800x480DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow800x480Devices},
}

func buildColorSlow800x480Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
