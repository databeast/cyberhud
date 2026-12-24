package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Cube style declarations for 64x128 panels.

var MonoFast64x128Style = def{
	Panel:  style.ID{Cap: style.MonoFast, W: 64, H: 128},
	Params: params{BuildFn: buildMonoFast64x128},
}

// buildMonoFast64x128 builds the mono-fast-64x128 style, 64x128, for
// a 1-bit panel with fast refresh (OLED): full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast64x128(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast64x128Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 64, H: 128},
	Params: params{BuildFn: buildGrayscaleFast64x128},
}

// buildGrayscaleFast64x128 builds the grayscale-fast-64x128 style, 64x128, for
// a grayscale panel with fast refresh: full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast64x128(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
