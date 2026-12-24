package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 128x128 panels.

var MonoFast128x128Style = def{
	Panel:  style.ID{Cap: style.MonoFast, W: 128, H: 128},
	Params: params{BuildFn: buildMonoFast128x128},
}

// buildMonoFast128x128 builds the mono-fast-128x128 style for a 1-bit panel
// with fast refresh (OLED): full animation. It runs the shared engine; add
// calls after it to change this panel alone.
func buildMonoFast128x128(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x128Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 128, H: 128},
	Params: params{BuildFn: buildGrayscaleFast128x128},
}

// buildGrayscaleFast128x128 builds the grayscale-fast-128x128 style for a
// grayscale panel with fast refresh: full animation.
func buildGrayscaleFast128x128(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast128x128Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 128, H: 128},
	Params: params{BuildFn: buildColorFast128x128},
}

// buildColorFast128x128 builds the color-fast-128x128 style for a color panel
// with fast refresh (TFT or color OLED): full animation.
func buildColorFast128x128(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
