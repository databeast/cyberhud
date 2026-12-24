package styles

import (
	"github.com/databeast/cyberhud/displaymodes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
)

// Stemma style declarations for 64x128 panels.

var GrayscaleFast64x128Style = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 64, H: 128},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildGrayscaleFast64x128},
}

// buildGrayscaleFast64x128 builds the grayscale-fast-64x128 style, 64x128, for
// a grayscale panel with fast refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleFast64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast64x128Style = def{
	id:   style.ID{Cap: style.ColorFast, W: 64, H: 128},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildColorFast64x128},
}

// buildColorFast64x128 builds the color-fast-64x128 style, 64x128, for
// a color panel with fast refresh (TFT or color OLED): the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorFast64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoSlow64x128Style = def{
	id:   style.ID{Cap: style.MonoSlow, W: 64, H: 128},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildMonoSlow64x128},
}

// buildMonoSlow64x128 builds the mono-slow-64x128 style, 64x128, for
// a 1-bit slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoSlow64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast64x128Style = def{
	id:   style.ID{Cap: style.MonoFast, W: 64, H: 128},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildMonoFast64x128},
}

// buildMonoFast64x128 builds the mono-fast-64x128 style, 64x128, for
// a 1-bit panel with fast refresh (OLED): the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoFast64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow64x128Style = def{
	id:   style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildGrayscaleSlow64x128},
}

// buildGrayscaleSlow64x128 builds the grayscale-slow-64x128 style, 64x128, for
// a grayscale slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleSlow64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow64x128Style = def{
	id:   style.ID{Cap: style.ColorSlow, W: 64, H: 128},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildColorSlow64x128},
}

// buildColorSlow64x128 builds the color-slow-64x128 style, 64x128, for
// a color slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorSlow64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
