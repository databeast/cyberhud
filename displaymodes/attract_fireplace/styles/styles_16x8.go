package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 16x8 panels.

var MonoFast16x8Style = def{
	Panel:  style.ID{Cap: style.MonoFast, W: 16, H: 8},
	Params: params{BuildFn: buildMonoFast16x8},
}

// buildMonoFast16x8 builds the mono-fast-16x8 style: a 1-bit panel with fast refresh.
func buildMonoFast16x8(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var GrayscaleFast16x8Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 16, H: 8},
	Params: params{BuildFn: buildGrayscaleFast16x8},
}

// buildGrayscaleFast16x8 builds the grayscale-fast-16x8 style.
func buildGrayscaleFast16x8(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorFast16x8Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 16, H: 8},
	Params: params{BuildFn: buildColorFast16x8},
}

// buildColorFast16x8 builds the color-fast-16x8 style.
func buildColorFast16x8(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
