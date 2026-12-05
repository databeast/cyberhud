package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 212x104 panels.

var GrayscaleSlow212x104OverviewStyle = def{
	name: "grayscale-slow-212x104-overview",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow212x104Overview},
}

// buildGrayscaleSlow212x104Overview builds the grayscale-slow-212x104-overview style with the overview layout.
func buildGrayscaleSlow212x104Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow212x104DetailStyle = def{
	name: "grayscale-slow-212x104-detail",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow212x104Detail},
}

// buildGrayscaleSlow212x104Detail builds the grayscale-slow-212x104-detail style with the detail layout.
func buildGrayscaleSlow212x104Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleSlow212x104GraphStyle = def{
	name: "grayscale-slow-212x104-graph",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow212x104Graph},
}

// buildGrayscaleSlow212x104Graph builds the grayscale-slow-212x104-graph style with the graph layout.
func buildGrayscaleSlow212x104Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleSlow212x104MinimalStyle = def{
	name: "grayscale-slow-212x104-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow212x104Minimal},
}

// buildGrayscaleSlow212x104Minimal builds the grayscale-slow-212x104-minimal style with the minimal layout.
func buildGrayscaleSlow212x104Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow212x104OverviewStyle = def{
	name: "color-slow-212x104-overview",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow212x104Overview},
}

// buildColorSlow212x104Overview builds the color-slow-212x104-overview style with the overview layout.
func buildColorSlow212x104Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorSlow212x104DetailStyle = def{
	name: "color-slow-212x104-detail",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow212x104Detail},
}

// buildColorSlow212x104Detail builds the color-slow-212x104-detail style with the detail layout.
func buildColorSlow212x104Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorSlow212x104GraphStyle = def{
	name: "color-slow-212x104-graph",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow212x104Graph},
}

// buildColorSlow212x104Graph builds the color-slow-212x104-graph style with the graph layout.
func buildColorSlow212x104Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorSlow212x104MinimalStyle = def{
	name: "color-slow-212x104-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow212x104Minimal},
}

// buildColorSlow212x104Minimal builds the color-slow-212x104-minimal style with the minimal layout.
func buildColorSlow212x104Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow212x104CompactStyle = def{
	name: "grayscale-slow-212x104-compact",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow212x104Compact},
}

// buildGrayscaleSlow212x104Compact builds the grayscale-slow-212x104-compact style with the compact layout.
func buildGrayscaleSlow212x104Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorSlow212x104CompactStyle = def{
	name: "color-slow-212x104-compact",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow212x104Compact},
}

// buildColorSlow212x104Compact builds the color-slow-212x104-compact style with the compact layout.
func buildColorSlow212x104Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}
