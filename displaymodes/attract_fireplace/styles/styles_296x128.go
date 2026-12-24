package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 296x128 panels.

var MonoSlow296x128Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 296, H: 128},
	Params: params{BuildFn: buildMonoSlow296x128},
}

// buildMonoSlow296x128 builds the mono-slow-296x128 style: a 1-bit panel with slow refresh, showing the still.
func buildMonoSlow296x128(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var GrayscaleSlow296x128Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128},
	Params: params{BuildFn: buildGrayscaleSlow296x128},
}

// buildGrayscaleSlow296x128 builds the grayscale-slow-296x128 style.
func buildGrayscaleSlow296x128(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorSlow296x128Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 296, H: 128},
	Params: params{BuildFn: buildColorSlow296x128},
}

// buildColorSlow296x128 builds the color-slow-296x128 style.
func buildColorSlow296x128(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
