package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 240x240 panels.

var MonoSlow240x240OverviewStyle = def{
	name: "mono-slow-240x240-overview",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow240x240Overview},
}

// buildMonoSlow240x240Overview builds the mono-slow-240x240-overview style with the overview layout.
func buildMonoSlow240x240Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var MonoSlow240x240DetailStyle = def{
	name: "mono-slow-240x240-detail",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow240x240Detail},
}

// buildMonoSlow240x240Detail builds the mono-slow-240x240-detail style with the detail layout.
func buildMonoSlow240x240Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var MonoSlow240x240GraphStyle = def{
	name: "mono-slow-240x240-graph",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow240x240Graph},
}

// buildMonoSlow240x240Graph builds the mono-slow-240x240-graph style with the graph layout.
func buildMonoSlow240x240Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var MonoSlow240x240MinimalStyle = def{
	name: "mono-slow-240x240-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow240x240Minimal},
}

// buildMonoSlow240x240Minimal builds the mono-slow-240x240-minimal style with the minimal layout.
func buildMonoSlow240x240Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow240x240OverviewStyle = def{
	name: "grayscale-slow-240x240-overview",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow240x240Overview},
}

// buildGrayscaleSlow240x240Overview builds the grayscale-slow-240x240-overview style with the overview layout.
func buildGrayscaleSlow240x240Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow240x240DetailStyle = def{
	name: "grayscale-slow-240x240-detail",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow240x240Detail},
}

// buildGrayscaleSlow240x240Detail builds the grayscale-slow-240x240-detail style with the detail layout.
func buildGrayscaleSlow240x240Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleSlow240x240GraphStyle = def{
	name: "grayscale-slow-240x240-graph",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow240x240Graph},
}

// buildGrayscaleSlow240x240Graph builds the grayscale-slow-240x240-graph style with the graph layout.
func buildGrayscaleSlow240x240Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleSlow240x240MinimalStyle = def{
	name: "grayscale-slow-240x240-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow240x240Minimal},
}

// buildGrayscaleSlow240x240Minimal builds the grayscale-slow-240x240-minimal style with the minimal layout.
func buildGrayscaleSlow240x240Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleFast240x240OverviewStyle = def{
	name: "grayscale-fast-240x240-overview",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x240Overview},
}

// buildGrayscaleFast240x240Overview builds the grayscale-fast-240x240-overview style with the overview layout.
func buildGrayscaleFast240x240Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleFast240x240TimegraphStyle = def{
	name: "grayscale-fast-240x240-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x240Timegraph},
}

// buildGrayscaleFast240x240Timegraph builds the grayscale-fast-240x240-timegraph style with the timegraph layout.
func buildGrayscaleFast240x240Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast240x240DetailStyle = def{
	name: "grayscale-fast-240x240-detail",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x240Detail},
}

// buildGrayscaleFast240x240Detail builds the grayscale-fast-240x240-detail style with the detail layout.
func buildGrayscaleFast240x240Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleFast240x240GraphStyle = def{
	name: "grayscale-fast-240x240-graph",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x240Graph},
}

// buildGrayscaleFast240x240Graph builds the grayscale-fast-240x240-graph style with the graph layout.
func buildGrayscaleFast240x240Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast240x240MinimalStyle = def{
	name: "grayscale-fast-240x240-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x240Minimal},
}

// buildGrayscaleFast240x240Minimal builds the grayscale-fast-240x240-minimal style with the minimal layout.
func buildGrayscaleFast240x240Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow240x240OverviewStyle = def{
	name: "color-slow-240x240-overview",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow240x240Overview},
}

// buildColorSlow240x240Overview builds the color-slow-240x240-overview style with the overview layout.
func buildColorSlow240x240Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorSlow240x240DetailStyle = def{
	name: "color-slow-240x240-detail",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow240x240Detail},
}

// buildColorSlow240x240Detail builds the color-slow-240x240-detail style with the detail layout.
func buildColorSlow240x240Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorSlow240x240GraphStyle = def{
	name: "color-slow-240x240-graph",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow240x240Graph},
}

// buildColorSlow240x240Graph builds the color-slow-240x240-graph style with the graph layout.
func buildColorSlow240x240Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorSlow240x240MinimalStyle = def{
	name: "color-slow-240x240-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow240x240Minimal},
}

// buildColorSlow240x240Minimal builds the color-slow-240x240-minimal style with the minimal layout.
func buildColorSlow240x240Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorFast240x240OverviewStyle = def{
	name: "color-fast-240x240-overview",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x240Overview},
}

// buildColorFast240x240Overview builds the color-fast-240x240-overview style with the overview layout.
func buildColorFast240x240Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorFast240x240TimegraphStyle = def{
	name: "color-fast-240x240-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x240Timegraph},
}

// buildColorFast240x240Timegraph builds the color-fast-240x240-timegraph style with the timegraph layout.
func buildColorFast240x240Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var ColorFast240x240DetailStyle = def{
	name: "color-fast-240x240-detail",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x240Detail},
}

// buildColorFast240x240Detail builds the color-fast-240x240-detail style with the detail layout.
func buildColorFast240x240Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorFast240x240GraphStyle = def{
	name: "color-fast-240x240-graph",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x240Graph},
}

// buildColorFast240x240Graph builds the color-fast-240x240-graph style with the graph layout.
func buildColorFast240x240Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorFast240x240MinimalStyle = def{
	name: "color-fast-240x240-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x240Minimal},
}

// buildColorFast240x240Minimal builds the color-fast-240x240-minimal style with the minimal layout.
func buildColorFast240x240Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}
