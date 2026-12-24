package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 32x128 panels (tiny).

var MonoFast32x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128},
	p:  Params{BuildFn: buildMonoFast32x128},
}

func buildMonoFast32x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoFast32x128BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast32x128Bars},
}

func buildMonoFast32x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast32x128FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoFast32x128Focus},
}

func buildMonoFast32x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow32x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128},
	p:  Params{BuildFn: buildMonoSlow32x128},
}

func buildMonoSlow32x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow32x128BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow32x128Bars},
}

func buildMonoSlow32x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow32x128FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoSlow32x128Focus},
}

func buildMonoSlow32x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow32x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow32x128},
}

func buildGrayscaleSlow32x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow32x128BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow32x128Bars},
}

func buildGrayscaleSlow32x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow32x128FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow32x128Focus},
}

func buildGrayscaleSlow32x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow32x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128},
	p:  Params{BuildFn: buildColorSlow32x128},
}

func buildColorSlow32x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow32x128BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow32x128Bars},
}

func buildColorSlow32x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow32x128FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow32x128Focus},
}

func buildColorSlow32x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoFast32x128HardwareStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoFast32x128Hardware},
}

func buildMonoFast32x128Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoFast32x128DevicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128, Sub: "devices"},
	p:  Params{BuildFn: buildMonoFast32x128Devices},
}

func buildMonoFast32x128Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var MonoSlow32x128HardwareStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoSlow32x128Hardware},
}

func buildMonoSlow32x128Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoSlow32x128DevicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128, Sub: "devices"},
	p:  Params{BuildFn: buildMonoSlow32x128Devices},
}

func buildMonoSlow32x128Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleSlow32x128HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow32x128Hardware},
}

func buildGrayscaleSlow32x128Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow32x128DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow32x128Devices},
}

func buildGrayscaleSlow32x128Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow32x128HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow32x128Hardware},
}

func buildColorSlow32x128Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow32x128DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow32x128Devices},
}

func buildColorSlow32x128Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
