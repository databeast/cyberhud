package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Fly-Through style declarations for 13x9 panels.

var ColorFast13x9Style = kit.Def{
	StyleName: "color-fast-13x9",
	Reqs:      style.SurfaceRequirements{MinWidth: 13, MinHeight: 9, Capability: style.ColorFast},
	Params:    kit.Params{BuildFn: buildColorFast13x9},
}

// buildColorFast13x9 builds the color-fast-13x9 style, 13x9, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast13x9(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
