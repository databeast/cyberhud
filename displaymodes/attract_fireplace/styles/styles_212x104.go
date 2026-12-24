package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 212x104 panels.

var MonoSlow212x104Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 212, H: 104},
	Params: params{BuildFn: buildMonoSlow212x104},
}

// buildMonoSlow212x104 builds the mono-slow-212x104 style: a 1-bit panel with slow refresh, showing the still.
func buildMonoSlow212x104(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var GrayscaleSlow212x104Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104},
	Params: params{BuildFn: buildGrayscaleSlow212x104},
}

// buildGrayscaleSlow212x104 builds the grayscale-slow-212x104 style.
func buildGrayscaleSlow212x104(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorSlow212x104Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 212, H: 104},
	Params: params{BuildFn: buildColorSlow212x104},
}

// buildColorSlow212x104 builds the color-slow-212x104 style.
func buildColorSlow212x104(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
