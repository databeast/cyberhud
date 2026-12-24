package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 128x32 panels (tiny).

var MonoFast128x32Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32},
	p:  Params{BuildFn: buildMonoFast128x32},
}

func buildMonoFast128x32(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoFast128x32BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast128x32Bars},
}

func buildMonoFast128x32Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast128x32FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoFast128x32Focus},
}

func buildMonoFast128x32Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow128x32Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32},
	p:  Params{BuildFn: buildMonoSlow128x32},
}

func buildMonoSlow128x32(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow128x32BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow128x32Bars},
}

func buildMonoSlow128x32Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow128x32FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoSlow128x32Focus},
}

func buildMonoSlow128x32Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast128x32Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 32},
	p:  Params{BuildFn: buildGrayscaleFast128x32},
}

func buildGrayscaleFast128x32(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast128x32BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 32, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast128x32Bars},
}

func buildGrayscaleFast128x32Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast128x32FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 32, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleFast128x32Focus},
}

func buildGrayscaleFast128x32Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow128x32Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32},
	p:  Params{BuildFn: buildGrayscaleSlow128x32},
}

func buildGrayscaleSlow128x32(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow128x32BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow128x32Bars},
}

func buildGrayscaleSlow128x32Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow128x32FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow128x32Focus},
}

func buildGrayscaleSlow128x32Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast128x32Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 32},
	p:  Params{BuildFn: buildColorFast128x32},
}

func buildColorFast128x32(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast128x32BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 32, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast128x32Bars},
}

func buildColorFast128x32Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast128x32FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 32, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorFast128x32Focus},
}

func buildColorFast128x32Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow128x32Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32},
	p:  Params{BuildFn: buildColorSlow128x32},
}

func buildColorSlow128x32(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow128x32BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow128x32Bars},
}

func buildColorSlow128x32Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow128x32FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow128x32Focus},
}

func buildColorSlow128x32Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoFast128x32HardwareStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoFast128x32Hardware},
}

func buildMonoFast128x32Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoFast128x32DevicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32, Sub: "devices"},
	p:  Params{BuildFn: buildMonoFast128x32Devices},
}

func buildMonoFast128x32Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var MonoSlow128x32HardwareStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoSlow128x32Hardware},
}

func buildMonoSlow128x32Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoSlow128x32DevicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32, Sub: "devices"},
	p:  Params{BuildFn: buildMonoSlow128x32Devices},
}

func buildMonoSlow128x32Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleFast128x32HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 32, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleFast128x32Hardware},
}

func buildGrayscaleFast128x32Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleFast128x32DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 32, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleFast128x32Devices},
}

func buildGrayscaleFast128x32Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleSlow128x32HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow128x32Hardware},
}

func buildGrayscaleSlow128x32Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow128x32DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow128x32Devices},
}

func buildGrayscaleSlow128x32Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorFast128x32HardwareStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 32, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorFast128x32Hardware},
}

func buildColorFast128x32Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorFast128x32DevicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 32, Sub: "devices"},
	p:  Params{BuildFn: buildColorFast128x32Devices},
}

func buildColorFast128x32Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow128x32HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow128x32Hardware},
}

func buildColorSlow128x32Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow128x32DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow128x32Devices},
}

func buildColorSlow128x32Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
