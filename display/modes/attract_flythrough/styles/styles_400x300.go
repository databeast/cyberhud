package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Fly-Through style declarations for 400x300 panels.

var MonoSlow400x300Style = kit.Def{
	StyleName: "mono-slow-400x300",
	Reqs:      style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.MonoSlow},
	Params:    kit.Params{BuildFn: buildMonoSlow400x300},
}

// buildMonoSlow400x300 builds the mono-slow-400x300 style, 400x300, for
// a 1-bit e-paper panel with slow refresh: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow400x300(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast400x300Style = kit.Def{
	StyleName: "mono-fast-400x300",
	Reqs:      style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.MonoFast},
	Params:    kit.Params{BuildFn: buildMonoFast400x300},
}

// buildMonoFast400x300 builds the mono-fast-400x300 style, 400x300, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast400x300(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow400x300Style = kit.Def{
	StyleName: "grayscale-slow-400x300",
	Reqs:      style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.GrayscaleSlow},
	Params:    kit.Params{BuildFn: buildGrayscaleSlow400x300},
}

// buildGrayscaleSlow400x300 builds the grayscale-slow-400x300 style, 400x300, for
// a grayscale e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow400x300(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast400x300Style = kit.Def{
	StyleName: "grayscale-fast-400x300",
	Reqs:      style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.GrayscaleFast},
	Params:    kit.Params{BuildFn: buildGrayscaleFast400x300},
}

// buildGrayscaleFast400x300 builds the grayscale-fast-400x300 style, 400x300, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast400x300(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow400x300Style = kit.Def{
	StyleName: "color-slow-400x300",
	Reqs:      style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.ColorSlow},
	Params:    kit.Params{BuildFn: buildColorSlow400x300},
}

// buildColorSlow400x300 builds the color-slow-400x300 style, 400x300, for
// a color e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow400x300(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast400x300Style = kit.Def{
	StyleName: "color-fast-400x300",
	Reqs:      style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.ColorFast},
	Params:    kit.Params{BuildFn: buildColorFast400x300},
}

// buildColorFast400x300 builds the color-fast-400x300 style, 400x300, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast400x300(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
