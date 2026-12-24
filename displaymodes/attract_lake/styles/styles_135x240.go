package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 135x240 panels.

var GrayscaleFast135x240Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 135, H: 240},
	Params: params{BuildFn: buildGrayscaleFast135x240},
}

// buildGrayscaleFast135x240 builds the grayscale-fast-135x240 style for a
// grayscale panel with fast refresh: full animation. It runs the shared engine;
// add calls after it to change this panel alone.
func buildGrayscaleFast135x240(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast135x240Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 135, H: 240},
	Params: params{BuildFn: buildColorFast135x240},
}

// buildColorFast135x240 builds the color-fast-135x240 style for a color panel
// with fast refresh (TFT or color OLED): full animation.
func buildColorFast135x240(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
