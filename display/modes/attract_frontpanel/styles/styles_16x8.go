package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Front Panel style declarations for 16x8 panels.

var MonoFast16x8Style = kit.Def{
	StyleName: "mono-fast-16x8",
	Reqs:      style.SurfaceRequirements{MinWidth: 16, MinHeight: 8, Capability: style.MonoFast},
	Params:    kit.Params{BuildFn: buildMonoFast16x8},
}

// buildMonoFast16x8 builds the mono-fast-16x8 style, 16x8, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast16x8(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast16x8Style = kit.Def{
	StyleName: "grayscale-fast-16x8",
	Reqs:      style.SurfaceRequirements{MinWidth: 16, MinHeight: 8, Capability: style.GrayscaleFast},
	Params:    kit.Params{BuildFn: buildGrayscaleFast16x8},
}

// buildGrayscaleFast16x8 builds the grayscale-fast-16x8 style, 16x8, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast16x8(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast16x8Style = kit.Def{
	StyleName: "color-fast-16x8",
	Reqs:      style.SurfaceRequirements{MinWidth: 16, MinHeight: 8, Capability: style.ColorFast},
	Params:    kit.Params{BuildFn: buildColorFast16x8},
}

// buildColorFast16x8 builds the color-fast-16x8 style, 16x8, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast16x8(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
