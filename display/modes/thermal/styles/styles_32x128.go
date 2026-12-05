package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 32x128 panels.

var MonoSlow32x128MinimalStyle = def{
	name: "mono-slow-32x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 32, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow32x128Minimal},
}

// buildMonoSlow32x128Minimal builds the mono-slow-32x128-minimal style with the minimal layout.
func buildMonoSlow32x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var MonoFast32x128MinimalStyle = def{
	name: "mono-fast-32x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 32, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast32x128Minimal},
}

// buildMonoFast32x128Minimal builds the mono-fast-32x128-minimal style with the minimal layout.
func buildMonoFast32x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow32x128MinimalStyle = def{
	name: "grayscale-slow-32x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 32, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow32x128Minimal},
}

// buildGrayscaleSlow32x128Minimal builds the grayscale-slow-32x128-minimal style with the minimal layout.
func buildGrayscaleSlow32x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow32x128MinimalStyle = def{
	name: "color-slow-32x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 32, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow32x128Minimal},
}

// buildColorSlow32x128Minimal builds the color-slow-32x128-minimal style with the minimal layout.
func buildColorSlow32x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}
