package styles

import (
	"github.com/databeast/cyberhud/display/modes/qrcode/source"
	"github.com/databeast/cyberhud/display/style"
)

// QR code style declarations for 200x200 panels.

var MonoSlow200x200Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildMonoSlow200x200},
}

// buildMonoSlow200x200 builds the mono-slow-200x200 style, 200x200, for
// a 1-bit e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildMonoSlow200x200(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast200x200Style = def{
	id: style.ID{Cap: style.MonoFast, W: 200, H: 200},
	p:  Params{BuildFn: buildMonoFast200x200},
}

// buildMonoFast200x200 builds the mono-fast-200x200 style, 200x200, for
// a 1-bit panel with fast refresh (OLED).
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildMonoFast200x200(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow200x200Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildGrayscaleSlow200x200},
}

// buildGrayscaleSlow200x200 builds the grayscale-slow-200x200 style, 200x200, for
// a grayscale e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildGrayscaleSlow200x200(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast200x200Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200},
	p:  Params{BuildFn: buildGrayscaleFast200x200},
}

// buildGrayscaleFast200x200 builds the grayscale-fast-200x200 style, 200x200, for
// a grayscale panel with fast refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildGrayscaleFast200x200(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow200x200Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildColorSlow200x200},
}

// buildColorSlow200x200 builds the color-slow-200x200 style, 200x200, for
// a color e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildColorSlow200x200(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast200x200Style = def{
	id: style.ID{Cap: style.ColorFast, W: 200, H: 200},
	p:  Params{BuildFn: buildColorFast200x200},
}

// buildColorFast200x200 builds the color-fast-200x200 style, 200x200, for
// a color panel with fast refresh (TFT or color OLED).
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildColorFast200x200(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
