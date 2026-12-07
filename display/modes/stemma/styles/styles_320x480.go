package styles

import (
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
)

// Stemma style declarations for 320x480 panels.

var MonoSlow320x480Style = def{
	name: "mono-slow-320x480",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.MonoSlow, MinRows: 2, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildMonoSlow320x480},
}

// buildMonoSlow320x480 builds the mono-slow-320x480 style, 320x480, for
// a 1-bit e-paper panel with slow refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildMonoSlow320x480(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow320x480Style = def{
	name: "grayscale-slow-320x480",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.GrayscaleSlow, MinRows: 2, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildGrayscaleSlow320x480},
}

// buildGrayscaleSlow320x480 builds the grayscale-slow-320x480 style, 320x480, for
// a grayscale e-paper panel with slow refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildGrayscaleSlow320x480(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast320x480Style = def{
	name: "grayscale-fast-320x480",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.GrayscaleFast, MinRows: 2, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildGrayscaleFast320x480},
}

// buildGrayscaleFast320x480 builds the grayscale-fast-320x480 style, 320x480, for
// a grayscale panel with fast refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildGrayscaleFast320x480(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow320x480Style = def{
	name: "color-slow-320x480",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.ColorSlow, MinRows: 2, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildColorSlow320x480},
}

// buildColorSlow320x480 builds the color-slow-320x480 style, 320x480, for
// a color e-paper panel with slow refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildColorSlow320x480(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast320x480Style = def{
	name: "color-fast-320x480",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.ColorFast, MinRows: 2, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildColorFast320x480},
}

// buildColorFast320x480 builds the color-fast-320x480 style, 320x480, for
// a color panel with fast refresh (TFT or color OLED): the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildColorFast320x480(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
