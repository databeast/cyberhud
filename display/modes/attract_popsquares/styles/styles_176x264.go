package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Pop Squares style declarations for 176x264 panels.

var MonoSlow176x264Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 176, H: 264},
	Params: params{BuildFn: buildMonoSlow176x264},
}

// buildMonoSlow176x264 builds the mono-slow-176x264 style, 176x264, for
// a 1-bit e-paper panel with slow refresh: the still, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow176x264(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow176x264Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264},
	Params: params{BuildFn: buildGrayscaleSlow176x264},
}

// buildGrayscaleSlow176x264 builds the grayscale-slow-176x264 style, 176x264, for
// a grayscale e-paper panel with slow refresh: the still, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow176x264(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow176x264Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 176, H: 264},
	Params: params{BuildFn: buildColorSlow176x264},
}

// buildColorSlow176x264 builds the color-slow-176x264 style, 176x264, for
// a color e-paper panel with slow refresh: the still, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow176x264(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
