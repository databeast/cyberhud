package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Pop Squares style declarations for 128x128 panels.

var MonoFast128x128Style = def{
	Panel:  style.ID{Cap: style.MonoFast, W: 128, H: 128},
	Params: params{BuildFn: buildMonoFast128x128},
}

// buildMonoFast128x128 builds the mono-fast-128x128 style, 128x128, for
// a 1-bit panel with fast refresh (OLED): full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast128x128(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x128Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 128, H: 128},
	Params: params{BuildFn: buildGrayscaleFast128x128},
}

// buildGrayscaleFast128x128 builds the grayscale-fast-128x128 style, 128x128, for
// a grayscale panel with fast refresh: full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast128x128(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast128x128Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 128, H: 128},
	Params: params{BuildFn: buildColorFast128x128},
}

// buildColorFast128x128 builds the color-fast-128x128 style, 128x128, for
// a color panel with fast refresh (TFT or color OLED): full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast128x128(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
