package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 160x128 panels.

var GrayscaleFast160x128Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 160, H: 128},
	Params: params{BuildFn: buildGrayscaleFast160x128},
}

// buildGrayscaleFast160x128 builds the grayscale-fast-160x128 style.
func buildGrayscaleFast160x128(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorFast160x128Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 160, H: 128},
	Params: params{BuildFn: buildColorFast160x128},
}

// buildColorFast160x128 builds the color-fast-160x128 style.
func buildColorFast160x128(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
