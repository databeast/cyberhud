package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 128x296 panels.

var MonoSlow128x296Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 128, H: 296},
	Params: params{BuildFn: buildMonoSlow128x296},
}

// buildMonoSlow128x296 builds the mono-slow-128x296 style for a 1-bit slow
// panel: the still, no animation. It runs the shared engine; add calls after it
// to change this panel alone.
func buildMonoSlow128x296(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x296Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296},
	Params: params{BuildFn: buildGrayscaleSlow128x296},
}

// buildGrayscaleSlow128x296 builds the grayscale-slow-128x296 style for a
// grayscale slow panel: the still, no animation.
func buildGrayscaleSlow128x296(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x296Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 128, H: 296},
	Params: params{BuildFn: buildColorSlow128x296},
}

// buildColorSlow128x296 builds the color-slow-128x296 style for a color slow
// panel: the still, no animation.
func buildColorSlow128x296(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
