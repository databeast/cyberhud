package styles

import (
	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
	"github.com/databeast/cyberhud/display/style"
)

// Slogans style declarations for 8x16 panels.

var MonoFast8x16Style = def{
	name: "mono-fast-8x16",
	reqs: style.SurfaceRequirements{MinWidth: 8, MinHeight: 16, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast8x16},
}

// buildMonoFast8x16 builds the mono-fast-8x16 style, 8x16, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildMonoFast8x16(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast8x16Style = def{
	name: "grayscale-fast-8x16",
	reqs: style.SurfaceRequirements{MinWidth: 8, MinHeight: 16, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast8x16},
}

// buildGrayscaleFast8x16 builds the grayscale-fast-8x16 style, 8x16, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildGrayscaleFast8x16(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast8x16Style = def{
	name: "color-fast-8x16",
	reqs: style.SurfaceRequirements{MinWidth: 8, MinHeight: 16, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast8x16},
}

// buildColorFast8x16 builds the color-fast-8x16 style, 8x16, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildColorFast8x16(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
