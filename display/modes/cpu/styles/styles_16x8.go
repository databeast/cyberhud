package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 16x8 LED matrix panels.

var GrayscaleFast16x8Style = def{
	name: "grayscale-fast-16x8",
	reqs: style.SurfaceRequirements{MinWidth: 16, MinHeight: 8, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast16x8},
}

func buildGrayscaleFast16x8(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var GrayscaleFast16x8CoresBarsStyle = def{
	name: "grayscale-fast-16x8-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 16, MinHeight: 8, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast16x8CoresBars},
}

func buildGrayscaleFast16x8CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var GrayscaleFast16x8CombinedGaugeStyle = def{
	name: "grayscale-fast-16x8-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 16, MinHeight: 8, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast16x8CombinedGauge},
}

func buildGrayscaleFast16x8CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}
