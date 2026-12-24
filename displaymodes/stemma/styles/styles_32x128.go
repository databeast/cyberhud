package styles

import (
	"github.com/databeast/cyberhud/displaymodes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
)

// Stemma style declarations for 32x128 panels.

var GrayscaleFast32x128Style = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 32, H: 128},
	need: style.TextNeed{Rows: 2},
	p:    Params{BuildFn: buildGrayscaleFast32x128},
}

// buildGrayscaleFast32x128 builds the grayscale-fast-32x128 style, 32x128, for
// a grayscale panel with fast refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleFast32x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast32x128Style = def{
	id:   style.ID{Cap: style.ColorFast, W: 32, H: 128},
	need: style.TextNeed{Rows: 2},
	p:    Params{BuildFn: buildColorFast32x128},
}

// buildColorFast32x128 builds the color-fast-32x128 style, 32x128, for
// a color panel with fast refresh (TFT or color OLED): the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorFast32x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoSlow32x128Style = def{
	id:   style.ID{Cap: style.MonoSlow, W: 32, H: 128},
	need: style.TextNeed{Rows: 2},
	p:    Params{BuildFn: buildMonoSlow32x128},
}

// buildMonoSlow32x128 builds the mono-slow-32x128 style, 32x128, for
// a 1-bit slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoSlow32x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast32x128Style = def{
	id:   style.ID{Cap: style.MonoFast, W: 32, H: 128},
	need: style.TextNeed{Rows: 2},
	p:    Params{BuildFn: buildMonoFast32x128},
}

// buildMonoFast32x128 builds the mono-fast-32x128 style, 32x128, for
// a 1-bit panel with fast refresh (OLED): the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoFast32x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow32x128Style = def{
	id:   style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128},
	need: style.TextNeed{Rows: 2},
	p:    Params{BuildFn: buildGrayscaleSlow32x128},
}

// buildGrayscaleSlow32x128 builds the grayscale-slow-32x128 style, 32x128, for
// a grayscale slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleSlow32x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow32x128Style = def{
	id:   style.ID{Cap: style.ColorSlow, W: 32, H: 128},
	need: style.TextNeed{Rows: 2},
	p:    Params{BuildFn: buildColorSlow32x128},
}

// buildColorSlow32x128 builds the color-slow-32x128 style, 32x128, for
// a color slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorSlow32x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
