package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 32x128 panels.

var MonoSlow32x128MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoSlow32x128Minimal},
}

// buildMonoSlow32x128Minimal builds the mono-slow-32x128-minimal style with the minimal layout.
func buildMonoSlow32x128Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoFast32x128MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoFast32x128Minimal},
}

// buildMonoFast32x128Minimal builds the mono-fast-32x128-minimal style with the minimal layout.
func buildMonoFast32x128Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow32x128MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow32x128Minimal},
}

// buildGrayscaleSlow32x128Minimal builds the grayscale-slow-32x128-minimal style with the minimal layout.
func buildGrayscaleSlow32x128Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow32x128MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow32x128Minimal},
}

// buildColorSlow32x128Minimal builds the color-slow-32x128-minimal style with the minimal layout.
func buildColorSlow32x128Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}
