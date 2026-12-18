package styles

import (
	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
	"github.com/databeast/cyberhud/display/style"
)

// Slogans style declarations for 15x7 panels.

var GrayscaleFast15x7Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7},
	p:  Params{BuildFn: buildGrayscaleFast15x7},
}

// buildGrayscaleFast15x7 builds the grayscale-fast-15x7 style, 15x7, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleFast15x7(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
