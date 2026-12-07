package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Fly-Through style declarations for 800x480 panels.

var MonoSlow800x480Style = kit.Def{
	StyleName: "mono-slow-800x480",
	Reqs:      style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoSlow},
	Params:    kit.Params{BuildFn: buildMonoSlow800x480},
}

// buildMonoSlow800x480 builds the mono-slow-800x480 style, 800x480, for
// a 1-bit e-paper panel with slow refresh: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow800x480(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast800x480Style = kit.Def{
	StyleName: "mono-fast-800x480",
	Reqs:      style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoFast},
	Params:    kit.Params{BuildFn: buildMonoFast800x480},
}

// buildMonoFast800x480 builds the mono-fast-800x480 style, 800x480, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast800x480(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow800x480Style = kit.Def{
	StyleName: "grayscale-slow-800x480",
	Reqs:      style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleSlow},
	Params:    kit.Params{BuildFn: buildGrayscaleSlow800x480},
}

// buildGrayscaleSlow800x480 builds the grayscale-slow-800x480 style, 800x480, for
// a grayscale e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow800x480(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast800x480Style = kit.Def{
	StyleName: "grayscale-fast-800x480",
	Reqs:      style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleFast},
	Params:    kit.Params{BuildFn: buildGrayscaleFast800x480},
}

// buildGrayscaleFast800x480 builds the grayscale-fast-800x480 style, 800x480, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast800x480(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow800x480Style = kit.Def{
	StyleName: "color-slow-800x480",
	Reqs:      style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorSlow},
	Params:    kit.Params{BuildFn: buildColorSlow800x480},
}

// buildColorSlow800x480 builds the color-slow-800x480 style, 800x480, for
// a color e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow800x480(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast800x480Style = kit.Def{
	StyleName: "color-fast-800x480",
	Reqs:      style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorFast},
	Params:    kit.Params{BuildFn: buildColorFast800x480},
}

// buildColorFast800x480 builds the color-fast-800x480 style, 800x480, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast800x480(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
