package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 15x7 panels (LED matrix).

var GrayscaleFast15x7Style = def{
	name: "grayscale-fast-15x7",
	reqs: style.SurfaceRequirements{MinWidth: 15, MinHeight: 7, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast15x7, UsesRates: true},
}

func buildGrayscaleFast15x7(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var GrayscaleFast15x7BarsStyle = def{
	name: "grayscale-fast-15x7-bars",
	reqs: style.SurfaceRequirements{MinWidth: 15, MinHeight: 7, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast15x7Bars},
}

func buildGrayscaleFast15x7Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleFast15x7FocusStyle = def{
	name: "grayscale-fast-15x7-focus",
	reqs: style.SurfaceRequirements{MinWidth: 15, MinHeight: 7, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast15x7Focus, UsesRates: true},
}

func buildGrayscaleFast15x7Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}
