package styles

import (
	"github.com/databeast/cyberhud/display/modes/qrcode/source"
	"github.com/databeast/cyberhud/display/style"
)

// QR code style declarations for 264x176 panels.

var MonoSlow264x176Style = def{
	name: "mono-slow-264x176",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow264x176},
}

// buildMonoSlow264x176 builds the mono-slow-264x176 style, 264x176, for
// a 1-bit e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildMonoSlow264x176(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast264x176Style = def{
	name: "mono-fast-264x176",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast264x176},
}

// buildMonoFast264x176 builds the mono-fast-264x176 style, 264x176, for
// a 1-bit panel with fast refresh (OLED).
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildMonoFast264x176(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow264x176Style = def{
	name: "grayscale-slow-264x176",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow264x176},
}

// buildGrayscaleSlow264x176 builds the grayscale-slow-264x176 style, 264x176, for
// a grayscale e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildGrayscaleSlow264x176(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast264x176Style = def{
	name: "grayscale-fast-264x176",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast264x176},
}

// buildGrayscaleFast264x176 builds the grayscale-fast-264x176 style, 264x176, for
// a grayscale panel with fast refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildGrayscaleFast264x176(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow264x176Style = def{
	name: "color-slow-264x176",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow264x176},
}

// buildColorSlow264x176 builds the color-slow-264x176 style, 264x176, for
// a color e-paper panel with slow refresh.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildColorSlow264x176(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast264x176Style = def{
	name: "color-fast-264x176",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast264x176},
}

// buildColorFast264x176 builds the color-fast-264x176 style, 264x176, for
// a color panel with fast refresh (TFT or color OLED).
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code.
func buildColorFast264x176(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := qrBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
