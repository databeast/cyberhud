package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Pop Squares style declarations for 320x480 panels.

var GrayscaleFast320x480Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 320, H: 480},
	Params: params{BuildFn: buildGrayscaleFast320x480},
}

// buildGrayscaleFast320x480 builds the grayscale-fast-320x480 style, 320x480, for
// a grayscale panel with fast refresh: full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast320x480(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast320x480Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 320, H: 480},
	Params: params{BuildFn: buildColorFast320x480},
}

// buildColorFast320x480 builds the color-fast-320x480 style, 320x480, for
// a color panel with fast refresh (TFT or color OLED): full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast320x480(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
