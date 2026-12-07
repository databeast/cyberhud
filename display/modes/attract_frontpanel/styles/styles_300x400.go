package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Front Panel style declarations for 300x400 panels.

var MonoSlow300x400Style = kit.Def{
	StyleName: "mono-slow-300x400",
	Reqs:      style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.MonoSlow},
	Params:    kit.Params{BuildFn: buildMonoSlow300x400},
}

// buildMonoSlow300x400 builds the mono-slow-300x400 style, 300x400, for
// a 1-bit e-paper panel with slow refresh: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow300x400(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast300x400Style = kit.Def{
	StyleName: "mono-fast-300x400",
	Reqs:      style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.MonoFast},
	Params:    kit.Params{BuildFn: buildMonoFast300x400},
}

// buildMonoFast300x400 builds the mono-fast-300x400 style, 300x400, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast300x400(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow300x400Style = kit.Def{
	StyleName: "grayscale-slow-300x400",
	Reqs:      style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.GrayscaleSlow},
	Params:    kit.Params{BuildFn: buildGrayscaleSlow300x400},
}

// buildGrayscaleSlow300x400 builds the grayscale-slow-300x400 style, 300x400, for
// a grayscale e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow300x400(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast300x400Style = kit.Def{
	StyleName: "grayscale-fast-300x400",
	Reqs:      style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.GrayscaleFast},
	Params:    kit.Params{BuildFn: buildGrayscaleFast300x400},
}

// buildGrayscaleFast300x400 builds the grayscale-fast-300x400 style, 300x400, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast300x400(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow300x400Style = kit.Def{
	StyleName: "color-slow-300x400",
	Reqs:      style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.ColorSlow},
	Params:    kit.Params{BuildFn: buildColorSlow300x400},
}

// buildColorSlow300x400 builds the color-slow-300x400 style, 300x400, for
// a color e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow300x400(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast300x400Style = kit.Def{
	StyleName: "color-fast-300x400",
	Reqs:      style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.ColorFast},
	Params:    kit.Params{BuildFn: buildColorFast300x400},
}

// buildColorFast300x400 builds the color-fast-300x400 style, 300x400, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast300x400(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
