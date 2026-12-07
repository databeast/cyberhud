package styles

import (
	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
	"github.com/databeast/cyberhud/display/style"
)

// Slogans style declarations for 250x122 panels.

var MonoSlow250x122Style = def{
	name: "mono-slow-250x122",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow250x122},
}

// buildMonoSlow250x122 builds the mono-slow-250x122 style, 250x122, for
// a 1-bit e-paper panel with slow refresh: the settled frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildMonoSlow250x122(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast250x122Style = def{
	name: "mono-fast-250x122",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast250x122},
}

// buildMonoFast250x122 builds the mono-fast-250x122 style, 250x122, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildMonoFast250x122(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow250x122Style = def{
	name: "grayscale-slow-250x122",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow250x122},
}

// buildGrayscaleSlow250x122 builds the grayscale-slow-250x122 style, 250x122, for
// a grayscale e-paper panel with slow refresh: the settled frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildGrayscaleSlow250x122(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast250x122Style = def{
	name: "grayscale-fast-250x122",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast250x122},
}

// buildGrayscaleFast250x122 builds the grayscale-fast-250x122 style, 250x122, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildGrayscaleFast250x122(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow250x122Style = def{
	name: "color-slow-250x122",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow250x122},
}

// buildColorSlow250x122 builds the color-slow-250x122 style, 250x122, for
// a color e-paper panel with slow refresh: the settled frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildColorSlow250x122(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast250x122Style = def{
	name: "color-fast-250x122",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast250x122},
}

// buildColorFast250x122 builds the color-fast-250x122 style, 250x122, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildColorFast250x122(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
