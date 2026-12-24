package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 200x200 panels.

var MonoSlow200x200Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 200, H: 200},
	Params: params{BuildFn: buildMonoSlow200x200},
}

// buildMonoSlow200x200 builds the mono-slow-200x200 style: a 1-bit panel with slow refresh, showing the still.
func buildMonoSlow200x200(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var GrayscaleSlow200x200Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200},
	Params: params{BuildFn: buildGrayscaleSlow200x200},
}

// buildGrayscaleSlow200x200 builds the grayscale-slow-200x200 style.
func buildGrayscaleSlow200x200(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorSlow200x200Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 200, H: 200},
	Params: params{BuildFn: buildColorSlow200x200},
}

// buildColorSlow200x200 builds the color-slow-200x200 style.
func buildColorSlow200x200(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
