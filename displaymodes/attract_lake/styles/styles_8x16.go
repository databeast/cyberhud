package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 8x16 panels.

var MonoFast8x16Style = def{
	Panel:  style.ID{Cap: style.MonoFast, W: 8, H: 16},
	Params: params{BuildFn: buildMonoFast8x16},
}

// buildMonoFast8x16 builds the mono-fast-8x16 style for a 1-bit panel with
// fast refresh (OLED): full animation. It runs the shared engine; add calls
// after it to change this panel alone.
func buildMonoFast8x16(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast8x16Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 8, H: 16},
	Params: params{BuildFn: buildGrayscaleFast8x16},
}

// buildGrayscaleFast8x16 builds the grayscale-fast-8x16 style for a grayscale
// panel with fast refresh: full animation.
func buildGrayscaleFast8x16(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast8x16Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 8, H: 16},
	Params: params{BuildFn: buildColorFast8x16},
}

// buildColorFast8x16 builds the color-fast-8x16 style for a color panel with
// fast refresh (TFT or color OLED): full animation.
func buildColorFast8x16(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
