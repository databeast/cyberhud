package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 128x128 panels.

var MonoSlow128x128OverviewStyle = def{
	name: "mono-slow-128x128-overview",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x128Overview},
}

// buildMonoSlow128x128Overview builds the mono-slow-128x128-overview style with the overview layout.
func buildMonoSlow128x128Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var MonoSlow128x128DetailStyle = def{
	name: "mono-slow-128x128-detail",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x128Detail},
}

// buildMonoSlow128x128Detail builds the mono-slow-128x128-detail style with the detail layout.
func buildMonoSlow128x128Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var MonoSlow128x128GraphStyle = def{
	name: "mono-slow-128x128-graph",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x128Graph},
}

// buildMonoSlow128x128Graph builds the mono-slow-128x128-graph style with the graph layout.
func buildMonoSlow128x128Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var MonoSlow128x128MinimalStyle = def{
	name: "mono-slow-128x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x128Minimal},
}

// buildMonoSlow128x128Minimal builds the mono-slow-128x128-minimal style with the minimal layout.
func buildMonoSlow128x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var MonoFast128x128OverviewStyle = def{
	name: "mono-fast-128x128-overview",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x128Overview},
}

// buildMonoFast128x128Overview builds the mono-fast-128x128-overview style with the overview layout.
func buildMonoFast128x128Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var MonoFast128x128DetailStyle = def{
	name: "mono-fast-128x128-detail",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x128Detail},
}

// buildMonoFast128x128Detail builds the mono-fast-128x128-detail style with the detail layout.
func buildMonoFast128x128Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var MonoFast128x128TimegraphStyle = def{
	name: "mono-fast-128x128-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x128Timegraph},
}

// buildMonoFast128x128Timegraph builds the mono-fast-128x128-timegraph style with the timegraph layout.
func buildMonoFast128x128Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var MonoFast128x128GraphStyle = def{
	name: "mono-fast-128x128-graph",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x128Graph},
}

// buildMonoFast128x128Graph builds the mono-fast-128x128-graph style with the graph layout.
func buildMonoFast128x128Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var MonoFast128x128MinimalStyle = def{
	name: "mono-fast-128x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x128Minimal},
}

// buildMonoFast128x128Minimal builds the mono-fast-128x128-minimal style with the minimal layout.
func buildMonoFast128x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x128OverviewStyle = def{
	name: "grayscale-slow-128x128-overview",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x128Overview},
}

// buildGrayscaleSlow128x128Overview builds the grayscale-slow-128x128-overview style with the overview layout.
func buildGrayscaleSlow128x128Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x128DetailStyle = def{
	name: "grayscale-slow-128x128-detail",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x128Detail},
}

// buildGrayscaleSlow128x128Detail builds the grayscale-slow-128x128-detail style with the detail layout.
func buildGrayscaleSlow128x128Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x128GraphStyle = def{
	name: "grayscale-slow-128x128-graph",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x128Graph},
}

// buildGrayscaleSlow128x128Graph builds the grayscale-slow-128x128-graph style with the graph layout.
func buildGrayscaleSlow128x128Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x128MinimalStyle = def{
	name: "grayscale-slow-128x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x128Minimal},
}

// buildGrayscaleSlow128x128Minimal builds the grayscale-slow-128x128-minimal style with the minimal layout.
func buildGrayscaleSlow128x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x128OverviewStyle = def{
	name: "grayscale-fast-128x128-overview",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x128Overview},
}

// buildGrayscaleFast128x128Overview builds the grayscale-fast-128x128-overview style with the overview layout.
func buildGrayscaleFast128x128Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x128TimegraphStyle = def{
	name: "grayscale-fast-128x128-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x128Timegraph},
}

// buildGrayscaleFast128x128Timegraph builds the grayscale-fast-128x128-timegraph style with the timegraph layout.
func buildGrayscaleFast128x128Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x128DetailStyle = def{
	name: "grayscale-fast-128x128-detail",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x128Detail},
}

// buildGrayscaleFast128x128Detail builds the grayscale-fast-128x128-detail style with the detail layout.
func buildGrayscaleFast128x128Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x128GraphStyle = def{
	name: "grayscale-fast-128x128-graph",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x128Graph},
}

// buildGrayscaleFast128x128Graph builds the grayscale-fast-128x128-graph style with the graph layout.
func buildGrayscaleFast128x128Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x128MinimalStyle = def{
	name: "grayscale-fast-128x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x128Minimal},
}

// buildGrayscaleFast128x128Minimal builds the grayscale-fast-128x128-minimal style with the minimal layout.
func buildGrayscaleFast128x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow128x128OverviewStyle = def{
	name: "color-slow-128x128-overview",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x128Overview},
}

// buildColorSlow128x128Overview builds the color-slow-128x128-overview style with the overview layout.
func buildColorSlow128x128Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorSlow128x128DetailStyle = def{
	name: "color-slow-128x128-detail",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x128Detail},
}

// buildColorSlow128x128Detail builds the color-slow-128x128-detail style with the detail layout.
func buildColorSlow128x128Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorSlow128x128GraphStyle = def{
	name: "color-slow-128x128-graph",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x128Graph},
}

// buildColorSlow128x128Graph builds the color-slow-128x128-graph style with the graph layout.
func buildColorSlow128x128Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorSlow128x128MinimalStyle = def{
	name: "color-slow-128x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x128Minimal},
}

// buildColorSlow128x128Minimal builds the color-slow-128x128-minimal style with the minimal layout.
func buildColorSlow128x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorFast128x128OverviewStyle = def{
	name: "color-fast-128x128-overview",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x128Overview},
}

// buildColorFast128x128Overview builds the color-fast-128x128-overview style with the overview layout.
func buildColorFast128x128Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorFast128x128TimegraphStyle = def{
	name: "color-fast-128x128-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x128Timegraph},
}

// buildColorFast128x128Timegraph builds the color-fast-128x128-timegraph style with the timegraph layout.
func buildColorFast128x128Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var ColorFast128x128DetailStyle = def{
	name: "color-fast-128x128-detail",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x128Detail},
}

// buildColorFast128x128Detail builds the color-fast-128x128-detail style with the detail layout.
func buildColorFast128x128Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorFast128x128GraphStyle = def{
	name: "color-fast-128x128-graph",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x128Graph},
}

// buildColorFast128x128Graph builds the color-fast-128x128-graph style with the graph layout.
func buildColorFast128x128Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorFast128x128MinimalStyle = def{
	name: "color-fast-128x128-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x128Minimal},
}

// buildColorFast128x128Minimal builds the color-fast-128x128-minimal style with the minimal layout.
func buildColorFast128x128Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var MonoSlow128x128CompactStyle = def{
	name: "mono-slow-128x128-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x128Compact},
}

// buildMonoSlow128x128Compact builds the mono-slow-128x128-compact style with the compact layout.
func buildMonoSlow128x128Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var MonoFast128x128CompactStyle = def{
	name: "mono-fast-128x128-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x128Compact},
}

// buildMonoFast128x128Compact builds the mono-fast-128x128-compact style with the compact layout.
func buildMonoFast128x128Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x128CompactStyle = def{
	name: "grayscale-slow-128x128-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x128Compact},
}

// buildGrayscaleSlow128x128Compact builds the grayscale-slow-128x128-compact style with the compact layout.
func buildGrayscaleSlow128x128Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x128CompactStyle = def{
	name: "grayscale-fast-128x128-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x128Compact},
}

// buildGrayscaleFast128x128Compact builds the grayscale-fast-128x128-compact style with the compact layout.
func buildGrayscaleFast128x128Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorSlow128x128CompactStyle = def{
	name: "color-slow-128x128-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x128Compact},
}

// buildColorSlow128x128Compact builds the color-slow-128x128-compact style with the compact layout.
func buildColorSlow128x128Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorFast128x128CompactStyle = def{
	name: "color-fast-128x128-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x128Compact},
}

// buildColorFast128x128Compact builds the color-fast-128x128-compact style with the compact layout.
func buildColorFast128x128Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}
