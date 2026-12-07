package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Front Panel style declarations for 122x250 panels.

var MonoSlow122x250Style = kit.Def{
	StyleName: "mono-slow-122x250",
	Reqs:      style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.MonoSlow},
	Params:    kit.Params{BuildFn: buildMonoSlow122x250},
}

// buildMonoSlow122x250 builds the mono-slow-122x250 style, 122x250, for
// a 1-bit e-paper panel with slow refresh: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow122x250(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast122x250Style = kit.Def{
	StyleName: "mono-fast-122x250",
	Reqs:      style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.MonoFast},
	Params:    kit.Params{BuildFn: buildMonoFast122x250},
}

// buildMonoFast122x250 builds the mono-fast-122x250 style, 122x250, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast122x250(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow122x250Style = kit.Def{
	StyleName: "grayscale-slow-122x250",
	Reqs:      style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.GrayscaleSlow},
	Params:    kit.Params{BuildFn: buildGrayscaleSlow122x250},
}

// buildGrayscaleSlow122x250 builds the grayscale-slow-122x250 style, 122x250, for
// a grayscale e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow122x250(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast122x250Style = kit.Def{
	StyleName: "grayscale-fast-122x250",
	Reqs:      style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.GrayscaleFast},
	Params:    kit.Params{BuildFn: buildGrayscaleFast122x250},
}

// buildGrayscaleFast122x250 builds the grayscale-fast-122x250 style, 122x250, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast122x250(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow122x250Style = kit.Def{
	StyleName: "color-slow-122x250",
	Reqs:      style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.ColorSlow},
	Params:    kit.Params{BuildFn: buildColorSlow122x250},
}

// buildColorSlow122x250 builds the color-slow-122x250 style, 122x250, for
// a color e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow122x250(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast122x250Style = kit.Def{
	StyleName: "color-fast-122x250",
	Reqs:      style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.ColorFast},
	Params:    kit.Params{BuildFn: buildColorFast122x250},
}

// buildColorFast122x250 builds the color-fast-122x250 style, 122x250, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast122x250(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
