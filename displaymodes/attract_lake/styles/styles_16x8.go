package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 16x8 panels.

var MonoFast16x8Style = def{
	Panel:  style.ID{Cap: style.MonoFast, W: 16, H: 8},
	Params: params{BuildFn: buildMonoFast16x8},
}

// buildMonoFast16x8 builds the mono-fast-16x8 style for a 1-bit panel with
// fast refresh (OLED): full animation. It runs the shared engine; add calls
// after it to change this panel alone.
func buildMonoFast16x8(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast16x8Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 16, H: 8},
	Params: params{BuildFn: buildGrayscaleFast16x8},
}

// buildGrayscaleFast16x8 builds the grayscale-fast-16x8 style for a grayscale
// panel with fast refresh: full animation.
func buildGrayscaleFast16x8(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast16x8Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 16, H: 8},
	Params: params{BuildFn: buildColorFast16x8},
}

// buildColorFast16x8 builds the color-fast-16x8 style for a color panel with
// fast refresh (TFT or color OLED): full animation.
func buildColorFast16x8(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
