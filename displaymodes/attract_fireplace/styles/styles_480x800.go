package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 480x800 panels.

var MonoSlow480x800Style = def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 480, H: 800},
	Params: params{BuildFn: buildMonoSlow480x800},
}

// buildMonoSlow480x800 builds the mono-slow-480x800 style: a 1-bit panel with slow refresh, showing the still.
func buildMonoSlow480x800(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 3)
}

var GrayscaleSlow480x800Style = def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800},
	Params: params{BuildFn: buildGrayscaleSlow480x800},
}

// buildGrayscaleSlow480x800 builds the grayscale-slow-480x800 style.
func buildGrayscaleSlow480x800(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 3)
}

var ColorSlow480x800Style = def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 480, H: 800},
	Params: params{BuildFn: buildColorSlow480x800},
}

// buildColorSlow480x800 builds the color-slow-480x800 style.
func buildColorSlow480x800(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 3)
}

var GrayscaleFast480x800Style = def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 480, H: 800},
	Params: params{BuildFn: buildGrayscaleFast480x800},
}

// buildGrayscaleFast480x800 builds the grayscale-fast-480x800 style.
func buildGrayscaleFast480x800(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 3)
}

var ColorFast480x800Style = def{
	Panel:  style.ID{Cap: style.ColorFast, W: 480, H: 800},
	Params: params{BuildFn: buildColorFast480x800},
}

// buildColorFast480x800 builds the color-fast-480x800 style.
func buildColorFast480x800(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 3)
}
