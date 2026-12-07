package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Neon Street style declarations for 128x160 panels.

var MonoSlow128x160Style = kit.Def{
	StyleName: "mono-slow-128x160",
	Reqs:      style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.MonoSlow},
	Params:    kit.Params{BuildFn: buildMonoSlow128x160},
}

// buildMonoSlow128x160 builds the mono-slow-128x160 style, 128x160, for
// a 1-bit e-paper panel with slow refresh: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow128x160(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast128x160Style = kit.Def{
	StyleName: "mono-fast-128x160",
	Reqs:      style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.MonoFast},
	Params:    kit.Params{BuildFn: buildMonoFast128x160},
}

// buildMonoFast128x160 builds the mono-fast-128x160 style, 128x160, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast128x160(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x160Style = kit.Def{
	StyleName: "grayscale-slow-128x160",
	Reqs:      style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleSlow},
	Params:    kit.Params{BuildFn: buildGrayscaleSlow128x160},
}

// buildGrayscaleSlow128x160 builds the grayscale-slow-128x160 style, 128x160, for
// a grayscale e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow128x160(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x160Style = kit.Def{
	StyleName: "grayscale-fast-128x160",
	Reqs:      style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleFast},
	Params:    kit.Params{BuildFn: buildGrayscaleFast128x160},
}

// buildGrayscaleFast128x160 builds the grayscale-fast-128x160 style, 128x160, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast128x160(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x160Style = kit.Def{
	StyleName: "color-slow-128x160",
	Reqs:      style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorSlow},
	Params:    kit.Params{BuildFn: buildColorSlow128x160},
}

// buildColorSlow128x160 builds the color-slow-128x160 style, 128x160, for
// a color e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow128x160(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast128x160Style = kit.Def{
	StyleName: "color-fast-128x160",
	Reqs:      style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorFast},
	Params:    kit.Params{BuildFn: buildColorFast128x160},
}

// buildColorFast128x160 builds the color-fast-128x160 style, 128x160, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast128x160(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := stageBuild(snap, pol, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
