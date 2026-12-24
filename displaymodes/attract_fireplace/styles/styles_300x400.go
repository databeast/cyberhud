package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 300x400 panels.

var MonoSlow300x400Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 300, H: 400},
	Params: params{BuildFn: buildMonoSlow300x400},
}

// buildMonoSlow300x400 builds the mono-slow-300x400 style: a 1-bit panel with slow refresh, showing the still.
func buildMonoSlow300x400(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 2)
}

var GrayscaleSlow300x400Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400},
	Params: params{BuildFn: buildGrayscaleSlow300x400},
}

// buildGrayscaleSlow300x400 builds the grayscale-slow-300x400 style.
func buildGrayscaleSlow300x400(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 2)
}

var ColorSlow300x400Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 300, H: 400},
	Params: params{BuildFn: buildColorSlow300x400},
}

// buildColorSlow300x400 builds the color-slow-300x400 style.
func buildColorSlow300x400(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 2)
}
