package styles

import (
	"github.com/databeast/cyberhud/display/modes/qrcode/source"
	"github.com/databeast/cyberhud/display/style"
)

// QR code style declarations for 160x128 panels.

var MonoSlow160x128Style = def{
	name: "mono-slow-160x128",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow160x128},
}

// buildMonoSlow160x128 builds the mono-slow-160x128 style, 160x128, for
// a 1-bit e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildMonoSlow160x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast160x128Style = def{
	name: "mono-fast-160x128",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast160x128},
}

// buildMonoFast160x128 builds the mono-fast-160x128 style, 160x128, for
// a 1-bit panel with fast refresh (OLED).
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildMonoFast160x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow160x128Style = def{
	name: "grayscale-slow-160x128",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow160x128},
}

// buildGrayscaleSlow160x128 builds the grayscale-slow-160x128 style, 160x128, for
// a grayscale e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildGrayscaleSlow160x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast160x128Style = def{
	name: "grayscale-fast-160x128",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast160x128},
}

// buildGrayscaleFast160x128 builds the grayscale-fast-160x128 style, 160x128, for
// a grayscale panel with fast refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildGrayscaleFast160x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow160x128Style = def{
	name: "color-slow-160x128",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow160x128},
}

// buildColorSlow160x128 builds the color-slow-160x128 style, 160x128, for
// a color e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildColorSlow160x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast160x128Style = def{
	name: "color-fast-160x128",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast160x128},
}

// buildColorFast160x128 builds the color-fast-160x128 style, 160x128, for
// a color panel with fast refresh (TFT or color OLED).
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildColorFast160x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
