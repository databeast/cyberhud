package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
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
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "focus"},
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
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "focus"},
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
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "focus"},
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
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "focus"},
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
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "focus"},
	p:  Params{BuildFn: buildColorSlow240x135Focus},
}

func buildColorSlow240x135Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}
