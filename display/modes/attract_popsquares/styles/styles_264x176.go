package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Pop Squares style declarations for 264x176 panels.

var MonoSlow264x176Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 264, H: 176},
	Params: params{BuildFn: buildMonoSlow264x176},
}

// buildMonoSlow264x176 builds the mono-slow-264x176 style, 264x176, for
// a 1-bit e-paper panel with slow refresh: the still, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow264x176(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow264x176Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176},
	Params: params{BuildFn: buildGrayscaleSlow264x176},
}

// buildGrayscaleSlow264x176 builds the grayscale-slow-264x176 style, 264x176, for
// a grayscale e-paper panel with slow refresh: the still, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow264x176(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow264x176Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 264, H: 176},
	Params: params{BuildFn: buildColorSlow264x176},
}

// buildColorSlow264x176 builds the color-slow-264x176 style, 264x176, for
// a color e-paper panel with slow refresh: the still, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow264x176(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
