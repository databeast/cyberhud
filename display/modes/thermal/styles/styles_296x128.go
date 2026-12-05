package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 296x128 panels.

var GrayscaleSlow296x128OverviewStyle = def{
	name: "grayscale-slow-296x128-overview",
	reqs: style.SurfaceRequirements{MinWidth: 296, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow296x128Overview},
}

// buildGrayscaleSlow296x128Overview builds the grayscale-slow-296x128-overview style with the overview layout.
func buildGrayscaleSlow296x128Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow296x128DetailStyle = def{
	name: "grayscale-slow-296x128-detail",
	reqs: style.SurfaceRequirements{MinWidth: 296, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow296x128Detail},
}

// buildGrayscaleSlow296x128Detail builds the grayscale-slow-296x128-detail style with the detail layout.
func buildGrayscaleSlow296x128Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleSlow296x128GraphStyle = def{
	name: "grayscale-slow-296x128-graph",
	reqs: style.SurfaceRequirements{MinWidth: 296, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow296x128Graph},
}

// buildGrayscaleSlow296x128Graph builds the grayscale-slow-296x128-graph style with the graph layout.
func buildGrayscaleSlow296x128Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleSlow296x128MinimalStyle = def{
	name: "grayscale-slow-296x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 296, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow296x128Minimal},
}

// buildGrayscaleSlow296x128Minimal builds the grayscale-slow-296x128-minimal style with the minimal layout.
func buildGrayscaleSlow296x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow296x128OverviewStyle = def{
	name: "color-slow-296x128-overview",
	reqs: style.SurfaceRequirements{MinWidth: 296, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow296x128Overview},
}

// buildColorSlow296x128Overview builds the color-slow-296x128-overview style with the overview layout.
func buildColorSlow296x128Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorSlow296x128DetailStyle = def{
	name: "color-slow-296x128-detail",
	reqs: style.SurfaceRequirements{MinWidth: 296, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow296x128Detail},
}

// buildColorSlow296x128Detail builds the color-slow-296x128-detail style with the detail layout.
func buildColorSlow296x128Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorSlow296x128GraphStyle = def{
	name: "color-slow-296x128-graph",
	reqs: style.SurfaceRequirements{MinWidth: 296, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow296x128Graph},
}

// buildColorSlow296x128Graph builds the color-slow-296x128-graph style with the graph layout.
func buildColorSlow296x128Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorSlow296x128MinimalStyle = def{
	name: "color-slow-296x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 296, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow296x128Minimal},
}

// buildColorSlow296x128Minimal builds the color-slow-296x128-minimal style with the minimal layout.
func buildColorSlow296x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow296x128CompactStyle = def{
	name: "grayscale-slow-296x128-compact",
	reqs: style.SurfaceRequirements{MinWidth: 296, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow296x128Compact},
}

// buildGrayscaleSlow296x128Compact builds the grayscale-slow-296x128-compact style with the compact layout.
func buildGrayscaleSlow296x128Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorSlow296x128CompactStyle = def{
	name: "color-slow-296x128-compact",
	reqs: style.SurfaceRequirements{MinWidth: 296, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow296x128Compact},
}

// buildColorSlow296x128Compact builds the color-slow-296x128-compact style with the compact layout.
func buildColorSlow296x128Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}
