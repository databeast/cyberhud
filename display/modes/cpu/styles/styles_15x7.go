package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 15x7 LED matrix panels.

var GrayscaleFast15x7Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7},
	p:  Params{BuildFn: buildGrayscaleFast15x7},
}

func buildGrayscaleFast15x7(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast15x7CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleFast15x7CoresBars},
}

func buildGrayscaleFast15x7CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleFast15x7CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleFast15x7CombinedGauge},
}

func buildGrayscaleFast15x7CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
