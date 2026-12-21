package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Cube style declarations for 9x13 panels.

var ColorFast9x13Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 9, H: 13},
	Params: params{BuildFn: buildColorFast9x13},
}

// buildColorFast9x13 builds the color-fast-9x13 style, 9x13, for
// a color panel with fast refresh (TFT or color OLED): full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast9x13(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
