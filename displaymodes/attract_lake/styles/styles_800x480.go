package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 800x480 panels.

var MonoSlow800x480Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 800, H: 480},
	Params: params{BuildFn: buildMonoSlow800x480},
}

// buildMonoSlow800x480 builds the mono-slow-800x480 style for a 1-bit slow
// panel: the still, no animation. It runs the shared engine; add calls after it
// to change this panel alone.
func buildMonoSlow800x480(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow800x480Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480},
	Params: params{BuildFn: buildGrayscaleSlow800x480},
}

// buildGrayscaleSlow800x480 builds the grayscale-slow-800x480 style for a
// grayscale slow panel: the still, no animation.
func buildGrayscaleSlow800x480(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast800x480Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
	Params: params{BuildFn: buildGrayscaleFast800x480},
}

// buildGrayscaleFast800x480 builds the grayscale-fast-800x480 style for a
// grayscale panel with fast refresh: full animation.
func buildGrayscaleFast800x480(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow800x480Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 800, H: 480},
	Params: params{BuildFn: buildColorSlow800x480},
}

// buildColorSlow800x480 builds the color-slow-800x480 style for a color slow
// panel: the still, no animation.
func buildColorSlow800x480(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast800x480Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 800, H: 480},
	Params: params{BuildFn: buildColorFast800x480},
}

// buildColorFast800x480 builds the color-fast-800x480 style for a color panel
// with fast refresh (TFT or color OLED): full animation.
func buildColorFast800x480(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
