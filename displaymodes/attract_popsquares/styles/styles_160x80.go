package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Pop Squares style declarations for 160x80 panels.

var GrayscaleFast160x80Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 160, H: 80},
	Params: params{BuildFn: buildGrayscaleFast160x80},
}

// buildGrayscaleFast160x80 builds the grayscale-fast-160x80 style, 160x80, for
// a grayscale panel with fast refresh: full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast160x80(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast160x80Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 160, H: 80},
	Params: params{BuildFn: buildColorFast160x80},
}

// buildColorFast160x80 builds the color-fast-160x80 style, 160x80, for
// a color panel with fast refresh (TFT or color OLED): full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast160x80(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
