package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 16x8 LED matrix panels.

var GrayscaleFast16x8Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 16, H: 8},
	p:  Params{BuildFn: buildGrayscaleFast16x8},
}

func buildGrayscaleFast16x8(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast16x8CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 16, H: 8, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleFast16x8CoresBars},
}

func buildGrayscaleFast16x8CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleFast16x8CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 16, H: 8, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleFast16x8CombinedGauge},
}

func buildGrayscaleFast16x8CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
