package styles

import (
	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
	"github.com/databeast/cyberhud/display/style"
)

// Slogans style declarations for 240x135 panels.

var MonoSlow240x135Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildMonoSlow240x135},
}

// buildMonoSlow240x135 builds the mono-slow-240x135 style, 240x135, for
// a 1-bit e-paper panel with slow refresh: the settled frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoSlow240x135(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast240x135Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 135},
	p:  Params{BuildFn: buildMonoFast240x135},
}

// buildMonoFast240x135 builds the mono-fast-240x135 style, 240x135, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoFast240x135(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow240x135Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildGrayscaleSlow240x135},
}

// buildGrayscaleSlow240x135 builds the grayscale-slow-240x135 style, 240x135, for
// a grayscale e-paper panel with slow refresh: the settled frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleSlow240x135(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast240x135Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135},
	p:  Params{BuildFn: buildGrayscaleFast240x135},
}

// buildGrayscaleFast240x135 builds the grayscale-fast-240x135 style, 240x135, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleFast240x135(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow240x135Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildColorSlow240x135},
}

// buildColorSlow240x135 builds the color-slow-240x135 style, 240x135, for
// a color e-paper panel with slow refresh: the settled frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorSlow240x135(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast240x135Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135},
	p:  Params{BuildFn: buildColorFast240x135},
}

// buildColorFast240x135 builds the color-fast-240x135 style, 240x135, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorFast240x135(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := billboardBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
