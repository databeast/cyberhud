package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 200x200 panels (square).

var GrayscaleSlow200x200Style = def{
	name: "grayscale-slow-200x200",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow200x200},
}

func buildGrayscaleSlow200x200(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var GrayscaleSlow200x200CoresBarsStyle = def{
	name: "grayscale-slow-200x200-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow200x200CoresBars},
}

func buildGrayscaleSlow200x200CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var GrayscaleSlow200x200CombinedGaugeStyle = def{
	name: "grayscale-slow-200x200-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow200x200CombinedGauge},
}

func buildGrayscaleSlow200x200CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}

var ColorSlow200x200Style = def{
	name: "color-slow-200x200",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow200x200},
}

func buildColorSlow200x200(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var ColorSlow200x200CoresBarsStyle = def{
	name: "color-slow-200x200-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow200x200CoresBars},
}

func buildColorSlow200x200CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var ColorSlow200x200CombinedGaugeStyle = def{
	name: "color-slow-200x200-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow200x200CombinedGauge},
}

func buildColorSlow200x200CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}
