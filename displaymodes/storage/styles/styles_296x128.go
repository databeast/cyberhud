package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 296x128 panels (landscape).

var ColorSlow296x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildColorSlow296x128},
}

func buildColorSlow296x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow296x128BarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "bars"},
	p:  Params{BuildFn: buildColorSlow296x128Bars},
}

func buildColorSlow296x128Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var ColorSlow296x128FocusStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "focus-activity"},
	p:  Params{BuildFn: buildColorSlow296x128Focus},
}

func buildColorSlow296x128Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var ColorSlow296x128HardwareStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildColorSlow296x128Hardware},
}

func buildColorSlow296x128Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var ColorSlow296x128DevicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "devices"},
	p:  Params{BuildFn: buildColorSlow296x128Devices},
}

func buildColorSlow296x128Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
