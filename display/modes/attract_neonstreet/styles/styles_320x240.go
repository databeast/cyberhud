package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Neon Street style declarations for 320x240 panels.

var MonoSlow320x240Style = kit.Def{
	StyleName: "mono-slow-320x240",
	Reqs:      style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.MonoSlow},
	Params:    kit.Params{BuildFn: buildMonoSlow320x240},
}

// buildMonoSlow320x240 builds the mono-slow-320x240 style, 320x240, for
// a 1-bit e-paper panel with slow refresh: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow320x240(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast320x240Style = kit.Def{
	StyleName: "mono-fast-320x240",
	Reqs:      style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.MonoFast},
	Params:    kit.Params{BuildFn: buildMonoFast320x240},
}

// buildMonoFast320x240 builds the mono-fast-320x240 style, 320x240, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast320x240(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow320x240Style = kit.Def{
	StyleName: "grayscale-slow-320x240",
	Reqs:      style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.GrayscaleSlow},
	Params:    kit.Params{BuildFn: buildGrayscaleSlow320x240},
}

// buildGrayscaleSlow320x240 builds the grayscale-slow-320x240 style, 320x240, for
// a grayscale e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow320x240(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast320x240Style = kit.Def{
	StyleName: "grayscale-fast-320x240",
	Reqs:      style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.GrayscaleFast},
	Params:    kit.Params{BuildFn: buildGrayscaleFast320x240},
}

// buildGrayscaleFast320x240 builds the grayscale-fast-320x240 style, 320x240, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast320x240(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow320x240Style = kit.Def{
	StyleName: "color-slow-320x240",
	Reqs:      style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.ColorSlow},
	Params:    kit.Params{BuildFn: buildColorSlow320x240},
}

// buildColorSlow320x240 builds the color-slow-320x240 style, 320x240, for
// a color e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow320x240(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast320x240Style = kit.Def{
	StyleName: "color-fast-320x240",
	Reqs:      style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.ColorFast},
	Params:    kit.Params{BuildFn: buildColorFast320x240},
}

// buildColorFast320x240 builds the color-fast-320x240 style, 320x240, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast320x240(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
