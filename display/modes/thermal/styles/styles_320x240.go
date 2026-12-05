package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 320x240 panels.

var MonoSlow320x240OverviewStyle = def{
	name: "mono-slow-320x240-overview",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow320x240Overview},
}

// buildMonoSlow320x240Overview builds the mono-slow-320x240-overview style with the overview layout.
func buildMonoSlow320x240Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var MonoSlow320x240DetailStyle = def{
	name: "mono-slow-320x240-detail",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow320x240Detail},
}

// buildMonoSlow320x240Detail builds the mono-slow-320x240-detail style with the detail layout.
func buildMonoSlow320x240Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var MonoSlow320x240GraphStyle = def{
	name: "mono-slow-320x240-graph",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow320x240Graph},
}

// buildMonoSlow320x240Graph builds the mono-slow-320x240-graph style with the graph layout.
func buildMonoSlow320x240Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var MonoSlow320x240MinimalStyle = def{
	name: "mono-slow-320x240-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow320x240Minimal},
}

// buildMonoSlow320x240Minimal builds the mono-slow-320x240-minimal style with the minimal layout.
func buildMonoSlow320x240Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow320x240OverviewStyle = def{
	name: "grayscale-slow-320x240-overview",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow320x240Overview},
}

// buildGrayscaleSlow320x240Overview builds the grayscale-slow-320x240-overview style with the overview layout.
func buildGrayscaleSlow320x240Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow320x240DetailStyle = def{
	name: "grayscale-slow-320x240-detail",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow320x240Detail},
}

// buildGrayscaleSlow320x240Detail builds the grayscale-slow-320x240-detail style with the detail layout.
func buildGrayscaleSlow320x240Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleSlow320x240GraphStyle = def{
	name: "grayscale-slow-320x240-graph",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow320x240Graph},
}

// buildGrayscaleSlow320x240Graph builds the grayscale-slow-320x240-graph style with the graph layout.
func buildGrayscaleSlow320x240Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleSlow320x240MinimalStyle = def{
	name: "grayscale-slow-320x240-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow320x240Minimal},
}

// buildGrayscaleSlow320x240Minimal builds the grayscale-slow-320x240-minimal style with the minimal layout.
func buildGrayscaleSlow320x240Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleFast320x240OverviewStyle = def{
	name: "grayscale-fast-320x240-overview",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast320x240Overview},
}

// buildGrayscaleFast320x240Overview builds the grayscale-fast-320x240-overview style with the overview layout.
func buildGrayscaleFast320x240Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleFast320x240TimegraphStyle = def{
	name: "grayscale-fast-320x240-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast320x240Timegraph},
}

// buildGrayscaleFast320x240Timegraph builds the grayscale-fast-320x240-timegraph style with the timegraph layout.
func buildGrayscaleFast320x240Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast320x240DetailStyle = def{
	name: "grayscale-fast-320x240-detail",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast320x240Detail},
}

// buildGrayscaleFast320x240Detail builds the grayscale-fast-320x240-detail style with the detail layout.
func buildGrayscaleFast320x240Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleFast320x240GraphStyle = def{
	name: "grayscale-fast-320x240-graph",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast320x240Graph},
}

// buildGrayscaleFast320x240Graph builds the grayscale-fast-320x240-graph style with the graph layout.
func buildGrayscaleFast320x240Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast320x240MinimalStyle = def{
	name: "grayscale-fast-320x240-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast320x240Minimal},
}

// buildGrayscaleFast320x240Minimal builds the grayscale-fast-320x240-minimal style with the minimal layout.
func buildGrayscaleFast320x240Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow320x240OverviewStyle = def{
	name: "color-slow-320x240-overview",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow320x240Overview},
}

// buildColorSlow320x240Overview builds the color-slow-320x240-overview style with the overview layout.
func buildColorSlow320x240Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorSlow320x240DetailStyle = def{
	name: "color-slow-320x240-detail",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow320x240Detail},
}

// buildColorSlow320x240Detail builds the color-slow-320x240-detail style with the detail layout.
func buildColorSlow320x240Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorSlow320x240GraphStyle = def{
	name: "color-slow-320x240-graph",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow320x240Graph},
}

// buildColorSlow320x240Graph builds the color-slow-320x240-graph style with the graph layout.
func buildColorSlow320x240Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorSlow320x240MinimalStyle = def{
	name: "color-slow-320x240-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow320x240Minimal},
}

// buildColorSlow320x240Minimal builds the color-slow-320x240-minimal style with the minimal layout.
func buildColorSlow320x240Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorFast320x240OverviewStyle = def{
	name: "color-fast-320x240-overview",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast320x240Overview},
}

// buildColorFast320x240Overview builds the color-fast-320x240-overview style with the overview layout.
func buildColorFast320x240Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorFast320x240TimegraphStyle = def{
	name: "color-fast-320x240-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast320x240Timegraph},
}

// buildColorFast320x240Timegraph builds the color-fast-320x240-timegraph style with the timegraph layout.
func buildColorFast320x240Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var ColorFast320x240DetailStyle = def{
	name: "color-fast-320x240-detail",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast320x240Detail},
}

// buildColorFast320x240Detail builds the color-fast-320x240-detail style with the detail layout.
func buildColorFast320x240Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorFast320x240GraphStyle = def{
	name: "color-fast-320x240-graph",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast320x240Graph},
}

// buildColorFast320x240Graph builds the color-fast-320x240-graph style with the graph layout.
func buildColorFast320x240Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorFast320x240MinimalStyle = def{
	name: "color-fast-320x240-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast320x240Minimal},
}

// buildColorFast320x240Minimal builds the color-fast-320x240-minimal style with the minimal layout.
func buildColorFast320x240Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}
