package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 128x64 panels (landscape).

var MonoFast128x64Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64},
	p:  Params{BuildFn: buildMonoFast128x64},
}

func buildMonoFast128x64(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast128x64BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast128x64Bars},
}

func buildMonoFast128x64Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast128x64FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoFast128x64Focus},
}

func buildMonoFast128x64Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow128x64Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64},
	p:  Params{BuildFn: buildMonoSlow128x64},
}

func buildMonoSlow128x64(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow128x64BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow128x64Bars},
}

func buildMonoSlow128x64Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow128x64FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoSlow128x64Focus},
}

func buildMonoSlow128x64Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast128x64Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64},
	p:  Params{BuildFn: buildGrayscaleFast128x64},
}

func buildGrayscaleFast128x64(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast128x64BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast128x64Bars},
}

func buildGrayscaleFast128x64Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast128x64FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleFast128x64Focus},
}

func buildGrayscaleFast128x64Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow128x64Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64},
	p:  Params{BuildFn: buildGrayscaleSlow128x64},
}

func buildGrayscaleSlow128x64(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow128x64BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow128x64Bars},
}

func buildGrayscaleSlow128x64Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow128x64FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow128x64Focus},
}

func buildGrayscaleSlow128x64Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast128x64Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 64},
	p:  Params{BuildFn: buildColorFast128x64},
}

func buildColorFast128x64(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast128x64BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 64, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast128x64Bars},
}

func buildColorFast128x64Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast128x64FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 64, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorFast128x64Focus},
}

func buildColorFast128x64Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow128x64Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64},
	p:  Params{BuildFn: buildColorSlow128x64},
}

func buildColorSlow128x64(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow128x64BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow128x64Bars},
}

func buildColorSlow128x64Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow128x64FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow128x64Focus},
}

func buildColorSlow128x64Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoFast128x64HardwareStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoFast128x64Hardware},
}

func buildMonoFast128x64Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoFast128x64DevicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "devices"},
	p:  Params{BuildFn: buildMonoFast128x64Devices},
}

func buildMonoFast128x64Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var MonoSlow128x64HardwareStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoSlow128x64Hardware},
}

func buildMonoSlow128x64Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoSlow128x64DevicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64, Sub: "devices"},
	p:  Params{BuildFn: buildMonoSlow128x64Devices},
}

func buildMonoSlow128x64Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleFast128x64HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleFast128x64Hardware},
}

func buildGrayscaleFast128x64Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleFast128x64DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleFast128x64Devices},
}

func buildGrayscaleFast128x64Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleSlow128x64HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow128x64Hardware},
}

func buildGrayscaleSlow128x64Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow128x64DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow128x64Devices},
}

func buildGrayscaleSlow128x64Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorFast128x64HardwareStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 64, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorFast128x64Hardware},
}

func buildColorFast128x64Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorFast128x64DevicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 64, Sub: "devices"},
	p:  Params{BuildFn: buildColorFast128x64Devices},
}

func buildColorFast128x64Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow128x64HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow128x64Hardware},
}

func buildColorSlow128x64Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow128x64DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow128x64Devices},
}

func buildColorSlow128x64Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
