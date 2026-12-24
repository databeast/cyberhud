package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 200x200 panels (square).

var MonoFast200x200Style = def{
	id: style.ID{Cap: style.MonoFast, W: 200, H: 200},
	p:  Params{BuildFn: buildMonoFast200x200},
}

func buildMonoFast200x200(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast200x200BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 200, H: 200, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast200x200Bars},
}

func buildMonoFast200x200Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast200x200FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 200, H: 200, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoFast200x200Focus},
}

func buildMonoFast200x200Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoSlow200x200Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildMonoSlow200x200},
}

func buildMonoSlow200x200(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow200x200BarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200, Sub: "bars"},
	p:  Params{BuildFn: buildMonoSlow200x200Bars},
}

func buildMonoSlow200x200Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoSlow200x200FocusStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoSlow200x200Focus},
}

func buildMonoSlow200x200Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleFast200x200Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200},
	p:  Params{BuildFn: buildGrayscaleFast200x200},
}

func buildGrayscaleFast200x200(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast200x200BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleFast200x200Bars},
}

func buildGrayscaleFast200x200Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleFast200x200FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleFast200x200Focus},
}

func buildGrayscaleFast200x200Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var GrayscaleSlow200x200Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildGrayscaleSlow200x200},
}

func buildGrayscaleSlow200x200(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow200x200BarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "bars"},
	p:  Params{BuildFn: buildGrayscaleSlow200x200Bars},
}

func buildGrayscaleSlow200x200Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var GrayscaleSlow200x200FocusStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "focus-activity"},
	p:  Params{BuildFn: buildGrayscaleSlow200x200Focus},
}

func buildGrayscaleSlow200x200Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorFast200x200Style = def{
	id: style.ID{Cap: style.ColorFast, W: 200, H: 200},
	p:  Params{BuildFn: buildColorFast200x200},
}

func buildColorFast200x200(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast200x200BarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 200, H: 200, Sub: "bars"},
	p:  Params{BuildFn: buildColorFast200x200Bars},
}

func buildColorFast200x200Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorFast200x200FocusStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 200, H: 200, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorFast200x200Focus},
}

func buildColorFast200x200Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow200x200Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildColorSlow200x200},
}

func buildColorSlow200x200(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow200x200BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow200x200Bars},
}

func buildColorSlow200x200Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow200x200FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow200x200Focus},
}

func buildColorSlow200x200Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoFast200x200HardwareStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 200, H: 200, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoFast200x200Hardware},
}

func buildMonoFast200x200Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoFast200x200DevicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 200, H: 200, Sub: "devices"},
	p:  Params{BuildFn: buildMonoFast200x200Devices},
}

func buildMonoFast200x200Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var MonoSlow200x200HardwareStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoSlow200x200Hardware},
}

func buildMonoSlow200x200Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoSlow200x200DevicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200, Sub: "devices"},
	p:  Params{BuildFn: buildMonoSlow200x200Devices},
}

func buildMonoSlow200x200Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleFast200x200HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleFast200x200Hardware},
}

func buildGrayscaleFast200x200Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleFast200x200DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleFast200x200Devices},
}

func buildGrayscaleFast200x200Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var GrayscaleSlow200x200HardwareStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildGrayscaleSlow200x200Hardware},
}

func buildGrayscaleSlow200x200Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var GrayscaleSlow200x200DevicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "devices"},
	p:  Params{BuildFn: buildGrayscaleSlow200x200Devices},
}

func buildGrayscaleSlow200x200Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorFast200x200HardwareStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 200, H: 200, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorFast200x200Hardware},
}

func buildColorFast200x200Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorFast200x200DevicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 200, H: 200, Sub: "devices"},
	p:  Params{BuildFn: buildColorFast200x200Devices},
}

func buildColorFast200x200Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}

var ColorSlow200x200HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow200x200Hardware},
}

func buildColorSlow200x200Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow200x200DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow200x200Devices},
}

func buildColorSlow200x200Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
