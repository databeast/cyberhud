package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 320x240 panels.

var GrayscaleFast320x240Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 320, H: 240},
	Params: params{BuildFn: buildGrayscaleFast320x240},
}

// buildGrayscaleFast320x240 builds the grayscale-fast-320x240 style for a
// grayscale panel with fast refresh: full animation. It runs the shared engine;
// add calls after it to change this panel alone.
func buildGrayscaleFast320x240(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast320x240Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 320, H: 240},
	Params: params{BuildFn: buildColorFast320x240},
}

// buildColorFast320x240 builds the color-fast-320x240 style for a color panel
// with fast refresh (TFT or color OLED): full animation.
func buildColorFast320x240(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
