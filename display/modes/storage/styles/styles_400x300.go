package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 400x300 panels (landscape).

var GrayscaleSlow400x300Style = def{
	name: "grayscale-slow-400x300",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow400x300},
}

func buildGrayscaleSlow400x300(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow400x300BarsStyle = def{
	name: "grayscale-slow-400x300-bars",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow400x300Bars},
}

func buildGrayscaleSlow400x300Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow400x300FocusStyle = def{
	name: "grayscale-slow-400x300-focus",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow400x300Focus, UsesRates: true},
}

func buildGrayscaleSlow400x300Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var ColorSlow400x300Style = def{
	name: "color-slow-400x300",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow400x300},
}

func buildColorSlow400x300(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorSlow400x300BarsStyle = def{
	name: "color-slow-400x300-bars",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow400x300Bars},
}

func buildColorSlow400x300Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorSlow400x300FocusStyle = def{
	name: "color-slow-400x300-focus",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow400x300Focus, UsesRates: true},
}

func buildColorSlow400x300Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}
