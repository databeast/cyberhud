package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 160x128 panels.

var MonoSlow160x128OverviewStyle = def{
	name: "mono-slow-160x128-overview",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow160x128Overview},
}

// buildMonoSlow160x128Overview builds the mono-slow-160x128-overview style with the overview layout.
func buildMonoSlow160x128Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var MonoSlow160x128DetailStyle = def{
	name: "mono-slow-160x128-detail",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow160x128Detail},
}

// buildMonoSlow160x128Detail builds the mono-slow-160x128-detail style with the detail layout.
func buildMonoSlow160x128Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var MonoSlow160x128GraphStyle = def{
	name: "mono-slow-160x128-graph",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow160x128Graph},
}

// buildMonoSlow160x128Graph builds the mono-slow-160x128-graph style with the graph layout.
func buildMonoSlow160x128Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var MonoSlow160x128MinimalStyle = def{
	name: "mono-slow-160x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow160x128Minimal},
}

// buildMonoSlow160x128Minimal builds the mono-slow-160x128-minimal style with the minimal layout.
func buildMonoSlow160x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow160x128OverviewStyle = def{
	name: "grayscale-slow-160x128-overview",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow160x128Overview},
}

// buildGrayscaleSlow160x128Overview builds the grayscale-slow-160x128-overview style with the overview layout.
func buildGrayscaleSlow160x128Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow160x128DetailStyle = def{
	name: "grayscale-slow-160x128-detail",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow160x128Detail},
}

// buildGrayscaleSlow160x128Detail builds the grayscale-slow-160x128-detail style with the detail layout.
func buildGrayscaleSlow160x128Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleSlow160x128GraphStyle = def{
	name: "grayscale-slow-160x128-graph",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow160x128Graph},
}

// buildGrayscaleSlow160x128Graph builds the grayscale-slow-160x128-graph style with the graph layout.
func buildGrayscaleSlow160x128Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleSlow160x128MinimalStyle = def{
	name: "grayscale-slow-160x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow160x128Minimal},
}

// buildGrayscaleSlow160x128Minimal builds the grayscale-slow-160x128-minimal style with the minimal layout.
func buildGrayscaleSlow160x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleFast160x128OverviewStyle = def{
	name: "grayscale-fast-160x128-overview",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast160x128Overview},
}

// buildGrayscaleFast160x128Overview builds the grayscale-fast-160x128-overview style with the overview layout.
func buildGrayscaleFast160x128Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleFast160x128TimegraphStyle = def{
	name: "grayscale-fast-160x128-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast160x128Timegraph},
}

// buildGrayscaleFast160x128Timegraph builds the grayscale-fast-160x128-timegraph style with the timegraph layout.
func buildGrayscaleFast160x128Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast160x128DetailStyle = def{
	name: "grayscale-fast-160x128-detail",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast160x128Detail},
}

// buildGrayscaleFast160x128Detail builds the grayscale-fast-160x128-detail style with the detail layout.
func buildGrayscaleFast160x128Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleFast160x128GraphStyle = def{
	name: "grayscale-fast-160x128-graph",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast160x128Graph},
}

// buildGrayscaleFast160x128Graph builds the grayscale-fast-160x128-graph style with the graph layout.
func buildGrayscaleFast160x128Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast160x128MinimalStyle = def{
	name: "grayscale-fast-160x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast160x128Minimal},
}

// buildGrayscaleFast160x128Minimal builds the grayscale-fast-160x128-minimal style with the minimal layout.
func buildGrayscaleFast160x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow160x128OverviewStyle = def{
	name: "color-slow-160x128-overview",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow160x128Overview},
}

// buildColorSlow160x128Overview builds the color-slow-160x128-overview style with the overview layout.
func buildColorSlow160x128Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorSlow160x128DetailStyle = def{
	name: "color-slow-160x128-detail",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow160x128Detail},
}

// buildColorSlow160x128Detail builds the color-slow-160x128-detail style with the detail layout.
func buildColorSlow160x128Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorSlow160x128GraphStyle = def{
	name: "color-slow-160x128-graph",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow160x128Graph},
}

// buildColorSlow160x128Graph builds the color-slow-160x128-graph style with the graph layout.
func buildColorSlow160x128Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorSlow160x128MinimalStyle = def{
	name: "color-slow-160x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow160x128Minimal},
}

// buildColorSlow160x128Minimal builds the color-slow-160x128-minimal style with the minimal layout.
func buildColorSlow160x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorFast160x128OverviewStyle = def{
	name: "color-fast-160x128-overview",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast160x128Overview},
}

// buildColorFast160x128Overview builds the color-fast-160x128-overview style with the overview layout.
func buildColorFast160x128Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorFast160x128TimegraphStyle = def{
	name: "color-fast-160x128-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast160x128Timegraph},
}

// buildColorFast160x128Timegraph builds the color-fast-160x128-timegraph style with the timegraph layout.
func buildColorFast160x128Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var ColorFast160x128DetailStyle = def{
	name: "color-fast-160x128-detail",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast160x128Detail},
}

// buildColorFast160x128Detail builds the color-fast-160x128-detail style with the detail layout.
func buildColorFast160x128Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorFast160x128GraphStyle = def{
	name: "color-fast-160x128-graph",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast160x128Graph},
}

// buildColorFast160x128Graph builds the color-fast-160x128-graph style with the graph layout.
func buildColorFast160x128Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorFast160x128MinimalStyle = def{
	name: "color-fast-160x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast160x128Minimal},
}

// buildColorFast160x128Minimal builds the color-fast-160x128-minimal style with the minimal layout.
func buildColorFast160x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var MonoSlow160x128CompactStyle = def{
	name: "mono-slow-160x128-compact",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow160x128Compact},
}

// buildMonoSlow160x128Compact builds the mono-slow-160x128-compact style with the compact layout.
func buildMonoSlow160x128Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var GrayscaleSlow160x128CompactStyle = def{
	name: "grayscale-slow-160x128-compact",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow160x128Compact},
}

// buildGrayscaleSlow160x128Compact builds the grayscale-slow-160x128-compact style with the compact layout.
func buildGrayscaleSlow160x128Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var GrayscaleFast160x128CompactStyle = def{
	name: "grayscale-fast-160x128-compact",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast160x128Compact},
}

// buildGrayscaleFast160x128Compact builds the grayscale-fast-160x128-compact style with the compact layout.
func buildGrayscaleFast160x128Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorSlow160x128CompactStyle = def{
	name: "color-slow-160x128-compact",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow160x128Compact},
}

// buildColorSlow160x128Compact builds the color-slow-160x128-compact style with the compact layout.
func buildColorSlow160x128Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorFast160x128CompactStyle = def{
	name: "color-fast-160x128-compact",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast160x128Compact},
}

// buildColorFast160x128Compact builds the color-fast-160x128-compact style with the compact layout.
func buildColorFast160x128Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}
