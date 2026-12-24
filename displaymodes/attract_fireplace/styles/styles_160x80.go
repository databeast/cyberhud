package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 160x80 panels.

var GrayscaleFast160x80Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 160, H: 80},
	Params: params{BuildFn: buildGrayscaleFast160x80},
}

// buildGrayscaleFast160x80 builds the grayscale-fast-160x80 style.
func buildGrayscaleFast160x80(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorFast160x80Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 160, H: 80},
	Params: params{BuildFn: buildColorFast160x80},
}

// buildColorFast160x80 builds the color-fast-160x80 style.
func buildColorFast160x80(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
