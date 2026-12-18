package styles

import (
	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
	"github.com/databeast/cyberhud/display/style"
)

// Slogans style declarations for 80x160 panels.

var MonoSlow80x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildMonoSlow80x160},
}

// buildMonoSlow80x160 builds the mono-slow-80x160 style, 80x160, for
// a 1-bit e-paper panel with slow refresh: the settled frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoSlow80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast80x160Style = def{
	id: style.ID{Cap: style.MonoFast, W: 80, H: 160},
	p:  Params{BuildFn: buildMonoFast80x160},
}

// buildMonoFast80x160 builds the mono-fast-80x160 style, 80x160, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoFast80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow80x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildGrayscaleSlow80x160},
}

// buildGrayscaleSlow80x160 builds the grayscale-slow-80x160 style, 80x160, for
// a grayscale e-paper panel with slow refresh: the settled frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleSlow80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast80x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160},
	p:  Params{BuildFn: buildGrayscaleFast80x160},
}

// buildGrayscaleFast80x160 builds the grayscale-fast-80x160 style, 80x160, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleFast80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow80x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildColorSlow80x160},
}

// buildColorSlow80x160 builds the color-slow-80x160 style, 80x160, for
// a color e-paper panel with slow refresh: the settled frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorSlow80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast80x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160},
	p:  Params{BuildFn: buildColorFast80x160},
}

// buildColorFast80x160 builds the color-fast-80x160 style, 80x160, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorFast80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
