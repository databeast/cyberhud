package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 264x176 panels.

var MonoSlow264x176Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 264, H: 176},
	Params: params{BuildFn: buildMonoSlow264x176},
}

// buildMonoSlow264x176 builds the mono-slow-264x176 style for a 1-bit slow
// panel: the still, no animation. It runs the shared engine; add calls after it
// to change this panel alone.
func buildMonoSlow264x176(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow264x176Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176},
	Params: params{BuildFn: buildGrayscaleSlow264x176},
}

// buildGrayscaleSlow264x176 builds the grayscale-slow-264x176 style for a
// grayscale slow panel: the still, no animation.
func buildGrayscaleSlow264x176(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow264x176Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 264, H: 176},
	Params: params{BuildFn: buildColorSlow264x176},
}

// buildColorSlow264x176 builds the color-slow-264x176 style for a color slow
// panel: the still, no animation.
func buildColorSlow264x176(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
