package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 264x176 panels.

var MonoSlow264x176Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 264, H: 176},
	Params: params{BuildFn: buildMonoSlow264x176},
}

// buildMonoSlow264x176 builds the mono-slow-264x176 style: a 1-bit panel with slow refresh, showing the still.
func buildMonoSlow264x176(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var GrayscaleSlow264x176Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176},
	Params: params{BuildFn: buildGrayscaleSlow264x176},
}

// buildGrayscaleSlow264x176 builds the grayscale-slow-264x176 style.
func buildGrayscaleSlow264x176(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorSlow264x176Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 264, H: 176},
	Params: params{BuildFn: buildColorSlow264x176},
}

// buildColorSlow264x176 builds the color-slow-264x176 style.
func buildColorSlow264x176(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
