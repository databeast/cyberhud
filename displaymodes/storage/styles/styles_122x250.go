package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 122x250 panels (portrait).

var MonoFast122x250Style = def{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250},
	p:  Params{BuildFn: buildMonoFast122x250},
}

func buildMonoFast122x250(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast122x250BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast122x250Bars},
}

func buildMonoFast122x250Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast122x250FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoFast122x250Focus},
}

func buildMonoFast122x250Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow122x250Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildMonoSlow122x250},
}

func buildMonoSlow122x250(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow122x250BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow122x250Bars},
}

func buildMonoSlow122x250Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow122x250FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoSlow122x250Focus},
}

func buildMonoSlow122x250Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast122x250Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250},
	p:  Params{BuildFn: buildGrayscaleFast122x250},
}

func buildGrayscaleFast122x250(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast122x250BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast122x250Bars},
}

func buildGrayscaleFast122x250Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast122x250FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleFast122x250Focus},
}

func buildGrayscaleFast122x250Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow122x250Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildGrayscaleSlow122x250},
}

func buildGrayscaleSlow122x250(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow122x250BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow122x250Bars},
}

func buildGrayscaleSlow122x250Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow122x250FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow122x250Focus},
}

func buildGrayscaleSlow122x250Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast122x250Style = def{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250},
	p:  Params{BuildFn: buildColorFast122x250},
}

func buildColorFast122x250(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast122x250BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast122x250Bars},
}

func buildColorFast122x250Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast122x250FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorFast122x250Focus},
}

func buildColorFast122x250Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow122x250Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildColorSlow122x250},
}

func buildColorSlow122x250(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow122x250BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow122x250Bars},
}

func buildColorSlow122x250Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow122x250FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow122x250Focus},
}

func buildColorSlow122x250Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoFast122x250HardwareStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoFast122x250Hardware},
}

func buildMonoFast122x250Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoFast122x250DevicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250, Sub: "devices"},
	p:  Params{BuildFn: buildMonoFast122x250Devices},
}

func buildMonoFast122x250Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var MonoSlow122x250HardwareStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoSlow122x250Hardware},
}

func buildMonoSlow122x250Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoSlow122x250DevicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250, Sub: "devices"},
	p:  Params{BuildFn: buildMonoSlow122x250Devices},
}

func buildMonoSlow122x250Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleFast122x250HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleFast122x250Hardware},
}

func buildGrayscaleFast122x250Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleFast122x250DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleFast122x250Devices},
}

func buildGrayscaleFast122x250Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleSlow122x250HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow122x250Hardware},
}

func buildGrayscaleSlow122x250Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow122x250DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow122x250Devices},
}

func buildGrayscaleSlow122x250Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorFast122x250HardwareStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorFast122x250Hardware},
}

func buildColorFast122x250Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorFast122x250DevicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250, Sub: "devices"},
	p:  Params{BuildFn: buildColorFast122x250Devices},
}

func buildColorFast122x250Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow122x250HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow122x250Hardware},
}

func buildColorSlow122x250Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow122x250DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow122x250Devices},
}

func buildColorSlow122x250Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
