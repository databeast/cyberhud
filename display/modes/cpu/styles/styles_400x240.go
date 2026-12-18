package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 400x240 panels (landscape).

var MonoFast400x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 240},
	p:  Params{BuildFn: buildMonoFast400x240},
}

func buildMonoFast400x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast400x240CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 240, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoFast400x240CoresBars},
}

func buildMonoFast400x240CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoFast400x240CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 240, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoFast400x240CombinedGauge},
}

func buildMonoFast400x240CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
