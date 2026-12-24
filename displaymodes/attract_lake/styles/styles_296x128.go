package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 296x128 panels.

var MonoSlow296x128Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 296, H: 128},
	Params: params{BuildFn: buildMonoSlow296x128},
}

// buildMonoSlow296x128 builds the mono-slow-296x128 style for a 1-bit slow
// panel: the still, no animation. It runs the shared engine; add calls after it
// to change this panel alone.
func buildMonoSlow296x128(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow296x128Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128},
	Params: params{BuildFn: buildGrayscaleSlow296x128},
}

// buildGrayscaleSlow296x128 builds the grayscale-slow-296x128 style for a
// grayscale slow panel: the still, no animation.
func buildGrayscaleSlow296x128(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow296x128Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 296, H: 128},
	Params: params{BuildFn: buildColorSlow296x128},
}

// buildColorSlow296x128 builds the color-slow-296x128 style for a color slow
// panel: the still, no animation.
func buildColorSlow296x128(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
