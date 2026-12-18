package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
)

// Template style declarations for 240x135 panels.

// GrayscaleFast240x135Style targets a grayscale panel with fast refresh, 240x135.
var GrayscaleFast240x135Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135},
	p:  Params{BuildFn: buildGrayscaleFast240x135},
}

// buildGrayscaleFast240x135 builds grayscale-fast-240x135 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildGrayscaleFast240x135(snap Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// ColorFast240x135Style targets a color panel with fast refresh (TFT), 240x135.
var ColorFast240x135Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135},
	p:  Params{BuildFn: buildColorFast240x135},
}

// buildColorFast240x135 builds color-fast-240x135 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildColorFast240x135(snap Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
