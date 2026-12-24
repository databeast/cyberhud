package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Pop Squares style declarations for 128x160 panels.

var GrayscaleFast128x160Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 128, H: 160},
	Params: params{BuildFn: buildGrayscaleFast128x160},
}

// buildGrayscaleFast128x160 builds the grayscale-fast-128x160 style, 128x160, for
// a grayscale panel with fast refresh: full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast128x160(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast128x160Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 128, H: 160},
	Params: params{BuildFn: buildColorFast128x160},
}

// buildColorFast128x160 builds the color-fast-128x160 style, 128x160, for
// a color panel with fast refresh (TFT or color OLED): full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast128x160(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
