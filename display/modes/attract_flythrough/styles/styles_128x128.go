package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Fly-Through style declarations for 128x128 panels.

var MonoSlow128x128Style = kit.Def{
	StyleName: "mono-slow-128x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoSlow},
	Params:    kit.Params{BuildFn: buildMonoSlow128x128},
}

// buildMonoSlow128x128 builds the mono-slow-128x128 style, 128x128, for
// a 1-bit e-paper panel with slow refresh: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow128x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast128x128Style = kit.Def{
	StyleName: "mono-fast-128x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoFast},
	Params:    kit.Params{BuildFn: buildMonoFast128x128},
}

// buildMonoFast128x128 builds the mono-fast-128x128 style, 128x128, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast128x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x128Style = kit.Def{
	StyleName: "grayscale-slow-128x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleSlow},
	Params:    kit.Params{BuildFn: buildGrayscaleSlow128x128},
}

// buildGrayscaleSlow128x128 builds the grayscale-slow-128x128 style, 128x128, for
// a grayscale e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow128x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x128Style = kit.Def{
	StyleName: "grayscale-fast-128x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleFast},
	Params:    kit.Params{BuildFn: buildGrayscaleFast128x128},
}

// buildGrayscaleFast128x128 builds the grayscale-fast-128x128 style, 128x128, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast128x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x128Style = kit.Def{
	StyleName: "color-slow-128x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorSlow},
	Params:    kit.Params{BuildFn: buildColorSlow128x128},
}

// buildColorSlow128x128 builds the color-slow-128x128 style, 128x128, for
// a color e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow128x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast128x128Style = kit.Def{
	StyleName: "color-fast-128x128",
	Reqs:      style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorFast},
	Params:    kit.Params{BuildFn: buildColorFast128x128},
}

// buildColorFast128x128 builds the color-fast-128x128 style, 128x128, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast128x128(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
