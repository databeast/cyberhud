package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 240x240 panels.

var GrayscaleFast240x240Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 240, H: 240},
	Params: params{BuildFn: buildGrayscaleFast240x240},
}

// buildGrayscaleFast240x240 builds the grayscale-fast-240x240 style.
func buildGrayscaleFast240x240(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorFast240x240Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 240, H: 240},
	Params: params{BuildFn: buildColorFast240x240},
}

// buildColorFast240x240 builds the color-fast-240x240 style.
func buildColorFast240x240(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
