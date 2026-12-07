package styles

import (
	"github.com/databeast/cyberhud/display/modes/qrcode/source"
	"github.com/databeast/cyberhud/display/style"
)

// QR code style declarations for 135x240 panels.

var MonoSlow135x240Style = def{
	name: "mono-slow-135x240",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow135x240},
}

// buildMonoSlow135x240 builds the mono-slow-135x240 style, 135x240, for
// a 1-bit e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildMonoSlow135x240(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast135x240Style = def{
	name: "mono-fast-135x240",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast135x240},
}

// buildMonoFast135x240 builds the mono-fast-135x240 style, 135x240, for
// a 1-bit panel with fast refresh (OLED).
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildMonoFast135x240(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow135x240Style = def{
	name: "grayscale-slow-135x240",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow135x240},
}

// buildGrayscaleSlow135x240 builds the grayscale-slow-135x240 style, 135x240, for
// a grayscale e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildGrayscaleSlow135x240(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast135x240Style = def{
	name: "grayscale-fast-135x240",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast135x240},
}

// buildGrayscaleFast135x240 builds the grayscale-fast-135x240 style, 135x240, for
// a grayscale panel with fast refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildGrayscaleFast135x240(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow135x240Style = def{
	name: "color-slow-135x240",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow135x240},
}

// buildColorSlow135x240 builds the color-slow-135x240 style, 135x240, for
// a color e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildColorSlow135x240(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast135x240Style = def{
	name: "color-fast-135x240",
	reqs: style.SurfaceRequirements{MinWidth: 135, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast135x240},
}

// buildColorFast135x240 builds the color-fast-135x240 style, 135x240, for
// a color panel with fast refresh (TFT or color OLED).
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildColorFast135x240(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
