package styles

import (
	"github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/style"
)

// Systemd style declarations for 128x296 panels.

var MonoSlow128x296Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296},
	p:  Params{BuildFn: buildMonoSlow128x296},
}

// buildMonoSlow128x296 builds the mono-slow-128x296 style, 128x296, for
// a 1-bit e-paper panel with slow refresh: the settled frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the file comment for examples.
func buildMonoSlow128x296(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := ladderBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast128x296Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296},
	p:  Params{BuildFn: buildMonoFast128x296},
}

// buildMonoFast128x296 builds the mono-fast-128x296 style, 128x296, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the file comment for examples.
func buildMonoFast128x296(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := ladderBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x296Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296},
	p:  Params{BuildFn: buildGrayscaleSlow128x296},
}

// buildGrayscaleSlow128x296 builds the grayscale-slow-128x296 style, 128x296, for
// a grayscale e-paper panel with slow refresh: the settled frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the file comment for examples.
func buildGrayscaleSlow128x296(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := ladderBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x296Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296},
	p:  Params{BuildFn: buildGrayscaleFast128x296},
}

// buildGrayscaleFast128x296 builds the grayscale-fast-128x296 style, 128x296, for
// a grayscale panel with fast refresh: full animation, decoration in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the file comment for examples.
func buildGrayscaleFast128x296(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := ladderBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x296Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296},
	p:  Params{BuildFn: buildColorSlow128x296},
}

// buildColorSlow128x296 builds the color-slow-128x296 style, 128x296, for
// a color e-paper panel with slow refresh: the settled frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the file comment for examples.
func buildColorSlow128x296(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := ladderBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast128x296Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296},
	p:  Params{BuildFn: buildColorFast128x296},
}

// buildColorFast128x296 builds the color-fast-128x296 style, 128x296, for
// a color panel with fast refresh (TFT or color OLED): full animation and decoration.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the file comment for examples.
func buildColorFast128x296(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := ladderBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
