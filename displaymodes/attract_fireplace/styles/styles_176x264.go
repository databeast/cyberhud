package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 176x264 panels.

var MonoSlow176x264Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 176, H: 264},
	Params: params{BuildFn: buildMonoSlow176x264},
}

// buildMonoSlow176x264 builds the mono-slow-176x264 style: a 1-bit panel with slow refresh, showing the still.
func buildMonoSlow176x264(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var GrayscaleSlow176x264Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264},
	Params: params{BuildFn: buildGrayscaleSlow176x264},
}

// buildGrayscaleSlow176x264 builds the grayscale-slow-176x264 style.
func buildGrayscaleSlow176x264(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}

var ColorSlow176x264Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 176, H: 264},
	Params: params{BuildFn: buildColorSlow176x264},
}

// buildColorSlow176x264 builds the color-slow-176x264 style.
func buildColorSlow176x264(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
