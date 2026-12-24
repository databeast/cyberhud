package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 80x160 panels (portrait).

var MonoSlow80x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildMonoSlow80x160},
}

func buildMonoSlow80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow80x160BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow80x160Bars},
}

func buildMonoSlow80x160Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow80x160FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoSlow80x160Focus},
}

func buildMonoSlow80x160Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast80x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160},
	p:  Params{BuildFn: buildGrayscaleFast80x160},
}

func buildGrayscaleFast80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast80x160BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast80x160Bars},
}

func buildGrayscaleFast80x160Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast80x160FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleFast80x160Focus},
}

func buildGrayscaleFast80x160Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow80x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildGrayscaleSlow80x160},
}

func buildGrayscaleSlow80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow80x160BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow80x160Bars},
}

func buildGrayscaleSlow80x160Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow80x160FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow80x160Focus},
}

func buildGrayscaleSlow80x160Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast80x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160},
	p:  Params{BuildFn: buildColorFast80x160},
}

func buildColorFast80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast80x160BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast80x160Bars},
}

func buildColorFast80x160Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast80x160FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorFast80x160Focus},
}

func buildColorFast80x160Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow80x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildColorSlow80x160},
}

func buildColorSlow80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow80x160BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow80x160Bars},
}

func buildColorSlow80x160Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow80x160FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow80x160Focus},
}

func buildColorSlow80x160Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow80x160HardwareStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoSlow80x160Hardware},
}

func buildMonoSlow80x160Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoSlow80x160DevicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "devices"},
	p:  Params{BuildFn: buildMonoSlow80x160Devices},
}

func buildMonoSlow80x160Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleFast80x160HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleFast80x160Hardware},
}

func buildGrayscaleFast80x160Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleFast80x160DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleFast80x160Devices},
}

func buildGrayscaleFast80x160Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleSlow80x160HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow80x160Hardware},
}

func buildGrayscaleSlow80x160Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow80x160DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow80x160Devices},
}

func buildGrayscaleSlow80x160Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorFast80x160HardwareStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorFast80x160Hardware},
}

func buildColorFast80x160Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorFast80x160DevicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "devices"},
	p:  Params{BuildFn: buildColorFast80x160Devices},
}

func buildColorFast80x160Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow80x160HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow80x160Hardware},
}

func buildColorSlow80x160Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow80x160DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow80x160Devices},
}

func buildColorSlow80x160Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
