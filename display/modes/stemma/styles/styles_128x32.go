package styles

import (
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
)

// Stemma style declarations for 128x32 panels.

var MonoSlow128x32Style = def{
	name: "mono-slow-128x32",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoSlow, MinRows: 2, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildMonoSlow128x32},
}

// buildMonoSlow128x32 builds the mono-slow-128x32 style, 128x32, for
// a 1-bit e-paper panel with slow refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildMonoSlow128x32(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoSlow128x32CompactStyle = def{
	name: "mono-slow-128x32-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoSlow, MinRows: 1, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildMonoSlow128x32Compact},
}

// buildMonoSlow128x32Compact builds the mono-slow-128x32-compact style, 128x32, for
// a 1-bit e-paper panel with slow refresh: the compact variant: one line counting the devices that answered.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildMonoSlow128x32Compact(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := summaryBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast128x32Style = def{
	name: "mono-fast-128x32",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoFast, MinRows: 2, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildMonoFast128x32},
}

// buildMonoFast128x32 builds the mono-fast-128x32 style, 128x32, for
// a 1-bit panel with fast refresh (OLED): the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildMonoFast128x32(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast128x32CompactStyle = def{
	name: "mono-fast-128x32-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoFast, MinRows: 1, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildMonoFast128x32Compact},
}

// buildMonoFast128x32Compact builds the mono-fast-128x32-compact style, 128x32, for
// a 1-bit panel with fast refresh (OLED): the compact variant: one line counting the devices that answered.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildMonoFast128x32Compact(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := summaryBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x32Style = def{
	name: "grayscale-slow-128x32",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.GrayscaleSlow, MinRows: 2, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildGrayscaleSlow128x32},
}

// buildGrayscaleSlow128x32 builds the grayscale-slow-128x32 style, 128x32, for
// a grayscale e-paper panel with slow refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildGrayscaleSlow128x32(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x32CompactStyle = def{
	name: "grayscale-slow-128x32-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.GrayscaleSlow, MinRows: 1, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildGrayscaleSlow128x32Compact},
}

// buildGrayscaleSlow128x32Compact builds the grayscale-slow-128x32-compact style, 128x32, for
// a grayscale e-paper panel with slow refresh: the compact variant: one line counting the devices that answered.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildGrayscaleSlow128x32Compact(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := summaryBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x32Style = def{
	name: "color-slow-128x32",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.ColorSlow, MinRows: 2, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildColorSlow128x32},
}

// buildColorSlow128x32 builds the color-slow-128x32 style, 128x32, for
// a color e-paper panel with slow refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildColorSlow128x32(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x32CompactStyle = def{
	name: "color-slow-128x32-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.ColorSlow, MinRows: 1, MinCharsPerLine: 10},
	p:    Params{BuildFn: buildColorSlow128x32Compact},
}

// buildColorSlow128x32Compact builds the color-slow-128x32-compact style, 128x32, for
// a color e-paper panel with slow refresh: the compact variant: one line counting the devices that answered.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see styles_pattern.go for examples.
func buildColorSlow128x32Compact(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := summaryBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
