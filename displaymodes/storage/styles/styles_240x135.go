package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 240x135 panels (landscape).

var MonoSlow240x135Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildMonoSlow240x135},
}

func buildMonoSlow240x135(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow240x135BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow240x135Bars},
}

func buildMonoSlow240x135Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow240x135FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoSlow240x135Focus},
}

func buildMonoSlow240x135Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast240x135Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135},
	p:  Params{BuildFn: buildGrayscaleFast240x135},
}

func buildGrayscaleFast240x135(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast240x135BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast240x135Bars},
}

func buildGrayscaleFast240x135Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast240x135FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleFast240x135Focus},
}

func buildGrayscaleFast240x135Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow240x135Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildGrayscaleSlow240x135},
}

func buildGrayscaleSlow240x135(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow240x135BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow240x135Bars},
}

func buildGrayscaleSlow240x135Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow240x135FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow240x135Focus},
}

func buildGrayscaleSlow240x135Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast240x135Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135},
	p:  Params{BuildFn: buildColorFast240x135},
}

func buildColorFast240x135(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast240x135BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast240x135Bars},
}

func buildColorFast240x135Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast240x135FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorFast240x135Focus},
}

func buildColorFast240x135Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow240x135Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildColorSlow240x135},
}

func buildColorSlow240x135(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow240x135BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow240x135Bars},
}

func buildColorSlow240x135Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow240x135FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow240x135Focus},
}

func buildColorSlow240x135Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow240x135HardwareStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoSlow240x135Hardware},
}

func buildMonoSlow240x135Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoSlow240x135DevicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "devices"},
	p:  Params{BuildFn: buildMonoSlow240x135Devices},
}

func buildMonoSlow240x135Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleFast240x135HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleFast240x135Hardware},
}

func buildGrayscaleFast240x135Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleFast240x135DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleFast240x135Devices},
}

func buildGrayscaleFast240x135Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleSlow240x135HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow240x135Hardware},
}

func buildGrayscaleSlow240x135Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow240x135DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow240x135Devices},
}

func buildGrayscaleSlow240x135Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorFast240x135HardwareStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorFast240x135Hardware},
}

func buildColorFast240x135Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorFast240x135DevicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "devices"},
	p:  Params{BuildFn: buildColorFast240x135Devices},
}

func buildColorFast240x135Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow240x135HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow240x135Hardware},
}

func buildColorSlow240x135Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow240x135DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow240x135Devices},
}

func buildColorSlow240x135Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
