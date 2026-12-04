package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 250x122 panels (landscape).

var GrayscaleSlow250x122Style = def{
	name: "grayscale-slow-250x122",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow250x122},
}

func buildGrayscaleSlow250x122(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow250x122BarsStyle = def{
	name: "grayscale-slow-250x122-bars",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow250x122Bars},
}

func buildGrayscaleSlow250x122Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow250x122FocusStyle = def{
	name: "grayscale-slow-250x122-focus",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow250x122Focus, UsesRates: true},
}

func buildGrayscaleSlow250x122Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var ColorSlow250x122Style = def{
	name: "color-slow-250x122",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow250x122},
}

func buildColorSlow250x122(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorSlow250x122BarsStyle = def{
	name: "color-slow-250x122-bars",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow250x122Bars},
}

func buildColorSlow250x122Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorSlow250x122FocusStyle = def{
	name: "color-slow-250x122-focus",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow250x122Focus, UsesRates: true},
}

func buildColorSlow250x122Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}
