package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 320x240 panels.

var GrayscaleFast320x240Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 320, H: 240},
	Params: params{BuildFn: buildGrayscaleFast320x240},
}

// buildGrayscaleFast320x240 builds the grayscale-fast-320x240 style.
func buildGrayscaleFast320x240(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorFast320x240Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 320, H: 240},
	Params: params{BuildFn: buildColorFast320x240},
}

// buildColorFast320x240 builds the color-fast-320x240 style.
func buildColorFast320x240(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
