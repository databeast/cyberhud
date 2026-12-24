package styles

import (
	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/displaymodes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
)

// Stemma style declarations for 800x480 panels.

var MonoSlow800x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480},
	p: Params{
		BuildFn:    buildMonoSlow800x480,
		HeaderText: "STEMMA QT",
		Decor:      border.On("sharp"),
	},
}

// buildMonoSlow800x480 builds the mono-slow-800x480 style, 800x480, for
// a 1-bit slow panel: the poster layout, a header over a centered device list in a sharp border frame.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoSlow800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := posterBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast800x480Style = def{
	id:   style.ID{Cap: style.MonoFast, W: 800, H: 480},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildMonoFast800x480},
}

// buildMonoFast800x480 builds the mono-fast-800x480 style, 800x480, for
// a 1-bit panel with fast refresh (OLED): the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoFast800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow800x480Style = def{
	id:   style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildGrayscaleSlow800x480},
}

// buildGrayscaleSlow800x480 builds the grayscale-slow-800x480 style, 800x480, for
// a grayscale slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleSlow800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast800x480Style = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildGrayscaleFast800x480},
}

// buildGrayscaleFast800x480 builds the grayscale-fast-800x480 style, 800x480, for
// a grayscale panel with fast refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleFast800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow800x480Style = def{
	id:   style.ID{Cap: style.ColorSlow, W: 800, H: 480},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildColorSlow800x480},
}

// buildColorSlow800x480 builds the color-slow-800x480 style, 800x480, for
// a color slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorSlow800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast800x480Style = def{
	id:   style.ID{Cap: style.ColorFast, W: 800, H: 480},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildColorFast800x480},
}

// buildColorFast800x480 builds the color-fast-800x480 style, 800x480, for
// a color panel with fast refresh (TFT or color OLED): the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorFast800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
