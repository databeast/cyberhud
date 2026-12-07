package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// ICE Breaker style declarations for 15x7 panels.

var GrayscaleFast15x7Style = kit.Def{
	StyleName: "grayscale-fast-15x7",
	Reqs:      style.SurfaceRequirements{MinWidth: 15, MinHeight: 7, Capability: style.GrayscaleFast},
	Params:    kit.Params{BuildFn: buildGrayscaleFast15x7},
}

// buildGrayscaleFast15x7 builds the grayscale-fast-15x7 style, 15x7, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast15x7(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
