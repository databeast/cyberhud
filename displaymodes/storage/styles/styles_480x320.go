package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 480x320 panels (landscape).

var MonoFast480x320Style = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 320},
	p:  Params{BuildFn: buildMonoFast480x320},
}

func buildMonoFast480x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast480x320BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 320, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast480x320Bars},
}

func buildMonoFast480x320Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast480x320FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 320, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoFast480x320Focus},
}

func buildMonoFast480x320Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow480x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildMonoSlow480x320},
}

func buildMonoSlow480x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow480x320BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow480x320Bars},
}

func buildMonoSlow480x320Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow480x320FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoSlow480x320Focus},
}

func buildMonoSlow480x320Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast480x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320},
	p:  Params{BuildFn: buildGrayscaleFast480x320},
}

func buildGrayscaleFast480x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast480x320BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast480x320Bars},
}

func buildGrayscaleFast480x320Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast480x320FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleFast480x320Focus},
}

func buildGrayscaleFast480x320Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow480x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildGrayscaleSlow480x320},
}

func buildGrayscaleSlow480x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow480x320BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow480x320Bars},
}

func buildGrayscaleSlow480x320Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow480x320FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow480x320Focus},
}

func buildGrayscaleSlow480x320Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast480x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320},
	p:  Params{BuildFn: buildColorFast480x320},
}

func buildColorFast480x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast480x320BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast480x320Bars},
}

func buildColorFast480x320Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast480x320FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorFast480x320Focus},
}

func buildColorFast480x320Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow480x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildColorSlow480x320},
}

func buildColorSlow480x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow480x320BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow480x320Bars},
}

func buildColorSlow480x320Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow480x320FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow480x320Focus},
}

func buildColorSlow480x320Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoFast480x320HardwareStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 320, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoFast480x320Hardware},
}

func buildMonoFast480x320Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoFast480x320DevicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 320, Sub: "devices"},
	p:  Params{BuildFn: buildMonoFast480x320Devices},
}

func buildMonoFast480x320Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var MonoSlow480x320HardwareStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoSlow480x320Hardware},
}

func buildMonoSlow480x320Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoSlow480x320DevicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: "devices"},
	p:  Params{BuildFn: buildMonoSlow480x320Devices},
}

func buildMonoSlow480x320Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleFast480x320HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleFast480x320Hardware},
}

func buildGrayscaleFast480x320Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleFast480x320DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleFast480x320Devices},
}

func buildGrayscaleFast480x320Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleSlow480x320HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow480x320Hardware},
}

func buildGrayscaleSlow480x320Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow480x320DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow480x320Devices},
}

func buildGrayscaleSlow480x320Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorFast480x320HardwareStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorFast480x320Hardware},
}

func buildColorFast480x320Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorFast480x320DevicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "devices"},
	p:  Params{BuildFn: buildColorFast480x320Devices},
}

func buildColorFast480x320Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow480x320HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow480x320Hardware},
}

func buildColorSlow480x320Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow480x320DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow480x320Devices},
}

func buildColorSlow480x320Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
