package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 128x160 panels (portrait).

var MonoSlow128x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildMonoSlow128x160},
}

func buildMonoSlow128x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow128x160BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow128x160Bars},
}

func buildMonoSlow128x160Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow128x160FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoSlow128x160Focus},
}

func buildMonoSlow128x160Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast128x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160},
	p:  Params{BuildFn: buildGrayscaleFast128x160},
}

func buildGrayscaleFast128x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast128x160BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast128x160Bars},
}

func buildGrayscaleFast128x160Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast128x160FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleFast128x160Focus},
}

func buildGrayscaleFast128x160Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow128x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildGrayscaleSlow128x160},
}

func buildGrayscaleSlow128x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow128x160BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow128x160Bars},
}

func buildGrayscaleSlow128x160Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow128x160FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow128x160Focus},
}

func buildGrayscaleSlow128x160Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast128x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160},
	p:  Params{BuildFn: buildColorFast128x160},
}

func buildColorFast128x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast128x160BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast128x160Bars},
}

func buildColorFast128x160Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast128x160FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorFast128x160Focus},
}

func buildColorFast128x160Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow128x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildColorSlow128x160},
}

func buildColorSlow128x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow128x160BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow128x160Bars},
}

func buildColorSlow128x160Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow128x160FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow128x160Focus},
}

func buildColorSlow128x160Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow128x160HardwareStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoSlow128x160Hardware},
}

func buildMonoSlow128x160Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoSlow128x160DevicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "devices"},
	p:  Params{BuildFn: buildMonoSlow128x160Devices},
}

func buildMonoSlow128x160Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleFast128x160HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleFast128x160Hardware},
}

func buildGrayscaleFast128x160Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleFast128x160DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleFast128x160Devices},
}

func buildGrayscaleFast128x160Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleSlow128x160HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow128x160Hardware},
}

func buildGrayscaleSlow128x160Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow128x160DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow128x160Devices},
}

func buildGrayscaleSlow128x160Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorFast128x160HardwareStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorFast128x160Hardware},
}

func buildColorFast128x160Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorFast128x160DevicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "devices"},
	p:  Params{BuildFn: buildColorFast128x160Devices},
}

func buildColorFast128x160Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow128x160HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow128x160Hardware},
}

func buildColorSlow128x160Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow128x160DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow128x160Devices},
}

func buildColorSlow128x160Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
