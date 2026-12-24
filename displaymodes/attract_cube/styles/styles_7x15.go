package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Cube style declarations for 7x15 panels.

var GrayscaleFast7x15Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 7, H: 15},
	Params: params{BuildFn: buildGrayscaleFast7x15},
}

// buildGrayscaleFast7x15 builds the grayscale-fast-7x15 style, 7x15, for
// a grayscale panel with fast refresh: full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast7x15(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
