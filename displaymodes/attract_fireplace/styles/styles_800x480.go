package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 800x480 panels.

var MonoSlow800x480Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 800, H: 480},
	Params: params{BuildFn: buildMonoSlow800x480},
}

// buildMonoSlow800x480 builds the mono-slow-800x480 style: a 1-bit panel with slow refresh, showing the still.
func buildMonoSlow800x480(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 3)
}

var GrayscaleSlow800x480Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480},
	Params: params{BuildFn: buildGrayscaleSlow800x480},
}

// buildGrayscaleSlow800x480 builds the grayscale-slow-800x480 style.
func buildGrayscaleSlow800x480(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 3)
}

var ColorSlow800x480Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 800, H: 480},
	Params: params{BuildFn: buildColorSlow800x480},
}

// buildColorSlow800x480 builds the color-slow-800x480 style.
func buildColorSlow800x480(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 3)
}

var GrayscaleFast800x480Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
	Params: params{BuildFn: buildGrayscaleFast800x480},
}

// buildGrayscaleFast800x480 builds the grayscale-fast-800x480 style.
func buildGrayscaleFast800x480(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 3)
}

var ColorFast800x480Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 800, H: 480},
	Params: params{BuildFn: buildColorFast800x480},
}

// buildColorFast800x480 builds the color-fast-800x480 style.
func buildColorFast800x480(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 3)
}
