package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
)

// Template style declarations for 160x80 panels.

// GrayscaleFast160x80Style targets a grayscale panel with fast refresh, 160x80.
var GrayscaleFast160x80Style = def{
	name: "grayscale-fast-160x80",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast160x80},
}

// buildGrayscaleFast160x80 builds grayscale-fast-160x80 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildGrayscaleFast160x80(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// ColorFast160x80Style targets a color panel with fast refresh (TFT), 160x80.
var ColorFast160x80Style = def{
	name: "color-fast-160x80",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast160x80},
}

// buildColorFast160x80 builds color-fast-160x80 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildColorFast160x80(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
