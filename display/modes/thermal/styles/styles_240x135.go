package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 240x135 panels.

var MonoSlow240x135OverviewStyle = def{
	name: "mono-slow-240x135-overview",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow240x135Overview},
}

// buildMonoSlow240x135Overview builds the mono-slow-240x135-overview style with the overview layout.
func buildMonoSlow240x135Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var MonoSlow240x135DetailStyle = def{
	name: "mono-slow-240x135-detail",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow240x135Detail},
}

// buildMonoSlow240x135Detail builds the mono-slow-240x135-detail style with the detail layout.
func buildMonoSlow240x135Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var MonoSlow240x135GraphStyle = def{
	name: "mono-slow-240x135-graph",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow240x135Graph},
}

// buildMonoSlow240x135Graph builds the mono-slow-240x135-graph style with the graph layout.
func buildMonoSlow240x135Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var MonoSlow240x135MinimalStyle = def{
	name: "mono-slow-240x135-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow240x135Minimal},
}

// buildMonoSlow240x135Minimal builds the mono-slow-240x135-minimal style with the minimal layout.
func buildMonoSlow240x135Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow240x135OverviewStyle = def{
	name: "grayscale-slow-240x135-overview",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow240x135Overview},
}

// buildGrayscaleSlow240x135Overview builds the grayscale-slow-240x135-overview style with the overview layout.
func buildGrayscaleSlow240x135Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow240x135DetailStyle = def{
	name: "grayscale-slow-240x135-detail",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow240x135Detail},
}

// buildGrayscaleSlow240x135Detail builds the grayscale-slow-240x135-detail style with the detail layout.
func buildGrayscaleSlow240x135Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleSlow240x135GraphStyle = def{
	name: "grayscale-slow-240x135-graph",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow240x135Graph},
}

// buildGrayscaleSlow240x135Graph builds the grayscale-slow-240x135-graph style with the graph layout.
func buildGrayscaleSlow240x135Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleSlow240x135MinimalStyle = def{
	name: "grayscale-slow-240x135-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow240x135Minimal},
}

// buildGrayscaleSlow240x135Minimal builds the grayscale-slow-240x135-minimal style with the minimal layout.
func buildGrayscaleSlow240x135Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleFast240x135OverviewStyle = def{
	name: "grayscale-fast-240x135-overview",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x135Overview},
}

// buildGrayscaleFast240x135Overview builds the grayscale-fast-240x135-overview style with the overview layout.
func buildGrayscaleFast240x135Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleFast240x135TimegraphStyle = def{
	name: "grayscale-fast-240x135-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x135Timegraph},
}

// buildGrayscaleFast240x135Timegraph builds the grayscale-fast-240x135-timegraph style with the timegraph layout.
func buildGrayscaleFast240x135Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast240x135DetailStyle = def{
	name: "grayscale-fast-240x135-detail",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x135Detail},
}

// buildGrayscaleFast240x135Detail builds the grayscale-fast-240x135-detail style with the detail layout.
func buildGrayscaleFast240x135Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleFast240x135GraphStyle = def{
	name: "grayscale-fast-240x135-graph",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x135Graph},
}

// buildGrayscaleFast240x135Graph builds the grayscale-fast-240x135-graph style with the graph layout.
func buildGrayscaleFast240x135Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast240x135MinimalStyle = def{
	name: "grayscale-fast-240x135-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x135Minimal},
}

// buildGrayscaleFast240x135Minimal builds the grayscale-fast-240x135-minimal style with the minimal layout.
func buildGrayscaleFast240x135Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow240x135OverviewStyle = def{
	name: "color-slow-240x135-overview",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow240x135Overview},
}

// buildColorSlow240x135Overview builds the color-slow-240x135-overview style with the overview layout.
func buildColorSlow240x135Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorSlow240x135DetailStyle = def{
	name: "color-slow-240x135-detail",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow240x135Detail},
}

// buildColorSlow240x135Detail builds the color-slow-240x135-detail style with the detail layout.
func buildColorSlow240x135Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorSlow240x135GraphStyle = def{
	name: "color-slow-240x135-graph",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow240x135Graph},
}

// buildColorSlow240x135Graph builds the color-slow-240x135-graph style with the graph layout.
func buildColorSlow240x135Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorSlow240x135MinimalStyle = def{
	name: "color-slow-240x135-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow240x135Minimal},
}

// buildColorSlow240x135Minimal builds the color-slow-240x135-minimal style with the minimal layout.
func buildColorSlow240x135Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorFast240x135OverviewStyle = def{
	name: "color-fast-240x135-overview",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x135Overview},
}

// buildColorFast240x135Overview builds the color-fast-240x135-overview style with the overview layout.
func buildColorFast240x135Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorFast240x135TimegraphStyle = def{
	name: "color-fast-240x135-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x135Timegraph},
}

// buildColorFast240x135Timegraph builds the color-fast-240x135-timegraph style with the timegraph layout.
func buildColorFast240x135Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var ColorFast240x135DetailStyle = def{
	name: "color-fast-240x135-detail",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x135Detail},
}

// buildColorFast240x135Detail builds the color-fast-240x135-detail style with the detail layout.
func buildColorFast240x135Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorFast240x135GraphStyle = def{
	name: "color-fast-240x135-graph",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x135Graph},
}

// buildColorFast240x135Graph builds the color-fast-240x135-graph style with the graph layout.
func buildColorFast240x135Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorFast240x135MinimalStyle = def{
	name: "color-fast-240x135-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x135Minimal},
}

// buildColorFast240x135Minimal builds the color-fast-240x135-minimal style with the minimal layout.
func buildColorFast240x135Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var MonoSlow240x135CompactStyle = def{
	name: "mono-slow-240x135-compact",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow240x135Compact},
}

// buildMonoSlow240x135Compact builds the mono-slow-240x135-compact style with the compact layout.
func buildMonoSlow240x135Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var GrayscaleSlow240x135CompactStyle = def{
	name: "grayscale-slow-240x135-compact",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow240x135Compact},
}

// buildGrayscaleSlow240x135Compact builds the grayscale-slow-240x135-compact style with the compact layout.
func buildGrayscaleSlow240x135Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var GrayscaleFast240x135CompactStyle = def{
	name: "grayscale-fast-240x135-compact",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x135Compact},
}

// buildGrayscaleFast240x135Compact builds the grayscale-fast-240x135-compact style with the compact layout.
func buildGrayscaleFast240x135Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorSlow240x135CompactStyle = def{
	name: "color-slow-240x135-compact",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow240x135Compact},
}

// buildColorSlow240x135Compact builds the color-slow-240x135-compact style with the compact layout.
func buildColorSlow240x135Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorFast240x135CompactStyle = def{
	name: "color-fast-240x135-compact",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x135Compact},
}

// buildColorFast240x135Compact builds the color-fast-240x135-compact style with the compact layout.
func buildColorFast240x135Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}
