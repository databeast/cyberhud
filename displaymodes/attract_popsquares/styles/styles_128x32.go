package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Pop Squares style declarations for 128x32 panels.

var MonoFast128x32Style = def{
	Panel:  style.ID{Cap: style.MonoFast, W: 128, H: 32},
	Params: params{BuildFn: buildMonoFast128x32},
}

// buildMonoFast128x32 builds the mono-fast-128x32 style, 128x32, for
// a 1-bit panel with fast refresh (OLED): full animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast128x32(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
