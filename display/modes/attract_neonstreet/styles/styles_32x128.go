package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Neon Street style declarations for 32x128 panels.

var MonoSlow32x128Style = kit.Def{
	StyleName: "mono-slow-32x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 32, MinHeight: 128, Capability: style.MonoSlow},
	Params:    kit.Params{BuildFn: buildMonoSlow32x128},
}

// buildMonoSlow32x128 builds the mono-slow-32x128 style, 32x128, for
// a 1-bit e-paper panel with slow refresh: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow32x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast32x128Style = kit.Def{
	StyleName: "mono-fast-32x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 32, MinHeight: 128, Capability: style.MonoFast},
	Params:    kit.Params{BuildFn: buildMonoFast32x128},
}

// buildMonoFast32x128 builds the mono-fast-32x128 style, 32x128, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast32x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow32x128Style = kit.Def{
	StyleName: "grayscale-slow-32x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 32, MinHeight: 128, Capability: style.GrayscaleSlow},
	Params:    kit.Params{BuildFn: buildGrayscaleSlow32x128},
}

// buildGrayscaleSlow32x128 builds the grayscale-slow-32x128 style, 32x128, for
// a grayscale e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow32x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast32x128Style = kit.Def{
	StyleName: "grayscale-fast-32x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 32, MinHeight: 128, Capability: style.GrayscaleFast},
	Params:    kit.Params{BuildFn: buildGrayscaleFast32x128},
}

// buildGrayscaleFast32x128 builds the grayscale-fast-32x128 style, 32x128, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast32x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow32x128Style = kit.Def{
	StyleName: "color-slow-32x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 32, MinHeight: 128, Capability: style.ColorSlow},
	Params:    kit.Params{BuildFn: buildColorSlow32x128},
}

// buildColorSlow32x128 builds the color-slow-32x128 style, 32x128, for
// a color e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow32x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast32x128Style = kit.Def{
	StyleName: "color-fast-32x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 32, MinHeight: 128, Capability: style.ColorFast},
	Params:    kit.Params{BuildFn: buildColorFast32x128},
}

// buildColorFast32x128 builds the color-fast-32x128 style, 32x128, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast32x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
