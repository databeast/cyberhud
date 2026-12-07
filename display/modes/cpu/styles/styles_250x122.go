package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 250x122 panels (landscape).

var GrayscaleSlow250x122Style = def{
	name: "grayscale-slow-250x122",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow250x122},
}

func buildGrayscaleSlow250x122(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var GrayscaleSlow250x122CoresBarsStyle = def{
	name: "grayscale-slow-250x122-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow250x122CoresBars},
}

func buildGrayscaleSlow250x122CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var GrayscaleSlow250x122CombinedGaugeStyle = def{
	name: "grayscale-slow-250x122-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow250x122CombinedGauge},
}

func buildGrayscaleSlow250x122CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}

var ColorSlow250x122Style = def{
	name: "color-slow-250x122",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow250x122},
}

func buildColorSlow250x122(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var ColorSlow250x122CoresBarsStyle = def{
	name: "color-slow-250x122-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow250x122CoresBars},
}

func buildColorSlow250x122CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var ColorSlow250x122CombinedGaugeStyle = def{
	name: "color-slow-250x122-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow250x122CombinedGauge},
}

func buildColorSlow250x122CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}
