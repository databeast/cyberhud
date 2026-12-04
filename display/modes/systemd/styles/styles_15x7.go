package styles

import (
	"github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/style"
)

// Systemd style declarations for 15x7 panels.

var GrayscaleFast15x7Style = def{
	name: "grayscale-fast-15x7",
	reqs: style.SurfaceRequirements{MinWidth: 15, MinHeight: 7, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast15x7},
}

// buildGrayscaleFast15x7 builds the grayscale-fast-15x7 style, 15x7, for
// a grayscale panel with fast refresh: full animation, decoration in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the file comment for examples.
func buildGrayscaleFast15x7(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := ladderBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
