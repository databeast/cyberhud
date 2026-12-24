package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 240x135 panels.

var GrayscaleFast240x135Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 240, H: 135},
	Params: params{BuildFn: buildGrayscaleFast240x135},
}

// buildGrayscaleFast240x135 builds the grayscale-fast-240x135 style for a
// grayscale panel with fast refresh: full animation. It runs the shared engine;
// add calls after it to change this panel alone.
func buildGrayscaleFast240x135(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast240x135Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 240, H: 135},
	Params: params{BuildFn: buildColorFast240x135},
}

// buildColorFast240x135 builds the color-fast-240x135 style for a color panel
// with fast refresh (TFT or color OLED): full animation.
func buildColorFast240x135(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
