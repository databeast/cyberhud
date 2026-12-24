package styles

import (
	"github.com/databeast/cyberhud/displaymodes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
)

// Stemma style declarations for 176x264 panels.

var MonoSlow176x264Style = def{
	id:   style.ID{Cap: style.MonoSlow, W: 176, H: 264},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildMonoSlow176x264},
}

// buildMonoSlow176x264 builds the mono-slow-176x264 style, 176x264, for
// a 1-bit slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoSlow176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast176x264Style = def{
	id:   style.ID{Cap: style.MonoFast, W: 176, H: 264},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildMonoFast176x264},
}

// buildMonoFast176x264 builds the mono-fast-176x264 style, 176x264, for
// a 1-bit panel with fast refresh (OLED): the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildMonoFast176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast176x264Style = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 176, H: 264},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildGrayscaleFast176x264},
}

// buildGrayscaleFast176x264 builds the grayscale-fast-176x264 style, 176x264, for
// a grayscale panel with fast refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleFast176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast176x264Style = def{
	id:   style.ID{Cap: style.ColorFast, W: 176, H: 264},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildColorFast176x264},
}

// buildColorFast176x264 builds the color-fast-176x264 style, 176x264, for
// a color panel with fast refresh (TFT or color OLED): the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorFast176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow176x264Style = def{
	id:   style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildGrayscaleSlow176x264},
}

// buildGrayscaleSlow176x264 builds the grayscale-slow-176x264 style, 176x264, for
// a grayscale slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleSlow176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow176x264Style = def{
	id:   style.ID{Cap: style.ColorSlow, W: 176, H: 264},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildColorSlow176x264},
}

// buildColorSlow176x264 builds the color-slow-176x264 style, 176x264, for
// a color slow panel: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorSlow176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
