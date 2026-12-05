package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 128x32 panels.

var MonoSlow128x32MinimalStyle = def{
	name: "mono-slow-128x32-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x32Minimal},
}

// buildMonoSlow128x32Minimal builds the mono-slow-128x32-minimal style with the minimal layout.
func buildMonoSlow128x32Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var MonoFast128x32MinimalStyle = def{
	name: "mono-fast-128x32-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x32Minimal},
}

// buildMonoFast128x32Minimal builds the mono-fast-128x32-minimal style with the minimal layout.
func buildMonoFast128x32Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x32MinimalStyle = def{
	name: "grayscale-slow-128x32-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x32Minimal},
}

// buildGrayscaleSlow128x32Minimal builds the grayscale-slow-128x32-minimal style with the minimal layout.
func buildGrayscaleSlow128x32Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow128x32MinimalStyle = def{
	name: "color-slow-128x32-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x32Minimal},
}

// buildColorSlow128x32Minimal builds the color-slow-128x32-minimal style with the minimal layout.
func buildColorSlow128x32Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var MonoSlow128x32CompactStyle = def{
	name: "mono-slow-128x32-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x32Compact},
}

// buildMonoSlow128x32Compact builds the mono-slow-128x32-compact style with the compact layout.
func buildMonoSlow128x32Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var MonoFast128x32CompactStyle = def{
	name: "mono-fast-128x32-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x32Compact},
}

// buildMonoFast128x32Compact builds the mono-fast-128x32-compact style with the compact layout.
func buildMonoFast128x32Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x32CompactStyle = def{
	name: "grayscale-slow-128x32-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x32Compact},
}

// buildGrayscaleSlow128x32Compact builds the grayscale-slow-128x32-compact style with the compact layout.
func buildGrayscaleSlow128x32Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorSlow128x32CompactStyle = def{
	name: "color-slow-128x32-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x32Compact},
}

// buildColorSlow128x32Compact builds the color-slow-128x32-compact style with the compact layout.
func buildColorSlow128x32Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}
