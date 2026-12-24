package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 240x135 panels.

var GrayscaleFast240x135Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 240, H: 135},
	Params: params{BuildFn: buildGrayscaleFast240x135},
}

// buildGrayscaleFast240x135 builds the grayscale-fast-240x135 style.
func buildGrayscaleFast240x135(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorFast240x135Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 240, H: 135},
	Params: params{BuildFn: buildColorFast240x135},
}

// buildColorFast240x135 builds the color-fast-240x135 style.
func buildColorFast240x135(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
