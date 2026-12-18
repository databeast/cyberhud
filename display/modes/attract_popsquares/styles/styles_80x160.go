package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Pop Squares style declarations for 80x160 panels.

var GrayscaleFast80x160Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 80, H: 160},
	Params: params{BuildFn: buildGrayscaleFast80x160},
}

// buildGrayscaleFast80x160 builds the grayscale-fast-80x160 style, 80x160, for
// a grayscale panel with fast refresh: full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast80x160(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast80x160Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 80, H: 160},
	Params: params{BuildFn: buildColorFast80x160},
}

// buildColorFast80x160 builds the color-fast-80x160 style, 80x160, for
// a color panel with fast refresh (TFT or color OLED): full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast80x160(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
