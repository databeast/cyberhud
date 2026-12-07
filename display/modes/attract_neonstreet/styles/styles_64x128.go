package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Neon Street style declarations for 64x128 panels.

var MonoSlow64x128Style = kit.Def{
	StyleName: "mono-slow-64x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.MonoSlow},
	Params:    kit.Params{BuildFn: buildMonoSlow64x128},
}

// buildMonoSlow64x128 builds the mono-slow-64x128 style, 64x128, for
// a 1-bit e-paper panel with slow refresh: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow64x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast64x128Style = kit.Def{
	StyleName: "mono-fast-64x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.MonoFast},
	Params:    kit.Params{BuildFn: buildMonoFast64x128},
}

// buildMonoFast64x128 builds the mono-fast-64x128 style, 64x128, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast64x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow64x128Style = kit.Def{
	StyleName: "grayscale-slow-64x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.GrayscaleSlow},
	Params:    kit.Params{BuildFn: buildGrayscaleSlow64x128},
}

// buildGrayscaleSlow64x128 builds the grayscale-slow-64x128 style, 64x128, for
// a grayscale e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow64x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast64x128Style = kit.Def{
	StyleName: "grayscale-fast-64x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.GrayscaleFast},
	Params:    kit.Params{BuildFn: buildGrayscaleFast64x128},
}

// buildGrayscaleFast64x128 builds the grayscale-fast-64x128 style, 64x128, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast64x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow64x128Style = kit.Def{
	StyleName: "color-slow-64x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.ColorSlow},
	Params:    kit.Params{BuildFn: buildColorSlow64x128},
}

// buildColorSlow64x128 builds the color-slow-64x128 style, 64x128, for
// a color e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow64x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast64x128Style = kit.Def{
	StyleName: "color-fast-64x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.ColorFast},
	Params:    kit.Params{BuildFn: buildColorFast64x128},
}

// buildColorFast64x128 builds the color-fast-64x128 style, 64x128, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast64x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
