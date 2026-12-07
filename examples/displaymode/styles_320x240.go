package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
)

// Template style declarations for 320x240 panels.

// GrayscaleFast320x240Style targets a grayscale panel with fast refresh, 320x240.
var GrayscaleFast320x240Style = def{
	name: "grayscale-fast-320x240",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast320x240},
}

// buildGrayscaleFast320x240 builds grayscale-fast-320x240 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildGrayscaleFast320x240(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// ColorFast320x240Style targets a color panel with fast refresh (TFT), 320x240.
var ColorFast320x240Style = def{
	name: "color-fast-320x240",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast320x240},
}

// buildColorFast320x240 builds color-fast-320x240 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildColorFast320x240(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
