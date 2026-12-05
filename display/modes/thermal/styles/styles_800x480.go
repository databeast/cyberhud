package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 800x480 panels.

var MonoSlow800x480OverviewStyle = def{
	name: "mono-slow-800x480-overview",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow800x480Overview},
}

// buildMonoSlow800x480Overview builds the mono-slow-800x480-overview style with the overview layout.
func buildMonoSlow800x480Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var MonoSlow800x480DetailStyle = def{
	name: "mono-slow-800x480-detail",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow800x480Detail},
}

// buildMonoSlow800x480Detail builds the mono-slow-800x480-detail style with the detail layout.
func buildMonoSlow800x480Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var MonoSlow800x480GraphStyle = def{
	name: "mono-slow-800x480-graph",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow800x480Graph},
}

// buildMonoSlow800x480Graph builds the mono-slow-800x480-graph style with the graph layout.
func buildMonoSlow800x480Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var MonoSlow800x480MinimalStyle = def{
	name: "mono-slow-800x480-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow800x480Minimal},
}

// buildMonoSlow800x480Minimal builds the mono-slow-800x480-minimal style with the minimal layout.
func buildMonoSlow800x480Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleSlow800x480OverviewStyle = def{
	name: "grayscale-slow-800x480-overview",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow800x480Overview},
}

// buildGrayscaleSlow800x480Overview builds the grayscale-slow-800x480-overview style with the overview layout.
func buildGrayscaleSlow800x480Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow800x480DetailStyle = def{
	name: "grayscale-slow-800x480-detail",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow800x480Detail},
}

// buildGrayscaleSlow800x480Detail builds the grayscale-slow-800x480-detail style with the detail layout.
func buildGrayscaleSlow800x480Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleSlow800x480GraphStyle = def{
	name: "grayscale-slow-800x480-graph",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow800x480Graph},
}

// buildGrayscaleSlow800x480Graph builds the grayscale-slow-800x480-graph style with the graph layout.
func buildGrayscaleSlow800x480Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleSlow800x480MinimalStyle = def{
	name: "grayscale-slow-800x480-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow800x480Minimal},
}

// buildGrayscaleSlow800x480Minimal builds the grayscale-slow-800x480-minimal style with the minimal layout.
func buildGrayscaleSlow800x480Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleFast800x480OverviewStyle = def{
	name: "grayscale-fast-800x480-overview",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast800x480Overview},
}

// buildGrayscaleFast800x480Overview builds the grayscale-fast-800x480-overview style with the overview layout.
func buildGrayscaleFast800x480Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleFast800x480TimegraphStyle = def{
	name: "grayscale-fast-800x480-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast800x480Timegraph},
}

// buildGrayscaleFast800x480Timegraph builds the grayscale-fast-800x480-timegraph style with the timegraph layout.
func buildGrayscaleFast800x480Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast800x480DetailStyle = def{
	name: "grayscale-fast-800x480-detail",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast800x480Detail},
}

// buildGrayscaleFast800x480Detail builds the grayscale-fast-800x480-detail style with the detail layout.
func buildGrayscaleFast800x480Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleFast800x480GraphStyle = def{
	name: "grayscale-fast-800x480-graph",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast800x480Graph},
}

// buildGrayscaleFast800x480Graph builds the grayscale-fast-800x480-graph style with the graph layout.
func buildGrayscaleFast800x480Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast800x480MinimalStyle = def{
	name: "grayscale-fast-800x480-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast800x480Minimal},
}

// buildGrayscaleFast800x480Minimal builds the grayscale-fast-800x480-minimal style with the minimal layout.
func buildGrayscaleFast800x480Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow800x480OverviewStyle = def{
	name: "color-slow-800x480-overview",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow800x480Overview},
}

// buildColorSlow800x480Overview builds the color-slow-800x480-overview style with the overview layout.
func buildColorSlow800x480Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorSlow800x480DetailStyle = def{
	name: "color-slow-800x480-detail",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow800x480Detail},
}

// buildColorSlow800x480Detail builds the color-slow-800x480-detail style with the detail layout.
func buildColorSlow800x480Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorSlow800x480GraphStyle = def{
	name: "color-slow-800x480-graph",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow800x480Graph},
}

// buildColorSlow800x480Graph builds the color-slow-800x480-graph style with the graph layout.
func buildColorSlow800x480Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorSlow800x480MinimalStyle = def{
	name: "color-slow-800x480-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow800x480Minimal},
}

// buildColorSlow800x480Minimal builds the color-slow-800x480-minimal style with the minimal layout.
func buildColorSlow800x480Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorFast800x480OverviewStyle = def{
	name: "color-fast-800x480-overview",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast800x480Overview},
}

// buildColorFast800x480Overview builds the color-fast-800x480-overview style with the overview layout.
func buildColorFast800x480Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorFast800x480TimegraphStyle = def{
	name: "color-fast-800x480-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast800x480Timegraph},
}

// buildColorFast800x480Timegraph builds the color-fast-800x480-timegraph style with the timegraph layout.
func buildColorFast800x480Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var ColorFast800x480DetailStyle = def{
	name: "color-fast-800x480-detail",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast800x480Detail},
}

// buildColorFast800x480Detail builds the color-fast-800x480-detail style with the detail layout.
func buildColorFast800x480Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorFast800x480GraphStyle = def{
	name: "color-fast-800x480-graph",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast800x480Graph},
}

// buildColorFast800x480Graph builds the color-fast-800x480-graph style with the graph layout.
func buildColorFast800x480Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorFast800x480MinimalStyle = def{
	name: "color-fast-800x480-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast800x480Minimal},
}

// buildColorFast800x480Minimal builds the color-fast-800x480-minimal style with the minimal layout.
func buildColorFast800x480Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}
