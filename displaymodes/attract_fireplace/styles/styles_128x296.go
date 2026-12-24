package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 128x296 panels.

var MonoSlow128x296Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 128, H: 296},
	Params: params{BuildFn: buildMonoSlow128x296},
}

// buildMonoSlow128x296 builds the mono-slow-128x296 style: a 1-bit panel with slow refresh, showing the still.
func buildMonoSlow128x296(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var GrayscaleSlow128x296Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296},
	Params: params{BuildFn: buildGrayscaleSlow128x296},
}

// buildGrayscaleSlow128x296 builds the grayscale-slow-128x296 style.
func buildGrayscaleSlow128x296(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorSlow128x296Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 128, H: 296},
	Params: params{BuildFn: buildColorSlow128x296},
}

// buildColorSlow128x296 builds the color-slow-128x296 style.
func buildColorSlow128x296(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
