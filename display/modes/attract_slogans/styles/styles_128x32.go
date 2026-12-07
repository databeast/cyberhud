package styles

import (
	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
	"github.com/databeast/cyberhud/display/style"
)

// Slogans style declarations for 128x32 panels.

var MonoSlow128x32Style = def{
	name: "mono-slow-128x32",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x32},
}

// buildMonoSlow128x32 builds the mono-slow-128x32 style, 128x32, for
// a 1-bit e-paper panel with slow refresh: the settled frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildMonoSlow128x32(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast128x32Style = def{
	name: "mono-fast-128x32",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x32},
}

// buildMonoFast128x32 builds the mono-fast-128x32 style, 128x32, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildMonoFast128x32(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x32Style = def{
	name: "grayscale-slow-128x32",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x32},
}

// buildGrayscaleSlow128x32 builds the grayscale-slow-128x32 style, 128x32, for
// a grayscale e-paper panel with slow refresh: the settled frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildGrayscaleSlow128x32(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x32Style = def{
	name: "grayscale-fast-128x32",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x32},
}

// buildGrayscaleFast128x32 builds the grayscale-fast-128x32 style, 128x32, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildGrayscaleFast128x32(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x32Style = def{
	name: "color-slow-128x32",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x32},
}

// buildColorSlow128x32 builds the color-slow-128x32 style, 128x32, for
// a color e-paper panel with slow refresh: the settled frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildColorSlow128x32(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast128x32Style = def{
	name: "color-fast-128x32",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x32},
}

// buildColorFast128x32 builds the color-fast-128x32 style, 128x32, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildColorFast128x32(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
