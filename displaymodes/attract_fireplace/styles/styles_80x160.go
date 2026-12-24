package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 80x160 panels.

var GrayscaleFast80x160Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 80, H: 160},
	Params: params{BuildFn: buildGrayscaleFast80x160},
}

// buildGrayscaleFast80x160 builds the grayscale-fast-80x160 style.
func buildGrayscaleFast80x160(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorFast80x160Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 80, H: 160},
	Params: params{BuildFn: buildColorFast80x160},
}

// buildColorFast80x160 builds the color-fast-80x160 style.
func buildColorFast80x160(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
