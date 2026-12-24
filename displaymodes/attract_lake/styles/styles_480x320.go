package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 480x320 panels.

var GrayscaleFast480x320Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 480, H: 320},
	Params: params{BuildFn: buildGrayscaleFast480x320},
}

// buildGrayscaleFast480x320 builds the grayscale-fast-480x320 style for a
// grayscale panel with fast refresh: full animation. It runs the shared engine;
// add calls after it to change this panel alone.
func buildGrayscaleFast480x320(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast480x320Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 480, H: 320},
	Params: params{BuildFn: buildColorFast480x320},
}

// buildColorFast480x320 builds the color-fast-480x320 style for a color panel
// with fast refresh (TFT or color OLED): full animation.
func buildColorFast480x320(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
