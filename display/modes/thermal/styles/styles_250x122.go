package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 250x122 panels.

var MonoSlow250x122OverviewStyle = def{
	name: "mono-slow-250x122-overview",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow250x122Overview},
}

// buildMonoSlow250x122Overview builds the mono-slow-250x122-overview style with the overview layout.
func buildMonoSlow250x122Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow250x122OverviewStyle = def{
	name: "grayscale-slow-250x122-overview",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow250x122Overview},
}

// buildGrayscaleSlow250x122Overview builds the grayscale-slow-250x122-overview style with the overview layout.
func buildGrayscaleSlow250x122Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow250x122DetailStyle = def{
	name: "grayscale-slow-250x122-detail",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow250x122Detail},
}

// buildGrayscaleSlow250x122Detail builds the grayscale-slow-250x122-detail style with the detail layout.
func buildGrayscaleSlow250x122Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleSlow250x122GraphStyle = def{
	name: "grayscale-slow-250x122-graph",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow250x122Graph},
}

// buildGrayscaleSlow250x122Graph builds the grayscale-slow-250x122-graph style with the graph layout.
func buildGrayscaleSlow250x122Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleSlow250x122MinimalStyle = def{
	name: "grayscale-slow-250x122-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow250x122Minimal},
}

// buildGrayscaleSlow250x122Minimal builds the grayscale-slow-250x122-minimal style with the minimal layout.
func buildGrayscaleSlow250x122Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow250x122OverviewStyle = def{
	name: "color-slow-250x122-overview",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow250x122Overview},
}

// buildColorSlow250x122Overview builds the color-slow-250x122-overview style with the overview layout.
func buildColorSlow250x122Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorSlow250x122DetailStyle = def{
	name: "color-slow-250x122-detail",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow250x122Detail},
}

// buildColorSlow250x122Detail builds the color-slow-250x122-detail style with the detail layout.
func buildColorSlow250x122Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorSlow250x122GraphStyle = def{
	name: "color-slow-250x122-graph",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow250x122Graph},
}

// buildColorSlow250x122Graph builds the color-slow-250x122-graph style with the graph layout.
func buildColorSlow250x122Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorSlow250x122MinimalStyle = def{
	name: "color-slow-250x122-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow250x122Minimal},
}

// buildColorSlow250x122Minimal builds the color-slow-250x122-minimal style with the minimal layout.
func buildColorSlow250x122Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var MonoSlow250x122CompactStyle = def{
	name: "mono-slow-250x122-compact",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow250x122Compact},
}

// buildMonoSlow250x122Compact builds the mono-slow-250x122-compact style with the compact layout.
func buildMonoSlow250x122Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var GrayscaleSlow250x122CompactStyle = def{
	name: "grayscale-slow-250x122-compact",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow250x122Compact},
}

// buildGrayscaleSlow250x122Compact builds the grayscale-slow-250x122-compact style with the compact layout.
func buildGrayscaleSlow250x122Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorSlow250x122CompactStyle = def{
	name: "color-slow-250x122-compact",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow250x122Compact},
}

// buildColorSlow250x122Compact builds the color-slow-250x122-compact style with the compact layout.
func buildColorSlow250x122Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}
