package styles

import (
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
)

// Stemma style declarations for 240x320 panels.

var MonoSlow240x320Style = def{
	name: "mono-slow-240x320",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.MonoSlow, MinRows: 2, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildMonoSlow240x320},
}

// buildMonoSlow240x320 builds the mono-slow-240x320 style, 240x320, for
// a 1-bit e-paper panel with slow refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildMonoSlow240x320(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow240x320Style = def{
	name: "grayscale-slow-240x320",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleSlow, MinRows: 2, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildGrayscaleSlow240x320},
}

// buildGrayscaleSlow240x320 builds the grayscale-slow-240x320 style, 240x320, for
// a grayscale e-paper panel with slow refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildGrayscaleSlow240x320(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast240x320Style = def{
	name: "grayscale-fast-240x320",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.GrayscaleFast, MinRows: 2, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildGrayscaleFast240x320},
}

// buildGrayscaleFast240x320 builds the grayscale-fast-240x320 style, 240x320, for
// a grayscale panel with fast refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildGrayscaleFast240x320(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow240x320Style = def{
	name: "color-slow-240x320",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorSlow, MinRows: 2, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildColorSlow240x320},
}

// buildColorSlow240x320 builds the color-slow-240x320 style, 240x320, for
// a color e-paper panel with slow refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildColorSlow240x320(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast240x320Style = def{
	name: "color-fast-240x320",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 320, Capability: style.ColorFast, MinRows: 2, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildColorFast240x320},
}

// buildColorFast240x320 builds the color-fast-240x320 style, 240x320, for
// a color panel with fast refresh (TFT or color OLED): the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildColorFast240x320(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
