package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 250x122 panels.

var MonoSlow250x122Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 250, H: 122},
	Params: params{BuildFn: buildMonoSlow250x122},
}

// buildMonoSlow250x122 builds the mono-slow-250x122 style: a 1-bit panel with slow refresh, showing the still.
func buildMonoSlow250x122(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var GrayscaleSlow250x122Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122},
	Params: params{BuildFn: buildGrayscaleSlow250x122},
}

// buildGrayscaleSlow250x122 builds the grayscale-slow-250x122 style.
func buildGrayscaleSlow250x122(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorSlow250x122Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 250, H: 122},
	Params: params{BuildFn: buildColorSlow250x122},
}

// buildColorSlow250x122 builds the color-slow-250x122 style.
func buildColorSlow250x122(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
