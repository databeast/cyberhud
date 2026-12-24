package styles

import "github.com/databeast/cyberhud/display/style"

// Hex Crack style declarations for 15x7 panels.

var GrayscaleFast15x7Style = Set.Add(def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 15, H: 7},
	Params: params{BuildFn: buildGrayscaleFast15x7},
})

// buildGrayscaleFast15x7 builds the grayscale-fast-15x7 style, 15x7, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast15x7(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
