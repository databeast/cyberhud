package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 264x176 panels.

var GrayscaleSlow264x176OverviewStyle = def{
	name: "grayscale-slow-264x176-overview",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow264x176Overview},
}

// buildGrayscaleSlow264x176Overview builds the grayscale-slow-264x176-overview style with the overview layout.
func buildGrayscaleSlow264x176Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow264x176DetailStyle = def{
	name: "grayscale-slow-264x176-detail",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow264x176Detail},
}

// buildGrayscaleSlow264x176Detail builds the grayscale-slow-264x176-detail style with the detail layout.
func buildGrayscaleSlow264x176Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleSlow264x176GraphStyle = def{
	name: "grayscale-slow-264x176-graph",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow264x176Graph},
}

// buildGrayscaleSlow264x176Graph builds the grayscale-slow-264x176-graph style with the graph layout.
func buildGrayscaleSlow264x176Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleSlow264x176MinimalStyle = def{
	name: "grayscale-slow-264x176-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow264x176Minimal},
}

// buildGrayscaleSlow264x176Minimal builds the grayscale-slow-264x176-minimal style with the minimal layout.
func buildGrayscaleSlow264x176Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow264x176OverviewStyle = def{
	name: "color-slow-264x176-overview",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow264x176Overview},
}

// buildColorSlow264x176Overview builds the color-slow-264x176-overview style with the overview layout.
func buildColorSlow264x176Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorSlow264x176DetailStyle = def{
	name: "color-slow-264x176-detail",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow264x176Detail},
}

// buildColorSlow264x176Detail builds the color-slow-264x176-detail style with the detail layout.
func buildColorSlow264x176Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorSlow264x176GraphStyle = def{
	name: "color-slow-264x176-graph",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow264x176Graph},
}

// buildColorSlow264x176Graph builds the color-slow-264x176-graph style with the graph layout.
func buildColorSlow264x176Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorSlow264x176MinimalStyle = def{
	name: "color-slow-264x176-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow264x176Minimal},
}

// buildColorSlow264x176Minimal builds the color-slow-264x176-minimal style with the minimal layout.
func buildColorSlow264x176Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow264x176CompactStyle = def{
	name: "grayscale-slow-264x176-compact",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow264x176Compact},
}

// buildGrayscaleSlow264x176Compact builds the grayscale-slow-264x176-compact style with the compact layout.
func buildGrayscaleSlow264x176Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorSlow264x176CompactStyle = def{
	name: "color-slow-264x176-compact",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow264x176Compact},
}

// buildColorSlow264x176Compact builds the color-slow-264x176-compact style with the compact layout.
func buildColorSlow264x176Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}
