package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 250x122 panels.

var MonoSlow250x122Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 250, H: 122},
	Params: params{BuildFn: buildMonoSlow250x122},
}

// buildMonoSlow250x122 builds the mono-slow-250x122 style for a 1-bit slow
// panel: the still, no animation. It runs the shared engine; add calls after it
// to change this panel alone.
func buildMonoSlow250x122(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow250x122Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122},
	Params: params{BuildFn: buildGrayscaleSlow250x122},
}

// buildGrayscaleSlow250x122 builds the grayscale-slow-250x122 style for a
// grayscale slow panel: the still, no animation.
func buildGrayscaleSlow250x122(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow250x122Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 250, H: 122},
	Params: params{BuildFn: buildColorSlow250x122},
}

// buildColorSlow250x122 builds the color-slow-250x122 style for a color slow
// panel: the still, no animation.
func buildColorSlow250x122(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
