package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 160x128 panels (landscape).

var MonoFast160x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128},
	p:  Params{BuildFn: buildMonoFast160x128},
}

func buildMonoFast160x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast160x128BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast160x128Bars},
}

func buildMonoFast160x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast160x128FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoFast160x128Focus},
}

func buildMonoFast160x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow160x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildMonoSlow160x128},
}

func buildMonoSlow160x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow160x128BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow160x128Bars},
}

func buildMonoSlow160x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow160x128FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoSlow160x128Focus},
}

func buildMonoSlow160x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast160x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast160x128},
}

func buildGrayscaleFast160x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast160x128BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast160x128Bars},
}

func buildGrayscaleFast160x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast160x128FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleFast160x128Focus},
}

func buildGrayscaleFast160x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow160x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow160x128},
}

func buildGrayscaleSlow160x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow160x128BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow160x128Bars},
}

func buildGrayscaleSlow160x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow160x128FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow160x128Focus},
}

func buildGrayscaleSlow160x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast160x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128},
	p:  Params{BuildFn: buildColorFast160x128},
}

func buildColorFast160x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast160x128BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast160x128Bars},
}

func buildColorFast160x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast160x128FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorFast160x128Focus},
}

func buildColorFast160x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow160x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildColorSlow160x128},
}

func buildColorSlow160x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow160x128BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow160x128Bars},
}

func buildColorSlow160x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow160x128FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow160x128Focus},
}

func buildColorSlow160x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoFast160x128HardwareStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoFast160x128Hardware},
}

func buildMonoFast160x128Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoFast160x128DevicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128, Sub: "devices"},
	p:  Params{BuildFn: buildMonoFast160x128Devices},
}

func buildMonoFast160x128Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var MonoSlow160x128HardwareStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoSlow160x128Hardware},
}

func buildMonoSlow160x128Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoSlow160x128DevicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128, Sub: "devices"},
	p:  Params{BuildFn: buildMonoSlow160x128Devices},
}

func buildMonoSlow160x128Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleFast160x128HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleFast160x128Hardware},
}

func buildGrayscaleFast160x128Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleFast160x128DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleFast160x128Devices},
}

func buildGrayscaleFast160x128Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleSlow160x128HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow160x128Hardware},
}

func buildGrayscaleSlow160x128Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow160x128DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow160x128Devices},
}

func buildGrayscaleSlow160x128Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorFast160x128HardwareStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorFast160x128Hardware},
}

func buildColorFast160x128Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorFast160x128DevicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128, Sub: "devices"},
	p:  Params{BuildFn: buildColorFast160x128Devices},
}

func buildColorFast160x128Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow160x128HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow160x128Hardware},
}

func buildColorSlow160x128Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow160x128DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow160x128Devices},
}

func buildColorSlow160x128Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
