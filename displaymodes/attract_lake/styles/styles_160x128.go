package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 160x128 panels.

var GrayscaleFast160x128Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 160, H: 128},
	Params: params{BuildFn: buildGrayscaleFast160x128},
}

// buildGrayscaleFast160x128 builds the grayscale-fast-160x128 style for a
// grayscale panel with fast refresh: full animation. It runs the shared engine;
// add calls after it to change this panel alone.
func buildGrayscaleFast160x128(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast160x128Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 160, H: 128},
	Params: params{BuildFn: buildColorFast160x128},
}

// buildColorFast160x128 builds the color-fast-160x128 style for a color panel
// with fast refresh (TFT or color OLED): full animation.
func buildColorFast160x128(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
