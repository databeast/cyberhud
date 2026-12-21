package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
)

// Template style declarations for 240x240 panels.

// GrayscaleFast240x240Style targets a grayscale panel with fast refresh, 240x240.
var GrayscaleFast240x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast240x240},
}

// buildGrayscaleFast240x240 builds grayscale-fast-240x240 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildGrayscaleFast240x240(snap Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// ColorFast240x240Style targets a color panel with fast refresh (TFT), 240x240.
var ColorFast240x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240},
	p:  Params{BuildFn: buildColorFast240x240},
}

// buildColorFast240x240 builds color-fast-240x240 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildColorFast240x240(snap Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// ColorFast240x240GraphicsStyle is a variant of the same panel that IGNORES
// the shared engine and lays itself out from scratch with loadWallBuild
// (style_graphics_example.go). It is selected by its sub-style
// (substyle=graphics), so it never displaces
// color-fast-240x240 by fitness.
var ColorFast240x240GraphicsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "graphics"},
	p:  Params{BuildFn: buildColorFast240x240Graphics},
}

// buildColorFast240x240Graphics builds color-fast-240x240-graphics with its
// own hand-written layout instead of the shared engine.
func buildColorFast240x240Graphics(snap Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return loadWallBuild(snap, ctx)
}
