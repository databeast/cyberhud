package styles

import (
	"github.com/databeast/cyberhud/display/modes/qrcode/source"
	"github.com/databeast/cyberhud/display/style"
)

// QR code style declarations for 320x240 panels.

var MonoSlow320x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildMonoSlow320x240},
}

// buildMonoSlow320x240 builds the mono-slow-320x240 style, 320x240, for
// a 1-bit e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildMonoSlow320x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast320x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 240},
	p:  Params{BuildFn: buildMonoFast320x240},
}

// buildMonoFast320x240 builds the mono-fast-320x240 style, 320x240, for
// a 1-bit panel with fast refresh (OLED).
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildMonoFast320x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow320x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildGrayscaleSlow320x240},
}

// buildGrayscaleSlow320x240 builds the grayscale-slow-320x240 style, 320x240, for
// a grayscale e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildGrayscaleSlow320x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast320x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast320x240},
}

// buildGrayscaleFast320x240 builds the grayscale-fast-320x240 style, 320x240, for
// a grayscale panel with fast refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildGrayscaleFast320x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow320x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildColorSlow320x240},
}

// buildColorSlow320x240 builds the color-slow-320x240 style, 320x240, for
// a color e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildColorSlow320x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast320x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240},
	p:  Params{BuildFn: buildColorFast320x240},
}

// buildColorFast320x240 builds the color-fast-320x240 style, 320x240, for
// a color panel with fast refresh (TFT or color OLED).
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildColorFast320x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
