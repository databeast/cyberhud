package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 104x212 panels.

var MonoSlow104x212Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 104, H: 212},
	Params: params{BuildFn: buildMonoSlow104x212},
}

// buildMonoSlow104x212 builds the mono-slow-104x212 style for a 1-bit slow
// panel: the still, no animation. It runs the shared engine; add calls after it
// to change this panel alone.
func buildMonoSlow104x212(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow104x212Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212},
	Params: params{BuildFn: buildGrayscaleSlow104x212},
}

// buildGrayscaleSlow104x212 builds the grayscale-slow-104x212 style for a
// grayscale slow panel: the still, no animation.
func buildGrayscaleSlow104x212(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow104x212Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 104, H: 212},
	Params: params{BuildFn: buildColorSlow104x212},
}

// buildColorSlow104x212 builds the color-slow-104x212 style for a color slow
// panel: the still, no animation.
func buildColorSlow104x212(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
