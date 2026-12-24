package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 200x200 panels.

var MonoSlow200x200Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 200, H: 200},
	Params: params{BuildFn: buildMonoSlow200x200},
}

// buildMonoSlow200x200 builds the mono-slow-200x200 style for a 1-bit slow
// panel: the still, no animation. It runs the shared engine; add calls after it
// to change this panel alone.
func buildMonoSlow200x200(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow200x200Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200},
	Params: params{BuildFn: buildGrayscaleSlow200x200},
}

// buildGrayscaleSlow200x200 builds the grayscale-slow-200x200 style for a
// grayscale slow panel: the still, no animation.
func buildGrayscaleSlow200x200(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow200x200Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 200, H: 200},
	Params: params{BuildFn: buildColorSlow200x200},
}

// buildColorSlow200x200 builds the color-slow-200x200 style for a color slow
// panel: the still, no animation.
func buildColorSlow200x200(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
