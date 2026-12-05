package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 160x80 panels.

var MonoSlow160x80OverviewStyle = def{
	name: "mono-slow-160x80-overview",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow160x80Overview},
}

// buildMonoSlow160x80Overview builds the mono-slow-160x80-overview style with the overview layout.
func buildMonoSlow160x80Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var MonoSlow160x80DetailStyle = def{
	name: "mono-slow-160x80-detail",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow160x80Detail},
}

// buildMonoSlow160x80Detail builds the mono-slow-160x80-detail style with the detail layout.
func buildMonoSlow160x80Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var MonoSlow160x80GraphStyle = def{
	name: "mono-slow-160x80-graph",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow160x80Graph},
}

// buildMonoSlow160x80Graph builds the mono-slow-160x80-graph style with the graph layout.
func buildMonoSlow160x80Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var MonoSlow160x80MinimalStyle = def{
	name: "mono-slow-160x80-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow160x80Minimal},
}

// buildMonoSlow160x80Minimal builds the mono-slow-160x80-minimal style with the minimal layout.
func buildMonoSlow160x80Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow160x80OverviewStyle = def{
	name: "grayscale-slow-160x80-overview",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow160x80Overview},
}

// buildGrayscaleSlow160x80Overview builds the grayscale-slow-160x80-overview style with the overview layout.
func buildGrayscaleSlow160x80Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow160x80DetailStyle = def{
	name: "grayscale-slow-160x80-detail",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow160x80Detail},
}

// buildGrayscaleSlow160x80Detail builds the grayscale-slow-160x80-detail style with the detail layout.
func buildGrayscaleSlow160x80Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleSlow160x80GraphStyle = def{
	name: "grayscale-slow-160x80-graph",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow160x80Graph},
}

// buildGrayscaleSlow160x80Graph builds the grayscale-slow-160x80-graph style with the graph layout.
func buildGrayscaleSlow160x80Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleSlow160x80MinimalStyle = def{
	name: "grayscale-slow-160x80-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow160x80Minimal},
}

// buildGrayscaleSlow160x80Minimal builds the grayscale-slow-160x80-minimal style with the minimal layout.
func buildGrayscaleSlow160x80Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleFast160x80OverviewStyle = def{
	name: "grayscale-fast-160x80-overview",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast160x80Overview},
}

// buildGrayscaleFast160x80Overview builds the grayscale-fast-160x80-overview style with the overview layout.
func buildGrayscaleFast160x80Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleFast160x80TimegraphStyle = def{
	name: "grayscale-fast-160x80-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast160x80Timegraph},
}

// buildGrayscaleFast160x80Timegraph builds the grayscale-fast-160x80-timegraph style with the timegraph layout.
func buildGrayscaleFast160x80Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast160x80DetailStyle = def{
	name: "grayscale-fast-160x80-detail",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast160x80Detail},
}

// buildGrayscaleFast160x80Detail builds the grayscale-fast-160x80-detail style with the detail layout.
func buildGrayscaleFast160x80Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleFast160x80GraphStyle = def{
	name: "grayscale-fast-160x80-graph",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast160x80Graph},
}

// buildGrayscaleFast160x80Graph builds the grayscale-fast-160x80-graph style with the graph layout.
func buildGrayscaleFast160x80Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast160x80MinimalStyle = def{
	name: "grayscale-fast-160x80-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast160x80Minimal},
}

// buildGrayscaleFast160x80Minimal builds the grayscale-fast-160x80-minimal style with the minimal layout.
func buildGrayscaleFast160x80Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow160x80OverviewStyle = def{
	name: "color-slow-160x80-overview",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow160x80Overview},
}

// buildColorSlow160x80Overview builds the color-slow-160x80-overview style with the overview layout.
func buildColorSlow160x80Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorSlow160x80DetailStyle = def{
	name: "color-slow-160x80-detail",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow160x80Detail},
}

// buildColorSlow160x80Detail builds the color-slow-160x80-detail style with the detail layout.
func buildColorSlow160x80Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorSlow160x80GraphStyle = def{
	name: "color-slow-160x80-graph",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow160x80Graph},
}

// buildColorSlow160x80Graph builds the color-slow-160x80-graph style with the graph layout.
func buildColorSlow160x80Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorSlow160x80MinimalStyle = def{
	name: "color-slow-160x80-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow160x80Minimal},
}

// buildColorSlow160x80Minimal builds the color-slow-160x80-minimal style with the minimal layout.
func buildColorSlow160x80Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorFast160x80OverviewStyle = def{
	name: "color-fast-160x80-overview",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast160x80Overview},
}

// buildColorFast160x80Overview builds the color-fast-160x80-overview style with the overview layout.
func buildColorFast160x80Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorFast160x80TimegraphStyle = def{
	name: "color-fast-160x80-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast160x80Timegraph},
}

// buildColorFast160x80Timegraph builds the color-fast-160x80-timegraph style with the timegraph layout.
func buildColorFast160x80Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var ColorFast160x80DetailStyle = def{
	name: "color-fast-160x80-detail",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast160x80Detail},
}

// buildColorFast160x80Detail builds the color-fast-160x80-detail style with the detail layout.
func buildColorFast160x80Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorFast160x80GraphStyle = def{
	name: "color-fast-160x80-graph",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast160x80Graph},
}

// buildColorFast160x80Graph builds the color-fast-160x80-graph style with the graph layout.
func buildColorFast160x80Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorFast160x80MinimalStyle = def{
	name: "color-fast-160x80-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast160x80Minimal},
}

// buildColorFast160x80Minimal builds the color-fast-160x80-minimal style with the minimal layout.
func buildColorFast160x80Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var MonoSlow160x80CompactStyle = def{
	name: "mono-slow-160x80-compact",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow160x80Compact},
}

// buildMonoSlow160x80Compact builds the mono-slow-160x80-compact style with the compact layout.
func buildMonoSlow160x80Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var GrayscaleSlow160x80CompactStyle = def{
	name: "grayscale-slow-160x80-compact",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow160x80Compact},
}

// buildGrayscaleSlow160x80Compact builds the grayscale-slow-160x80-compact style with the compact layout.
func buildGrayscaleSlow160x80Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var GrayscaleFast160x80CompactStyle = def{
	name: "grayscale-fast-160x80-compact",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast160x80Compact},
}

// buildGrayscaleFast160x80Compact builds the grayscale-fast-160x80-compact style with the compact layout.
func buildGrayscaleFast160x80Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorSlow160x80CompactStyle = def{
	name: "color-slow-160x80-compact",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow160x80Compact},
}

// buildColorSlow160x80Compact builds the color-slow-160x80-compact style with the compact layout.
func buildColorSlow160x80Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorFast160x80CompactStyle = def{
	name: "color-fast-160x80-compact",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast160x80Compact},
}

// buildColorFast160x80Compact builds the color-fast-160x80-compact style with the compact layout.
func buildColorFast160x80Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}
