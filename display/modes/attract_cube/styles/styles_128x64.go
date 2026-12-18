package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Cube style declarations for 128x64 panels.

var MonoFast128x64Style = def{
	Panel:  style.ID{Cap: style.MonoFast, W: 128, H: 64},
	Params: params{BuildFn: buildMonoFast128x64},
}

// buildMonoFast128x64 builds the mono-fast-128x64 style, 128x64, for
// a 1-bit panel with fast refresh (OLED): full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast128x64(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x64Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 128, H: 64},
	Params: params{BuildFn: buildGrayscaleFast128x64},
}

// buildGrayscaleFast128x64 builds the grayscale-fast-128x64 style, 128x64, for
// a grayscale panel with fast refresh: full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast128x64(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
