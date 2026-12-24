package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 135x240 panels.

var GrayscaleFast135x240Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 135, H: 240},
	Params: params{BuildFn: buildGrayscaleFast135x240},
}

// buildGrayscaleFast135x240 builds the grayscale-fast-135x240 style.
func buildGrayscaleFast135x240(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorFast135x240Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 135, H: 240},
	Params: params{BuildFn: buildColorFast135x240},
}

// buildColorFast135x240 builds the color-fast-135x240 style.
func buildColorFast135x240(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
