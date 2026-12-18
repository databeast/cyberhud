package styles

import (
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
)

// Stemma style declarations for 104x212 panels.

var GrayscaleSlow104x212Style = def{
	id:   style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildGrayscaleSlow104x212},
}

// buildGrayscaleSlow104x212 builds the grayscale-slow-104x212 style, 104x212, for
// a grayscale e-paper panel with slow refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildGrayscaleSlow104x212(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow104x212Style = def{
	id:   style.ID{Cap: style.ColorSlow, W: 104, H: 212},
	need: style.TextNeed{Rows: 2, Chars: 10},
	p:    Params{BuildFn: buildColorSlow104x212},
}

// buildColorSlow104x212 builds the color-slow-104x212 style, 104x212, for
// a color e-paper panel with slow refresh: the device list: one row per device with its status icon.
//
// It runs the layout engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see pattern.go for examples.
func buildColorSlow104x212(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
