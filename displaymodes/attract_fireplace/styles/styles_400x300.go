package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 400x300 panels.

var MonoSlow400x300Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 400, H: 300},
	Params: params{BuildFn: buildMonoSlow400x300},
}

// buildMonoSlow400x300 builds the mono-slow-400x300 style: a 1-bit panel with slow refresh, showing the still.
func buildMonoSlow400x300(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 2)
}

var GrayscaleSlow400x300Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300},
	Params: params{BuildFn: buildGrayscaleSlow400x300},
}

// buildGrayscaleSlow400x300 builds the grayscale-slow-400x300 style.
func buildGrayscaleSlow400x300(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 2)
}

var ColorSlow400x300Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 400, H: 300},
	Params: params{BuildFn: buildColorSlow400x300},
}

// buildColorSlow400x300 builds the color-slow-400x300 style.
func buildColorSlow400x300(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 2)
}
