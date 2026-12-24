package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 128x296 panels (portrait).

var MonoFast128x296Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296},
	p:  Params{BuildFn: buildMonoFast128x296},
}

func buildMonoFast128x296(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast128x296BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast128x296Bars},
}

func buildMonoFast128x296Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast128x296FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoFast128x296Focus},
}

func buildMonoFast128x296Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow128x296Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296},
	p:  Params{BuildFn: buildMonoSlow128x296},
}

func buildMonoSlow128x296(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow128x296BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow128x296Bars},
}

func buildMonoSlow128x296Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow128x296FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoSlow128x296Focus},
}

func buildMonoSlow128x296Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast128x296Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296},
	p:  Params{BuildFn: buildGrayscaleFast128x296},
}

func buildGrayscaleFast128x296(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast128x296BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast128x296Bars},
}

func buildGrayscaleFast128x296Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast128x296FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleFast128x296Focus},
}

func buildGrayscaleFast128x296Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow128x296Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296},
	p:  Params{BuildFn: buildGrayscaleSlow128x296},
}

func buildGrayscaleSlow128x296(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow128x296BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow128x296Bars},
}

func buildGrayscaleSlow128x296Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow128x296FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow128x296Focus},
}

func buildGrayscaleSlow128x296Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast128x296Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296},
	p:  Params{BuildFn: buildColorFast128x296},
}

func buildColorFast128x296(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast128x296BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast128x296Bars},
}

func buildColorFast128x296Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast128x296FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorFast128x296Focus},
}

func buildColorFast128x296Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow128x296Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296},
	p:  Params{BuildFn: buildColorSlow128x296},
}

func buildColorSlow128x296(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow128x296BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow128x296Bars},
}

func buildColorSlow128x296Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow128x296FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow128x296Focus},
}

func buildColorSlow128x296Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoFast128x296HardwareStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoFast128x296Hardware},
}

func buildMonoFast128x296Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoFast128x296DevicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296, Sub: "devices"},
	p:  Params{BuildFn: buildMonoFast128x296Devices},
}

func buildMonoFast128x296Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var MonoSlow128x296HardwareStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoSlow128x296Hardware},
}

func buildMonoSlow128x296Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoSlow128x296DevicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296, Sub: "devices"},
	p:  Params{BuildFn: buildMonoSlow128x296Devices},
}

func buildMonoSlow128x296Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleFast128x296HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleFast128x296Hardware},
}

func buildGrayscaleFast128x296Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleFast128x296DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleFast128x296Devices},
}

func buildGrayscaleFast128x296Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleSlow128x296HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow128x296Hardware},
}

func buildGrayscaleSlow128x296Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow128x296DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow128x296Devices},
}

func buildGrayscaleSlow128x296Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorFast128x296HardwareStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorFast128x296Hardware},
}

func buildColorFast128x296Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorFast128x296DevicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296, Sub: "devices"},
	p:  Params{BuildFn: buildColorFast128x296Devices},
}

func buildColorFast128x296Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow128x296HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow128x296Hardware},
}

func buildColorSlow128x296Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow128x296DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow128x296Devices},
}

func buildColorSlow128x296Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
