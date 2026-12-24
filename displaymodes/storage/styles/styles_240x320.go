package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 240x320 panels (portrait).

var MonoFast240x320Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 320},
	p:  Params{BuildFn: buildMonoFast240x320},
}

func buildMonoFast240x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast240x320BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 320, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast240x320Bars},
}

func buildMonoFast240x320Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast240x320FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 320, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoFast240x320Focus},
}

func buildMonoFast240x320Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow240x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildMonoSlow240x320},
}

func buildMonoSlow240x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow240x320BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow240x320Bars},
}

func buildMonoSlow240x320Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow240x320FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoSlow240x320Focus},
}

func buildMonoSlow240x320Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast240x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320},
	p:  Params{BuildFn: buildGrayscaleFast240x320},
}

func buildGrayscaleFast240x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast240x320BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast240x320Bars},
}

func buildGrayscaleFast240x320Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast240x320FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleFast240x320Focus},
}

func buildGrayscaleFast240x320Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow240x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildGrayscaleSlow240x320},
}

func buildGrayscaleSlow240x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow240x320BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow240x320Bars},
}

func buildGrayscaleSlow240x320Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow240x320FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow240x320Focus},
}

func buildGrayscaleSlow240x320Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast240x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320},
	p:  Params{BuildFn: buildColorFast240x320},
}

func buildColorFast240x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast240x320BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast240x320Bars},
}

func buildColorFast240x320Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast240x320FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorFast240x320Focus},
}

func buildColorFast240x320Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow240x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildColorSlow240x320},
}

func buildColorSlow240x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow240x320BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow240x320Bars},
}

func buildColorSlow240x320Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow240x320FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow240x320Focus},
}

func buildColorSlow240x320Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoFast240x320HardwareStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 320, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoFast240x320Hardware},
}

func buildMonoFast240x320Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoFast240x320DevicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 320, Sub: "devices"},
	p:  Params{BuildFn: buildMonoFast240x320Devices},
}

func buildMonoFast240x320Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var MonoSlow240x320HardwareStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoSlow240x320Hardware},
}

func buildMonoSlow240x320Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoSlow240x320DevicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "devices"},
	p:  Params{BuildFn: buildMonoSlow240x320Devices},
}

func buildMonoSlow240x320Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleFast240x320HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleFast240x320Hardware},
}

func buildGrayscaleFast240x320Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleFast240x320DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleFast240x320Devices},
}

func buildGrayscaleFast240x320Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleSlow240x320HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow240x320Hardware},
}

func buildGrayscaleSlow240x320Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow240x320DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow240x320Devices},
}

func buildGrayscaleSlow240x320Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorFast240x320HardwareStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorFast240x320Hardware},
}

func buildColorFast240x320Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorFast240x320DevicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "devices"},
	p:  Params{BuildFn: buildColorFast240x320Devices},
}

func buildColorFast240x320Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow240x320HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow240x320Hardware},
}

func buildColorSlow240x320Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow240x320DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow240x320Devices},
}

func buildColorSlow240x320Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
