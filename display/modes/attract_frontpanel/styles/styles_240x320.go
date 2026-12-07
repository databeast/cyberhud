package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Front Panel style declarations for 240x320 panels.

var MonoSlow240x320Style = kit.Def{
	StyleName: "mono-slow-240x320",
	Reqs:      style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.MonoSlow},
	Params:    kit.Params{BuildFn: buildMonoSlow240x320},
}

// buildMonoSlow240x320 builds the mono-slow-240x320 style, 240x320, for
// a 1-bit e-paper panel with slow refresh: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow240x320(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast240x320Style = kit.Def{
	StyleName: "mono-fast-240x320",
	Reqs:      style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.MonoFast},
	Params:    kit.Params{BuildFn: buildMonoFast240x320},
}

// buildMonoFast240x320 builds the mono-fast-240x320 style, 240x320, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast240x320(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow240x320Style = kit.Def{
	StyleName: "grayscale-slow-240x320",
	Reqs:      style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleSlow},
	Params:    kit.Params{BuildFn: buildGrayscaleSlow240x320},
}

// buildGrayscaleSlow240x320 builds the grayscale-slow-240x320 style, 240x320, for
// a grayscale e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow240x320(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast240x320Style = kit.Def{
	StyleName: "grayscale-fast-240x320",
	Reqs:      style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleFast},
	Params:    kit.Params{BuildFn: buildGrayscaleFast240x320},
}

// buildGrayscaleFast240x320 builds the grayscale-fast-240x320 style, 240x320, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast240x320(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow240x320Style = kit.Def{
	StyleName: "color-slow-240x320",
	Reqs:      style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorSlow},
	Params:    kit.Params{BuildFn: buildColorSlow240x320},
}

// buildColorSlow240x320 builds the color-slow-240x320 style, 240x320, for
// a color e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow240x320(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast240x320Style = kit.Def{
	StyleName: "color-fast-240x320",
	Reqs:      style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorFast},
	Params:    kit.Params{BuildFn: buildColorFast240x320},
}

// buildColorFast240x320 builds the color-fast-240x320 style, 240x320, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast240x320(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
