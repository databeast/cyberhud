package styles

import (
	"github.com/databeast/cyberhud/display/modes/qrcode/source"
	"github.com/databeast/cyberhud/display/style"
)

// QR code style declarations for 104x212 panels.

var MonoSlow104x212Style = def{
	name: "mono-slow-104x212",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow104x212},
}

// buildMonoSlow104x212 builds the mono-slow-104x212 style, 104x212, for
// a 1-bit e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildMonoSlow104x212(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast104x212Style = def{
	name: "mono-fast-104x212",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast104x212},
}

// buildMonoFast104x212 builds the mono-fast-104x212 style, 104x212, for
// a 1-bit panel with fast refresh (OLED).
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildMonoFast104x212(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow104x212Style = def{
	name: "grayscale-slow-104x212",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow104x212},
}

// buildGrayscaleSlow104x212 builds the grayscale-slow-104x212 style, 104x212, for
// a grayscale e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildGrayscaleSlow104x212(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast104x212Style = def{
	name: "grayscale-fast-104x212",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast104x212},
}

// buildGrayscaleFast104x212 builds the grayscale-fast-104x212 style, 104x212, for
// a grayscale panel with fast refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildGrayscaleFast104x212(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow104x212Style = def{
	name: "color-slow-104x212",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow104x212},
}

// buildColorSlow104x212 builds the color-slow-104x212 style, 104x212, for
// a color e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildColorSlow104x212(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast104x212Style = def{
	name: "color-fast-104x212",
	reqs: style.SurfaceRequirements{MinWidth: 104, MinHeight: 212, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast104x212},
}

// buildColorFast104x212 builds the color-fast-104x212 style, 104x212, for
// a color panel with fast refresh (TFT or color OLED).
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildColorFast104x212(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
