package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 320x480 panels.

var GrayscaleFast320x480Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 320, H: 480},
	Params: params{BuildFn: buildGrayscaleFast320x480},
}

// buildGrayscaleFast320x480 builds the grayscale-fast-320x480 style for a
// grayscale panel with fast refresh: full animation. It runs the shared engine;
// add calls after it to change this panel alone.
func buildGrayscaleFast320x480(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast320x480Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 320, H: 480},
	Params: params{BuildFn: buildColorFast320x480},
}

// buildColorFast320x480 builds the color-fast-320x480 style for a color panel
// with fast refresh (TFT or color OLED): full animation.
func buildColorFast320x480(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
