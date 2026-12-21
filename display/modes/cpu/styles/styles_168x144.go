package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 168x144 panels (landscape).

var MonoFast168x144Style = def{
	id: style.ID{Cap: style.MonoFast, W: 168, H: 144},
	p:  Params{BuildFn: buildMonoFast168x144},
}

func buildMonoFast168x144(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast168x144CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 168, H: 144, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoFast168x144CoresBars},
}

func buildMonoFast168x144CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoFast168x144CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 168, H: 144, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoFast168x144CombinedGauge},
}

func buildMonoFast168x144CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
