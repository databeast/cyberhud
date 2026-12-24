package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 128x128 panels.

var MonoFast128x128Style = def{
	Panel:  style.ID{Cap: style.MonoFast, W: 128, H: 128},
	Params: params{BuildFn: buildMonoFast128x128},
}

// buildMonoFast128x128 builds the mono-fast-128x128 style: a 1-bit panel with fast refresh.
func buildMonoFast128x128(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var GrayscaleFast128x128Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 128, H: 128},
	Params: params{BuildFn: buildGrayscaleFast128x128},
}

// buildGrayscaleFast128x128 builds the grayscale-fast-128x128 style.
func buildGrayscaleFast128x128(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorFast128x128Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 128, H: 128},
	Params: params{BuildFn: buildColorFast128x128},
}

// buildColorFast128x128 builds the color-fast-128x128 style.
func buildColorFast128x128(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
