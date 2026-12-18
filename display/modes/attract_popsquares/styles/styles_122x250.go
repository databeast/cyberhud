package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Pop Squares style declarations for 122x250 panels.

var MonoSlow122x250Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 122, H: 250},
	Params: params{BuildFn: buildMonoSlow122x250},
}

// buildMonoSlow122x250 builds the mono-slow-122x250 style, 122x250, for
// a 1-bit e-paper panel with slow refresh: the still, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow122x250(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow122x250Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
	Params: params{BuildFn: buildGrayscaleSlow122x250},
}

// buildGrayscaleSlow122x250 builds the grayscale-slow-122x250 style, 122x250, for
// a grayscale e-paper panel with slow refresh: the still, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow122x250(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow122x250Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 122, H: 250},
	Params: params{BuildFn: buildColorSlow122x250},
}

// buildColorSlow122x250 builds the color-slow-122x250 style, 122x250, for
// a color e-paper panel with slow refresh: the still, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow122x250(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
