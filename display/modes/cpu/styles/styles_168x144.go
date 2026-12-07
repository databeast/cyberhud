package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 168x144 panels (landscape).

var MonoFast168x144Style = def{
	name: "mono-fast-168x144",
	reqs: style.SurfaceRequirements{MinWidth: 168, MinHeight: 144, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast168x144},
}

func buildMonoFast168x144(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var MonoFast168x144CoresBarsStyle = def{
	name: "mono-fast-168x144-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 168, MinHeight: 144, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast168x144CoresBars},
}

func buildMonoFast168x144CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var MonoFast168x144CombinedGaugeStyle = def{
	name: "mono-fast-168x144-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 168, MinHeight: 144, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast168x144CombinedGauge},
}

func buildMonoFast168x144CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}
