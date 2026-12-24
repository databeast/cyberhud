package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 80x160 panels.

var GrayscaleFast80x160Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 80, H: 160},
	Params: params{BuildFn: buildGrayscaleFast80x160},
}

// buildGrayscaleFast80x160 builds the grayscale-fast-80x160 style for a
// grayscale panel with fast refresh: full animation. It runs the shared engine;
// add calls after it to change this panel alone.
func buildGrayscaleFast80x160(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast80x160Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 80, H: 160},
	Params: params{BuildFn: buildColorFast80x160},
}

// buildColorFast80x160 builds the color-fast-80x160 style for a color panel
// with fast refresh (TFT or color OLED): full animation.
func buildColorFast80x160(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
