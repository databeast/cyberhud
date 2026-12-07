package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 13x9 LED matrix panels.

var ColorFast13x9Style = def{
	name: "color-fast-13x9",
	reqs: style.SurfaceRequirements{MinWidth: 13, MinHeight: 9, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast13x9},
}

func buildColorFast13x9(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var ColorFast13x9CoresBarsStyle = def{
	name: "color-fast-13x9-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 13, MinHeight: 9, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast13x9CoresBars},
}

func buildColorFast13x9CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var ColorFast13x9CombinedGaugeStyle = def{
	name: "color-fast-13x9-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 13, MinHeight: 9, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast13x9CombinedGauge},
}

func buildColorFast13x9CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}
