package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 128x160 panels.

var GrayscaleFast128x160Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 128, H: 160},
	Params: params{BuildFn: buildGrayscaleFast128x160},
}

// buildGrayscaleFast128x160 builds the grayscale-fast-128x160 style for a
// grayscale panel with fast refresh: full animation. It runs the shared engine;
// add calls after it to change this panel alone.
func buildGrayscaleFast128x160(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast128x160Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 128, H: 160},
	Params: params{BuildFn: buildColorFast128x160},
}

// buildColorFast128x160 builds the color-fast-128x160 style for a color panel
// with fast refresh (TFT or color OLED): full animation.
func buildColorFast128x160(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
