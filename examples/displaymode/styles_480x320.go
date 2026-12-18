package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
)

// Template style declarations for 480x320 panels.

// GrayscaleFast480x320Style targets a grayscale panel with fast refresh, 480x320.
var GrayscaleFast480x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320},
	p:  Params{BuildFn: buildGrayscaleFast480x320},
}

// buildGrayscaleFast480x320 builds grayscale-fast-480x320 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildGrayscaleFast480x320(snap Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// ColorFast480x320Style targets a color panel with fast refresh (TFT), 480x320.
var ColorFast480x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320},
	p:  Params{BuildFn: buildColorFast480x320},
}

// buildColorFast480x320 builds color-fast-480x320 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildColorFast480x320(snap Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
