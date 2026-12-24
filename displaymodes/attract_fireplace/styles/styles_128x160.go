package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 128x160 panels.

var GrayscaleFast128x160Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 128, H: 160},
	Params: params{BuildFn: buildGrayscaleFast128x160},
}

// buildGrayscaleFast128x160 builds the grayscale-fast-128x160 style.
func buildGrayscaleFast128x160(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorFast128x160Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 128, H: 160},
	Params: params{BuildFn: buildColorFast128x160},
}

// buildColorFast128x160 builds the color-fast-128x160 style.
func buildColorFast128x160(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
