package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 122x250 panels.

var MonoSlow122x250Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 122, H: 250},
	Params: params{BuildFn: buildMonoSlow122x250},
}

// buildMonoSlow122x250 builds the mono-slow-122x250 style for a 1-bit slow
// panel: the still, no animation. It runs the shared engine; add calls after it
// to change this panel alone.
func buildMonoSlow122x250(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow122x250Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
	Params: params{BuildFn: buildGrayscaleSlow122x250},
}

// buildGrayscaleSlow122x250 builds the grayscale-slow-122x250 style for a
// grayscale slow panel: the still, no animation.
func buildGrayscaleSlow122x250(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow122x250Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 122, H: 250},
	Params: params{BuildFn: buildColorSlow122x250},
}

// buildColorSlow122x250 builds the color-slow-122x250 style for a color slow
// panel: the still, no animation.
func buildColorSlow122x250(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
