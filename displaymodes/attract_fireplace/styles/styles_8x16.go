package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 8x16 panels.

var MonoFast8x16Style = def{
	Panel:  style.ID{Cap: style.MonoFast, W: 8, H: 16},
	Params: params{BuildFn: buildMonoFast8x16},
}

// buildMonoFast8x16 builds the mono-fast-8x16 style: a 1-bit panel with fast refresh.
func buildMonoFast8x16(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var GrayscaleFast8x16Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 8, H: 16},
	Params: params{BuildFn: buildGrayscaleFast8x16},
}

// buildGrayscaleFast8x16 builds the grayscale-fast-8x16 style.
func buildGrayscaleFast8x16(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorFast8x16Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 8, H: 16},
	Params: params{BuildFn: buildColorFast8x16},
}

// buildColorFast8x16 builds the color-fast-8x16 style.
func buildColorFast8x16(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
