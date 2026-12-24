package styles

import (
	"github.com/databeast/cyberhud/displaymodes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
)

// Stemma style declarations for 128x64 panels.

var GrayscaleFast128x64Style = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 128, H: 64},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildGrayscaleFast128x64},
}

// buildGrayscaleFast128x64 builds the grayscale-fast-128x64 style, 128x64, for
// a grayscale panel with fast refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleFast128x64(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x64CompactStyle = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 128, H: 64, Sub: "compact"},
	need: style.TextNeed{Rows: 1, Chars: 10},
	p:    Params{BuildFn: buildGrayscaleFast128x64Compact},
}

// buildGrayscaleFast128x64Compact builds the grayscale-fast-128x64-compact style, 128x64, for
// a grayscale panel with fast refresh: the compact variant: one line counting the devices that answered.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleFast128x64Compact(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := summaryBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast128x64Style = def{
	id:   style.ID{Cap: style.ColorFast, W: 128, H: 64},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildColorFast128x64},
}

// buildColorFast128x64 builds the color-fast-128x64 style, 128x64, for
// a color panel with fast refresh (TFT or color OLED): the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorFast128x64(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast128x64CompactStyle = def{
	id:   style.ID{Cap: style.ColorFast, W: 128, H: 64, Sub: "compact"},
	need: style.TextNeed{Rows: 1, Chars: 10},
	p:    Params{BuildFn: buildColorFast128x64Compact},
}

// buildColorFast128x64Compact builds the color-fast-128x64-compact style, 128x64, for
// a color panel with fast refresh (TFT or color OLED): the compact variant: one line counting the devices that answered.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorFast128x64Compact(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := summaryBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoSlow128x64Style = def{
	id:   style.ID{Cap: style.MonoSlow, W: 128, H: 64},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildMonoSlow128x64},
}

// buildMonoSlow128x64 builds the mono-slow-128x64 style, 128x64, for
// a 1-bit slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoSlow128x64(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoSlow128x64CompactStyle = def{
	id:   style.ID{Cap: style.MonoSlow, W: 128, H: 64, Sub: "compact"},
	need: style.TextNeed{Rows: 1, Chars: 10},
	p:    Params{BuildFn: buildMonoSlow128x64Compact},
}

// buildMonoSlow128x64Compact builds the mono-slow-128x64-compact style, 128x64, for
// a 1-bit slow panel: the compact variant: one line counting the devices that answered.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoSlow128x64Compact(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := summaryBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast128x64Style = def{
	id:   style.ID{Cap: style.MonoFast, W: 128, H: 64},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildMonoFast128x64},
}

// buildMonoFast128x64 builds the mono-fast-128x64 style, 128x64, for
// a 1-bit panel with fast refresh (OLED): the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoFast128x64(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast128x64CompactStyle = def{
	id:   style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "compact"},
	need: style.TextNeed{Rows: 1, Chars: 10},
	p:    Params{BuildFn: buildMonoFast128x64Compact},
}

// buildMonoFast128x64Compact builds the mono-fast-128x64-compact style, 128x64, for
// a 1-bit panel with fast refresh (OLED): the compact variant: one line counting the devices that answered.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoFast128x64Compact(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := summaryBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x64Style = def{
	id:   style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildGrayscaleSlow128x64},
}

// buildGrayscaleSlow128x64 builds the grayscale-slow-128x64 style, 128x64, for
// a grayscale slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleSlow128x64(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x64CompactStyle = def{
	id:   style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "compact"},
	need: style.TextNeed{Rows: 1, Chars: 10},
	p:    Params{BuildFn: buildGrayscaleSlow128x64Compact},
}

// buildGrayscaleSlow128x64Compact builds the grayscale-slow-128x64-compact style, 128x64, for
// a grayscale slow panel: the compact variant: one line counting the devices that answered.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleSlow128x64Compact(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := summaryBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x64Style = def{
	id:   style.ID{Cap: style.ColorSlow, W: 128, H: 64},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildColorSlow128x64},
}

// buildColorSlow128x64 builds the color-slow-128x64 style, 128x64, for
// a color slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorSlow128x64(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x64CompactStyle = def{
	id:   style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "compact"},
	need: style.TextNeed{Rows: 1, Chars: 10},
	p:    Params{BuildFn: buildColorSlow128x64Compact},
}

// buildColorSlow128x64Compact builds the color-slow-128x64-compact style, 128x64, for
// a color slow panel: the compact variant: one line counting the devices that answered.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorSlow128x64Compact(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := summaryBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
