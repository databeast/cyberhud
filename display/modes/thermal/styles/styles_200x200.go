package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 200x200 panels.

var MonoSlow200x200OverviewStyle = def{
	name: "mono-slow-200x200-overview",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow200x200Overview},
}

// buildMonoSlow200x200Overview builds the mono-slow-200x200-overview style with the overview layout.
func buildMonoSlow200x200Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow200x200OverviewStyle = def{
	name: "grayscale-slow-200x200-overview",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow200x200Overview},
}

// buildGrayscaleSlow200x200Overview builds the grayscale-slow-200x200-overview style with the overview layout.
func buildGrayscaleSlow200x200Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var GrayscaleSlow200x200DetailStyle = def{
	name: "grayscale-slow-200x200-detail",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow200x200Detail},
}

// buildGrayscaleSlow200x200Detail builds the grayscale-slow-200x200-detail style with the detail layout.
func buildGrayscaleSlow200x200Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var GrayscaleSlow200x200GraphStyle = def{
	name: "grayscale-slow-200x200-graph",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow200x200Graph},
}

// buildGrayscaleSlow200x200Graph builds the grayscale-slow-200x200-graph style with the graph layout.
func buildGrayscaleSlow200x200Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var GrayscaleSlow200x200MinimalStyle = def{
	name: "grayscale-slow-200x200-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow200x200Minimal},
}

// buildGrayscaleSlow200x200Minimal builds the grayscale-slow-200x200-minimal style with the minimal layout.
func buildGrayscaleSlow200x200Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var ColorSlow200x200OverviewStyle = def{
	name: "color-slow-200x200-overview",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow200x200Overview},
}

// buildColorSlow200x200Overview builds the color-slow-200x200-overview style with the overview layout.
func buildColorSlow200x200Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var ColorSlow200x200DetailStyle = def{
	name: "color-slow-200x200-detail",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow200x200Detail},
}

// buildColorSlow200x200Detail builds the color-slow-200x200-detail style with the detail layout.
func buildColorSlow200x200Detail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildDetailStyle(snap, pol, ctx, d)
}

var ColorSlow200x200GraphStyle = def{
	name: "color-slow-200x200-graph",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow200x200Graph},
}

// buildColorSlow200x200Graph builds the color-slow-200x200-graph style with the graph layout.
func buildColorSlow200x200Graph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildGraphStyle(snap, pol, ctx, d)
}

var ColorSlow200x200MinimalStyle = def{
	name: "color-slow-200x200-minimal",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow200x200Minimal},
}

// buildColorSlow200x200Minimal builds the color-slow-200x200-minimal style with the minimal layout.
func buildColorSlow200x200Minimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildMinimalStyle(snap, pol, ctx, d)
}

var MonoSlow200x200CompactStyle = def{
	name: "mono-slow-200x200-compact",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow200x200Compact},
}

// buildMonoSlow200x200Compact builds the mono-slow-200x200-compact style with the compact layout.
func buildMonoSlow200x200Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var GrayscaleSlow200x200CompactStyle = def{
	name: "grayscale-slow-200x200-compact",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow200x200Compact},
}

// buildGrayscaleSlow200x200Compact builds the grayscale-slow-200x200-compact style with the compact layout.
func buildGrayscaleSlow200x200Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}

var ColorSlow200x200CompactStyle = def{
	name: "color-slow-200x200-compact",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow200x200Compact},
}

// buildColorSlow200x200Compact builds the color-slow-200x200-compact style with the compact layout.
func buildColorSlow200x200Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}
