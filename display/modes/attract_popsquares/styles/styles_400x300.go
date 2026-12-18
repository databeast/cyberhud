package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Pop Squares style declarations for 400x300 panels.

var MonoSlow400x300Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 400, H: 300},
	Params: params{BuildFn: buildMonoSlow400x300},
}

// buildMonoSlow400x300 builds the mono-slow-400x300 style, 400x300, for
// a 1-bit e-paper panel with slow refresh: the still, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow400x300(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow400x300Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300},
	Params: params{BuildFn: buildGrayscaleSlow400x300},
}

// buildGrayscaleSlow400x300 builds the grayscale-slow-400x300 style, 400x300, for
// a grayscale e-paper panel with slow refresh: the still, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow400x300(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow400x300Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 400, H: 300},
	Params: params{BuildFn: buildColorSlow400x300},
}

// buildColorSlow400x300 builds the color-slow-400x300 style, 400x300, for
// a color e-paper panel with slow refresh: the still, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow400x300(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
