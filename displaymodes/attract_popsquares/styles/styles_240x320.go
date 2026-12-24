package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Pop Squares style declarations for 240x320 panels.

var GrayscaleFast240x320Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 240, H: 320},
	Params: params{BuildFn: buildGrayscaleFast240x320},
}

// buildGrayscaleFast240x320 builds the grayscale-fast-240x320 style, 240x320, for
// a grayscale panel with fast refresh: full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast240x320(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast240x320Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 240, H: 320},
	Params: params{BuildFn: buildColorFast240x320},
}

// buildColorFast240x320 builds the color-fast-240x320 style, 240x320, for
// a color panel with fast refresh (TFT or color OLED): full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast240x320(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
