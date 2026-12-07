package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 400x240 panels (landscape).

var MonoFast400x240Style = def{
	name: "mono-fast-400x240",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 240, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast400x240},
}

func buildMonoFast400x240(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var MonoFast400x240CoresBarsStyle = def{
	name: "mono-fast-400x240-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 240, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast400x240CoresBars},
}

func buildMonoFast400x240CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var MonoFast400x240CombinedGaugeStyle = def{
	name: "mono-fast-400x240-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 240, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast400x240CombinedGauge},
}

func buildMonoFast400x240CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}
