package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 400x300 panels.

var GrayscaleSlow400x300OverviewStyle = def{
	name: "grayscale-slow-400x300-overview",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow400x300Overview},
}

// buildGrayscaleSlow400x300Overview builds the grayscale-slow-400x300-overview style with the overview layout.
func buildGrayscaleSlow400x300Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow400x300DetailStyle = def{
	name: "grayscale-slow-400x300-detail",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow400x300Detail},
}

// buildGrayscaleSlow400x300Detail builds the grayscale-slow-400x300-detail style with the detail layout.
func buildGrayscaleSlow400x300Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleSlow400x300GraphStyle = def{
	name: "grayscale-slow-400x300-graph",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow400x300Graph},
}

// buildGrayscaleSlow400x300Graph builds the grayscale-slow-400x300-graph style with the graph layout.
func buildGrayscaleSlow400x300Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleSlow400x300MinimalStyle = def{
	name: "grayscale-slow-400x300-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow400x300Minimal},
}

// buildGrayscaleSlow400x300Minimal builds the grayscale-slow-400x300-minimal style with the minimal layout.
func buildGrayscaleSlow400x300Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var GrayscaleFast400x300OverviewStyle = def{
	name: "grayscale-fast-400x300-overview",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast400x300Overview},
}

// buildGrayscaleFast400x300Overview builds the grayscale-fast-400x300-overview style with the overview layout.
func buildGrayscaleFast400x300Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleFast400x300TimegraphStyle = def{
	name: "grayscale-fast-400x300-timegraph",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast400x300Timegraph},
}

// buildGrayscaleFast400x300Timegraph builds the grayscale-fast-400x300-timegraph style with the timegraph layout.
func buildGrayscaleFast400x300Timegraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildTimegraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast400x300DetailStyle = def{
	name: "grayscale-fast-400x300-detail",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast400x300Detail},
}

// buildGrayscaleFast400x300Detail builds the grayscale-fast-400x300-detail style with the detail layout.
func buildGrayscaleFast400x300Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleFast400x300GraphStyle = def{
	name: "grayscale-fast-400x300-graph",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast400x300Graph},
}

// buildGrayscaleFast400x300Graph builds the grayscale-fast-400x300-graph style with the graph layout.
func buildGrayscaleFast400x300Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleFast400x300MinimalStyle = def{
	name: "grayscale-fast-400x300-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast400x300Minimal},
}

// buildGrayscaleFast400x300Minimal builds the grayscale-fast-400x300-minimal style with the minimal layout.
func buildGrayscaleFast400x300Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow400x300OverviewStyle = def{
	name: "color-slow-400x300-overview",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow400x300Overview},
}

// buildColorSlow400x300Overview builds the color-slow-400x300-overview style with the overview layout.
func buildColorSlow400x300Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorSlow400x300DetailStyle = def{
	name: "color-slow-400x300-detail",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow400x300Detail},
}

// buildColorSlow400x300Detail builds the color-slow-400x300-detail style with the detail layout.
func buildColorSlow400x300Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorSlow400x300GraphStyle = def{
	name: "color-slow-400x300-graph",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow400x300Graph},
}

// buildColorSlow400x300Graph builds the color-slow-400x300-graph style with the graph layout.
func buildColorSlow400x300Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorSlow400x300MinimalStyle = def{
	name: "color-slow-400x300-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow400x300Minimal},
}

// buildColorSlow400x300Minimal builds the color-slow-400x300-minimal style with the minimal layout.
func buildColorSlow400x300Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}
