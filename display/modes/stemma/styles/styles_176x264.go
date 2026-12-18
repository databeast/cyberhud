package styles

import (
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
)

// Stemma style declarations for 176x264 panels.

var GrayscaleSlow176x264Style = def{
	id:   style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildGrayscaleSlow176x264},
}

// buildGrayscaleSlow176x264 builds the grayscale-slow-176x264 style, 176x264, for
// a grayscale e-paper panel with slow refresh: the device list: one row per device with its status icon.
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
// a color e-paper panel with slow refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorSlow176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
