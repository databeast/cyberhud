package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 13x9 LED matrix panels.

var ColorFast13x9Style = def{
	id: style.ID{Cap: style.ColorFast, W: 13, H: 9},
	p:  Params{BuildFn: buildColorFast13x9},
}

func buildColorFast13x9(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast13x9CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 13, H: 9, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorFast13x9CoresBars},
}

func buildColorFast13x9CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorFast13x9CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 13, H: 9, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorFast13x9CombinedGauge},
}

func buildColorFast13x9CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
