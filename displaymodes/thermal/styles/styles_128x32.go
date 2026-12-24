package styles

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 128x32 panels.

var MonoSlow128x32MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoSlow128x32Minimal},
}

// buildMonoSlow128x32Minimal builds the mono-slow-128x32-minimal style with the minimal layout.
func buildMonoSlow128x32Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoFast128x32MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32, Sub: "minimal"},
	p:  Params{BuildFn: buildMonoFast128x32Minimal},
}

// buildMonoFast128x32Minimal builds the mono-fast-128x32-minimal style with the minimal layout.
func buildMonoFast128x32Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var GrayscaleSlow128x32MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32, Sub: "minimal"},
	p:  Params{BuildFn: buildGrayscaleSlow128x32Minimal},
}

// buildGrayscaleSlow128x32Minimal builds the grayscale-slow-128x32-minimal style with the minimal layout.
func buildGrayscaleSlow128x32Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var ColorSlow128x32MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32, Sub: "minimal"},
	p:  Params{BuildFn: buildColorSlow128x32Minimal},
}

// buildColorSlow128x32Minimal builds the color-slow-128x32-minimal style with the minimal layout.
func buildColorSlow128x32Minimal(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(v, ctx, d)
}

var MonoSlow128x32CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32, Sub: "compact"},
	p:  Params{BuildFn: buildMonoSlow128x32Compact},
}

// buildMonoSlow128x32Compact builds the mono-slow-128x32-compact style with the compact layout.
func buildMonoSlow128x32Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var MonoFast128x32CompactStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32, Sub: "compact"},
	p:  Params{BuildFn: buildMonoFast128x32Compact},
}

// buildMonoFast128x32Compact builds the mono-fast-128x32-compact style with the compact layout.
func buildMonoFast128x32Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var GrayscaleSlow128x32CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32, Sub: "compact"},
	p:  Params{BuildFn: buildGrayscaleSlow128x32Compact},
}

// buildGrayscaleSlow128x32Compact builds the grayscale-slow-128x32-compact style with the compact layout.
func buildGrayscaleSlow128x32Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var ColorSlow128x32CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32, Sub: "compact"},
	p:  Params{BuildFn: buildColorSlow128x32Compact},
}

// buildColorSlow128x32Compact builds the color-slow-128x32-compact style with the compact layout.
func buildColorSlow128x32Compact(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(v, ctx, d)
}

var MonoSlow128x32FansStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32, Sub: "fans"},
	p:  Params{BuildFn: buildMonoSlow128x32Fans},
}

// buildMonoSlow128x32Fans builds the mono-slow-128x32-fans style with the fans layout.
func buildMonoSlow128x32Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var MonoFast128x32FansStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32, Sub: "fans"},
	p:  Params{BuildFn: buildMonoFast128x32Fans},
}

// buildMonoFast128x32Fans builds the mono-fast-128x32-fans style with the fans layout.
func buildMonoFast128x32Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var GrayscaleSlow128x32FansStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32, Sub: "fans"},
	p:  Params{BuildFn: buildGrayscaleSlow128x32Fans},
}

// buildGrayscaleSlow128x32Fans builds the grayscale-slow-128x32-fans style with the fans layout.
func buildGrayscaleSlow128x32Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}

var ColorSlow128x32FansStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32, Sub: "fans"},
	p:  Params{BuildFn: buildColorSlow128x32Fans},
}

// buildColorSlow128x32Fans builds the color-slow-128x32-fans style with the fans layout.
func buildColorSlow128x32Fans(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFansStyle(v, ctx, d)
}
