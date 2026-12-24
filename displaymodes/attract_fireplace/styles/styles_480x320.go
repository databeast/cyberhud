package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 480x320 panels.

var GrayscaleFast480x320Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 480, H: 320},
	Params: params{BuildFn: buildGrayscaleFast480x320},
}

// buildGrayscaleFast480x320 builds the grayscale-fast-480x320 style.
func buildGrayscaleFast480x320(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 2)
}

var ColorFast480x320Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 480, H: 320},
	Params: params{BuildFn: buildColorFast480x320},
}

// buildColorFast480x320 builds the color-fast-480x320 style.
func buildColorFast480x320(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 2)
}
