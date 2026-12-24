package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 320x480 panels.

var GrayscaleFast320x480Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 320, H: 480},
	Params: params{BuildFn: buildGrayscaleFast320x480},
}

// buildGrayscaleFast320x480 builds the grayscale-fast-320x480 style.
func buildGrayscaleFast320x480(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 2)
}

var ColorFast320x480Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 320, H: 480},
	Params: params{BuildFn: buildColorFast320x480},
}

// buildColorFast320x480 builds the color-fast-320x480 style.
func buildColorFast320x480(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 2)
}
