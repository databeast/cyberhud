package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// ICE Breaker style declarations for 8x16 panels.

var MonoFast8x16Style = kit.Def{
	StyleName: "mono-fast-8x16",
	Reqs:      style.SurfaceRequirements{MinWidth: 8, MinHeight: 16, Capability: style.MonoFast},
	Params:    kit.Params{BuildFn: buildMonoFast8x16},
}

// buildMonoFast8x16 builds the mono-fast-8x16 style, 8x16, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast8x16(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast8x16Style = kit.Def{
	StyleName: "grayscale-fast-8x16",
	Reqs:      style.SurfaceRequirements{MinWidth: 8, MinHeight: 16, Capability: style.GrayscaleFast},
	Params:    kit.Params{BuildFn: buildGrayscaleFast8x16},
}

// buildGrayscaleFast8x16 builds the grayscale-fast-8x16 style, 8x16, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast8x16(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast8x16Style = kit.Def{
	StyleName: "color-fast-8x16",
	Reqs:      style.SurfaceRequirements{MinWidth: 8, MinHeight: 16, Capability: style.ColorFast},
	Params:    kit.Params{BuildFn: buildColorFast8x16},
}

// buildColorFast8x16 builds the color-fast-8x16 style, 8x16, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast8x16(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
