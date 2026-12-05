package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 480x320 panels.

var MonoSlow480x320OverviewStyle = def{
	name: "mono-slow-480x320-overview",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow480x320Overview},
}

// buildMonoSlow480x320Overview builds the mono-slow-480x320-overview style with the overview layout.
func buildMonoSlow480x320Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var MonoSlow480x320DetailStyle = def{
	name: "mono-slow-480x320-detail",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow480x320Detail},
}

// buildMonoSlow480x320Detail builds the mono-slow-480x320-detail style with the detail layout.
func buildMonoSlow480x320Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var MonoSlow480x320GraphStyle = def{
	name: "mono-slow-480x320-graph",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow480x320Graph},
}

// buildMonoSlow480x320Graph builds the mono-slow-480x320-graph style with the graph layout.
func buildMonoSlow480x320Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var MonoSlow480x320MinimalStyle = def{
	name: "mono-slow-480x320-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow480x320Minimal},
}

// buildMonoSlow480x320Minimal builds the mono-slow-480x320-minimal style with the minimal layout.
func buildMonoSlow480x320Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow480x320OverviewStyle = def{
	name: "grayscale-slow-480x320-overview",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow480x320Overview},
}

// buildGrayscaleSlow480x320Overview builds the grayscale-slow-480x320-overview style with the overview layout.
func buildGrayscaleSlow480x320Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow480x320DetailStyle = def{
	name: "grayscale-slow-480x320-detail",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow480x320Detail},
}

// buildGrayscaleSlow480x320Detail builds the grayscale-slow-480x320-detail style with the detail layout.
func buildGrayscaleSlow480x320Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleSlow480x320GraphStyle = def{
	name: "grayscale-slow-480x320-graph",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow480x320Graph},
}

// buildGrayscaleSlow480x320Graph builds the grayscale-slow-480x320-graph style with the graph layout.
func buildGrayscaleSlow480x320Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleSlow480x320MinimalStyle = def{
	name: "grayscale-slow-480x320-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow480x320Minimal},
}

// buildGrayscaleSlow480x320Minimal builds the grayscale-slow-480x320-minimal style with the minimal layout.
func buildGrayscaleSlow480x320Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleFast480x320OverviewStyle = def{
	name: "grayscale-fast-480x320-overview",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast480x320Overview},
}

// buildGrayscaleFast480x320Overview builds the grayscale-fast-480x320-overview style with the overview layout.
func buildGrayscaleFast480x320Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleFast480x320TimegraphStyle = def{
	name: "grayscale-fast-480x320-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast480x320Timegraph},
}

// buildGrayscaleFast480x320Timegraph builds the grayscale-fast-480x320-timegraph style with the timegraph layout.
func buildGrayscaleFast480x320Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast480x320DetailStyle = def{
	name: "grayscale-fast-480x320-detail",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast480x320Detail},
}

// buildGrayscaleFast480x320Detail builds the grayscale-fast-480x320-detail style with the detail layout.
func buildGrayscaleFast480x320Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleFast480x320GraphStyle = def{
	name: "grayscale-fast-480x320-graph",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast480x320Graph},
}

// buildGrayscaleFast480x320Graph builds the grayscale-fast-480x320-graph style with the graph layout.
func buildGrayscaleFast480x320Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast480x320MinimalStyle = def{
	name: "grayscale-fast-480x320-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast480x320Minimal},
}

// buildGrayscaleFast480x320Minimal builds the grayscale-fast-480x320-minimal style with the minimal layout.
func buildGrayscaleFast480x320Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow480x320OverviewStyle = def{
	name: "color-slow-480x320-overview",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow480x320Overview},
}

// buildColorSlow480x320Overview builds the color-slow-480x320-overview style with the overview layout.
func buildColorSlow480x320Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorSlow480x320DetailStyle = def{
	name: "color-slow-480x320-detail",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow480x320Detail},
}

// buildColorSlow480x320Detail builds the color-slow-480x320-detail style with the detail layout.
func buildColorSlow480x320Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorSlow480x320GraphStyle = def{
	name: "color-slow-480x320-graph",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow480x320Graph},
}

// buildColorSlow480x320Graph builds the color-slow-480x320-graph style with the graph layout.
func buildColorSlow480x320Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorSlow480x320MinimalStyle = def{
	name: "color-slow-480x320-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow480x320Minimal},
}

// buildColorSlow480x320Minimal builds the color-slow-480x320-minimal style with the minimal layout.
func buildColorSlow480x320Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorFast480x320OverviewStyle = def{
	name: "color-fast-480x320-overview",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast480x320Overview},
}

// buildColorFast480x320Overview builds the color-fast-480x320-overview style with the overview layout.
func buildColorFast480x320Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorFast480x320TimegraphStyle = def{
	name: "color-fast-480x320-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast480x320Timegraph},
}

// buildColorFast480x320Timegraph builds the color-fast-480x320-timegraph style with the timegraph layout.
func buildColorFast480x320Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var ColorFast480x320DetailStyle = def{
	name: "color-fast-480x320-detail",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast480x320Detail},
}

// buildColorFast480x320Detail builds the color-fast-480x320-detail style with the detail layout.
func buildColorFast480x320Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorFast480x320GraphStyle = def{
	name: "color-fast-480x320-graph",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast480x320Graph},
}

// buildColorFast480x320Graph builds the color-fast-480x320-graph style with the graph layout.
func buildColorFast480x320Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorFast480x320MinimalStyle = def{
	name: "color-fast-480x320-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast480x320Minimal},
}

// buildColorFast480x320Minimal builds the color-fast-480x320-minimal style with the minimal layout.
func buildColorFast480x320Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}
