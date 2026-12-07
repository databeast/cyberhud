package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Front Panel style declarations for 160x128 panels.

var MonoSlow160x128Style = kit.Def{
	StyleName: "mono-slow-160x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.MonoSlow},
	Params:    kit.Params{BuildFn: buildMonoSlow160x128},
}

// buildMonoSlow160x128 builds the mono-slow-160x128 style, 160x128, for
// a 1-bit e-paper panel with slow refresh: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow160x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast160x128Style = kit.Def{
	StyleName: "mono-fast-160x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.MonoFast},
	Params:    kit.Params{BuildFn: buildMonoFast160x128},
}

// buildMonoFast160x128 builds the mono-fast-160x128 style, 160x128, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast160x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow160x128Style = kit.Def{
	StyleName: "grayscale-slow-160x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleSlow},
	Params:    kit.Params{BuildFn: buildGrayscaleSlow160x128},
}

// buildGrayscaleSlow160x128 builds the grayscale-slow-160x128 style, 160x128, for
// a grayscale e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow160x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast160x128Style = kit.Def{
	StyleName: "grayscale-fast-160x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleFast},
	Params:    kit.Params{BuildFn: buildGrayscaleFast160x128},
}

// buildGrayscaleFast160x128 builds the grayscale-fast-160x128 style, 160x128, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast160x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow160x128Style = kit.Def{
	StyleName: "color-slow-160x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorSlow},
	Params:    kit.Params{BuildFn: buildColorSlow160x128},
}

// buildColorSlow160x128 builds the color-slow-160x128 style, 160x128, for
// a color e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow160x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast160x128Style = kit.Def{
	StyleName: "color-fast-160x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorFast},
	Params:    kit.Params{BuildFn: buildColorFast160x128},
}

// buildColorFast160x128 builds the color-fast-160x128 style, 160x128, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast160x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
