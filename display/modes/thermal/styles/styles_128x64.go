package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 128x64 panels.

var MonoSlow128x64OverviewStyle = def{
	name: "mono-slow-128x64-overview",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x64Overview},
}

// buildMonoSlow128x64Overview builds the mono-slow-128x64-overview style with the overview layout.
func buildMonoSlow128x64Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var MonoSlow128x64DetailStyle = def{
	name: "mono-slow-128x64-detail",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x64Detail},
}

// buildMonoSlow128x64Detail builds the mono-slow-128x64-detail style with the detail layout.
func buildMonoSlow128x64Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var MonoSlow128x64GraphStyle = def{
	name: "mono-slow-128x64-graph",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x64Graph},
}

// buildMonoSlow128x64Graph builds the mono-slow-128x64-graph style with the graph layout.
func buildMonoSlow128x64Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var MonoSlow128x64MinimalStyle = def{
	name: "mono-slow-128x64-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x64Minimal},
}

// buildMonoSlow128x64Minimal builds the mono-slow-128x64-minimal style with the minimal layout.
func buildMonoSlow128x64Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var MonoFast128x64OverviewStyle = def{
	name: "mono-fast-128x64-overview",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x64Overview},
}

// buildMonoFast128x64Overview builds the mono-fast-128x64-overview style with the overview layout.
func buildMonoFast128x64Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var MonoFast128x64TimegraphStyle = def{
	name: "mono-fast-128x64-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x64Timegraph},
}

// buildMonoFast128x64Timegraph builds the mono-fast-128x64-timegraph style with the timegraph layout.
func buildMonoFast128x64Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var MonoFast128x64DetailStyle = def{
	name: "mono-fast-128x64-detail",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x64Detail},
}

// buildMonoFast128x64Detail builds the mono-fast-128x64-detail style with the detail layout.
func buildMonoFast128x64Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var MonoFast128x64GraphStyle = def{
	name: "mono-fast-128x64-graph",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x64Graph},
}

// buildMonoFast128x64Graph builds the mono-fast-128x64-graph style with the graph layout.
func buildMonoFast128x64Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var MonoFast128x64MinimalStyle = def{
	name: "mono-fast-128x64-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x64Minimal},
}

// buildMonoFast128x64Minimal builds the mono-fast-128x64-minimal style with the minimal layout.
func buildMonoFast128x64Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x64OverviewStyle = def{
	name: "grayscale-slow-128x64-overview",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x64Overview},
}

// buildGrayscaleSlow128x64Overview builds the grayscale-slow-128x64-overview style with the overview layout.
func buildGrayscaleSlow128x64Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x64DetailStyle = def{
	name: "grayscale-slow-128x64-detail",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x64Detail},
}

// buildGrayscaleSlow128x64Detail builds the grayscale-slow-128x64-detail style with the detail layout.
func buildGrayscaleSlow128x64Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x64GraphStyle = def{
	name: "grayscale-slow-128x64-graph",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x64Graph},
}

// buildGrayscaleSlow128x64Graph builds the grayscale-slow-128x64-graph style with the graph layout.
func buildGrayscaleSlow128x64Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x64MinimalStyle = def{
	name: "grayscale-slow-128x64-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x64Minimal},
}

// buildGrayscaleSlow128x64Minimal builds the grayscale-slow-128x64-minimal style with the minimal layout.
func buildGrayscaleSlow128x64Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x64OverviewStyle = def{
	name: "grayscale-fast-128x64-overview",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x64Overview},
}

// buildGrayscaleFast128x64Overview builds the grayscale-fast-128x64-overview style with the overview layout.
func buildGrayscaleFast128x64Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorSlow128x64OverviewStyle = def{
	name: "color-slow-128x64-overview",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x64Overview},
}

// buildColorSlow128x64Overview builds the color-slow-128x64-overview style with the overview layout.
func buildColorSlow128x64Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorSlow128x64DetailStyle = def{
	name: "color-slow-128x64-detail",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x64Detail},
}

// buildColorSlow128x64Detail builds the color-slow-128x64-detail style with the detail layout.
func buildColorSlow128x64Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorSlow128x64GraphStyle = def{
	name: "color-slow-128x64-graph",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x64Graph},
}

// buildColorSlow128x64Graph builds the color-slow-128x64-graph style with the graph layout.
func buildColorSlow128x64Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorSlow128x64MinimalStyle = def{
	name: "color-slow-128x64-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x64Minimal},
}

// buildColorSlow128x64Minimal builds the color-slow-128x64-minimal style with the minimal layout.
func buildColorSlow128x64Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var MonoSlow128x64CompactStyle = def{
	name: "mono-slow-128x64-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x64Compact},
}

// buildMonoSlow128x64Compact builds the mono-slow-128x64-compact style with the compact layout.
func buildMonoSlow128x64Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var MonoFast128x64CompactStyle = def{
	name: "mono-fast-128x64-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x64Compact},
}

// buildMonoFast128x64Compact builds the mono-fast-128x64-compact style with the compact layout.
func buildMonoFast128x64Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x64CompactStyle = def{
	name: "grayscale-slow-128x64-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x64Compact},
}

// buildGrayscaleSlow128x64Compact builds the grayscale-slow-128x64-compact style with the compact layout.
func buildGrayscaleSlow128x64Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x64CompactStyle = def{
	name: "grayscale-fast-128x64-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x64Compact},
}

// buildGrayscaleFast128x64Compact builds the grayscale-fast-128x64-compact style with the compact layout.
func buildGrayscaleFast128x64Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorSlow128x64CompactStyle = def{
	name: "color-slow-128x64-compact",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x64Compact},
}

// buildColorSlow128x64Compact builds the color-slow-128x64-compact style with the compact layout.
func buildColorSlow128x64Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}
