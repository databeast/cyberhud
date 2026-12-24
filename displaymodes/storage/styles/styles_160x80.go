package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 160x80 panels (landscape).

var MonoSlow160x80Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildMonoSlow160x80},
}

func buildMonoSlow160x80(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow160x80BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow160x80Bars},
}

func buildMonoSlow160x80Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow160x80FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoSlow160x80Focus},
}

func buildMonoSlow160x80Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast160x80Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80},
	p:  Params{BuildFn: buildGrayscaleFast160x80},
}

func buildGrayscaleFast160x80(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast160x80BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast160x80Bars},
}

func buildGrayscaleFast160x80Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast160x80FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleFast160x80Focus},
}

func buildGrayscaleFast160x80Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow160x80Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildGrayscaleSlow160x80},
}

func buildGrayscaleSlow160x80(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow160x80BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow160x80Bars},
}

func buildGrayscaleSlow160x80Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow160x80FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow160x80Focus},
}

func buildGrayscaleSlow160x80Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast160x80Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80},
	p:  Params{BuildFn: buildColorFast160x80},
}

func buildColorFast160x80(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast160x80BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast160x80Bars},
}

func buildColorFast160x80Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast160x80FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorFast160x80Focus},
}

func buildColorFast160x80Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow160x80Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildColorSlow160x80},
}

func buildColorSlow160x80(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow160x80BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow160x80Bars},
}

func buildColorSlow160x80Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow160x80FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow160x80Focus},
}

func buildColorSlow160x80Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow160x80HardwareStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoSlow160x80Hardware},
}

func buildMonoSlow160x80Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoSlow160x80DevicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "devices"},
	p:  Params{BuildFn: buildMonoSlow160x80Devices},
}

func buildMonoSlow160x80Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleFast160x80HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleFast160x80Hardware},
}

func buildGrayscaleFast160x80Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleFast160x80DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleFast160x80Devices},
}

func buildGrayscaleFast160x80Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleSlow160x80HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow160x80Hardware},
}

func buildGrayscaleSlow160x80Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow160x80DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow160x80Devices},
}

func buildGrayscaleSlow160x80Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorFast160x80HardwareStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorFast160x80Hardware},
}

func buildColorFast160x80Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorFast160x80DevicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "devices"},
	p:  Params{BuildFn: buildColorFast160x80Devices},
}

func buildColorFast160x80Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow160x80HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow160x80Hardware},
}

func buildColorSlow160x80Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow160x80DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow160x80Devices},
}

func buildColorSlow160x80Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
