package styles

import (
	"github.com/databeast/cyberhud/display/modes/qrcode/source"
	"github.com/databeast/cyberhud/display/style"
)

// QR code style declarations for 300x400 panels.

var MonoSlow300x400Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 300, H: 400},
	p:  Params{BuildFn: buildMonoSlow300x400},
}

// buildMonoSlow300x400 builds the mono-slow-300x400 style, 300x400, for
// a 1-bit e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildMonoSlow300x400(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast300x400Style = def{
	id: style.ID{Cap: style.MonoFast, W: 300, H: 400},
	p:  Params{BuildFn: buildMonoFast300x400},
}

// buildMonoFast300x400 builds the mono-fast-300x400 style, 300x400, for
// a 1-bit panel with fast refresh (OLED).
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildMonoFast300x400(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow300x400Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400},
	p:  Params{BuildFn: buildGrayscaleSlow300x400},
}

// buildGrayscaleSlow300x400 builds the grayscale-slow-300x400 style, 300x400, for
// a grayscale e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildGrayscaleSlow300x400(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast300x400Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 300, H: 400},
	p:  Params{BuildFn: buildGrayscaleFast300x400},
}

// buildGrayscaleFast300x400 builds the grayscale-fast-300x400 style, 300x400, for
// a grayscale panel with fast refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildGrayscaleFast300x400(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow300x400Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400},
	p:  Params{BuildFn: buildColorSlow300x400},
}

// buildColorSlow300x400 builds the color-slow-300x400 style, 300x400, for
// a color e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildColorSlow300x400(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast300x400Style = def{
	id: style.ID{Cap: style.ColorFast, W: 300, H: 400},
	p:  Params{BuildFn: buildColorFast300x400},
}

// buildColorFast300x400 builds the color-fast-300x400 style, 300x400, for
// a color panel with fast refresh (TFT or color OLED).
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildColorFast300x400(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
