package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 122x250 panels.

var MonoSlow122x250Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 122, H: 250},
	Params: params{BuildFn: buildMonoSlow122x250},
}

// buildMonoSlow122x250 builds the mono-slow-122x250 style: a 1-bit panel with slow refresh, showing the still.
func buildMonoSlow122x250(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var GrayscaleSlow122x250Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
	Params: params{BuildFn: buildGrayscaleSlow122x250},
}

// buildGrayscaleSlow122x250 builds the grayscale-slow-122x250 style.
func buildGrayscaleSlow122x250(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorSlow122x250Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 122, H: 250},
	Params: params{BuildFn: buildColorSlow122x250},
}

// buildColorSlow122x250 builds the color-slow-122x250 style.
func buildColorSlow122x250(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
