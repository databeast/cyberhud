package styles

import (
	"github.com/databeast/cyberhud/displaymodes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
)

// Stemma style declarations for 296x128 panels.

var MonoSlow296x128Style = def{
	id:   style.ID{Cap: style.MonoSlow, W: 296, H: 128},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildMonoSlow296x128},
}

// buildMonoSlow296x128 builds the mono-slow-296x128 style, 296x128, for
// a 1-bit slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoSlow296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast296x128Style = def{
	id:   style.ID{Cap: style.MonoFast, W: 296, H: 128},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildMonoFast296x128},
}

// buildMonoFast296x128 builds the mono-fast-296x128 style, 296x128, for
// a 1-bit panel with fast refresh (OLED): the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoFast296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast296x128Style = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 296, H: 128},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildGrayscaleFast296x128},
}

// buildGrayscaleFast296x128 builds the grayscale-fast-296x128 style, 296x128, for
// a grayscale panel with fast refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleFast296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast296x128Style = def{
	id:   style.ID{Cap: style.ColorFast, W: 296, H: 128},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildColorFast296x128},
}

// buildColorFast296x128 builds the color-fast-296x128 style, 296x128, for
// a color panel with fast refresh (TFT or color OLED): the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorFast296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow296x128Style = def{
	id:   style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildGrayscaleSlow296x128},
}

// buildGrayscaleSlow296x128 builds the grayscale-slow-296x128 style, 296x128, for
// a grayscale slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleSlow296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow296x128Style = def{
	id:   style.ID{Cap: style.ColorSlow, W: 296, H: 128},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildColorSlow296x128},
}

// buildColorSlow296x128 builds the color-slow-296x128 style, 296x128, for
// a color slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorSlow296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
