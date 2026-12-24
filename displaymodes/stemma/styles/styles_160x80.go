package styles

import (
	"github.com/databeast/cyberhud/displaymodes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
)

// Stemma style declarations for 160x80 panels.

var MonoSlow160x80Style = def{
	id:   style.ID{Cap: style.MonoSlow, W: 160, H: 80},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildMonoSlow160x80},
}

// buildMonoSlow160x80 builds the mono-slow-160x80 style, 160x80, for
// a 1-bit slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoSlow160x80(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast160x80Style = def{
	id:   style.ID{Cap: style.MonoFast, W: 160, H: 80},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildMonoFast160x80},
}

// buildMonoFast160x80 builds the mono-fast-160x80 style, 160x80, for
// a 1-bit panel with fast refresh (OLED): the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoFast160x80(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow160x80Style = def{
	id:   style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildGrayscaleSlow160x80},
}

// buildGrayscaleSlow160x80 builds the grayscale-slow-160x80 style, 160x80, for
// a grayscale slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleSlow160x80(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast160x80Style = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 160, H: 80},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildGrayscaleFast160x80},
}

// buildGrayscaleFast160x80 builds the grayscale-fast-160x80 style, 160x80, for
// a grayscale panel with fast refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleFast160x80(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow160x80Style = def{
	id:   style.ID{Cap: style.ColorSlow, W: 160, H: 80},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildColorSlow160x80},
}

// buildColorSlow160x80 builds the color-slow-160x80 style, 160x80, for
// a color slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorSlow160x80(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast160x80Style = def{
	id:   style.ID{Cap: style.ColorFast, W: 160, H: 80},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildColorFast160x80},
}

// buildColorFast160x80 builds the color-fast-160x80 style, 160x80, for
// a color panel with fast refresh (TFT or color OLED): the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorFast160x80(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
