package styles

import (
	"github.com/databeast/cyberhud/display/modes/qrcode/source"
	"github.com/databeast/cyberhud/display/style"
)

// QR code style declarations for 212x104 panels.

var MonoSlow212x104Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildMonoSlow212x104},
}

// buildMonoSlow212x104 builds the mono-slow-212x104 style, 212x104, for
// a 1-bit e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildMonoSlow212x104(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast212x104Style = def{
	id: style.ID{Cap: style.MonoFast, W: 212, H: 104},
	p:  Params{BuildFn: buildMonoFast212x104},
}

// buildMonoFast212x104 builds the mono-fast-212x104 style, 212x104, for
// a 1-bit panel with fast refresh (OLED).
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildMonoFast212x104(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow212x104Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildGrayscaleSlow212x104},
}

// buildGrayscaleSlow212x104 builds the grayscale-slow-212x104 style, 212x104, for
// a grayscale e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildGrayscaleSlow212x104(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast212x104Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 212, H: 104},
	p:  Params{BuildFn: buildGrayscaleFast212x104},
}

// buildGrayscaleFast212x104 builds the grayscale-fast-212x104 style, 212x104, for
// a grayscale panel with fast refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildGrayscaleFast212x104(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow212x104Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildColorSlow212x104},
}

// buildColorSlow212x104 builds the color-slow-212x104 style, 212x104, for
// a color e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildColorSlow212x104(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast212x104Style = def{
	id: style.ID{Cap: style.ColorFast, W: 212, H: 104},
	p:  Params{BuildFn: buildColorFast212x104},
}

// buildColorFast212x104 builds the color-fast-212x104 style, 212x104, for
// a color panel with fast refresh (TFT or color OLED).
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildColorFast212x104(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
