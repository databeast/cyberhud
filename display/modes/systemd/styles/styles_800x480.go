package styles

import (
	"github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/style"
)

// Systemd style declarations for 800x480 panels.

var MonoSlow800x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildMonoSlow800x480},
}

// buildMonoSlow800x480 builds the mono-slow-800x480 style, 800x480, for
// a 1-bit e-paper panel with slow refresh: the settled frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the file comment for examples.
func buildMonoSlow800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := ladderBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast800x480Style = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480},
	p:  Params{BuildFn: buildMonoFast800x480},
}

// buildMonoFast800x480 builds the mono-fast-800x480 style, 800x480, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the file comment for examples.
func buildMonoFast800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := ladderBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow800x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildGrayscaleSlow800x480},
}

// buildGrayscaleSlow800x480 builds the grayscale-slow-800x480 style, 800x480, for
// a grayscale e-paper panel with slow refresh: the settled frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the file comment for examples.
func buildGrayscaleSlow800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := ladderBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast800x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
	p:  Params{BuildFn: buildGrayscaleFast800x480},
}

// buildGrayscaleFast800x480 builds the grayscale-fast-800x480 style, 800x480, for
// a grayscale panel with fast refresh: full animation, decoration in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the file comment for examples.
func buildGrayscaleFast800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := ladderBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow800x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildColorSlow800x480},
}

// buildColorSlow800x480 builds the color-slow-800x480 style, 800x480, for
// a color e-paper panel with slow refresh: the settled frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the file comment for examples.
func buildColorSlow800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := ladderBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorStyle800x480 = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480},
	p:  Params{BuildFn: buildColorFast800x480},
}

// buildColorFast800x480 builds the color-fast-800x480 style, 800x480, for
// a color panel with fast refresh (TFT or color OLED): full animation and decoration.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the file comment for examples.
func buildColorFast800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := ladderBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
