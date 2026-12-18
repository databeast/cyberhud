package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 480x800 panels (portrait).

var GrayscaleSlow480x800Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800},
	p:  Params{BuildFn: buildGrayscaleSlow480x800},
}

func buildGrayscaleSlow480x800(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow480x800CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow480x800CoresBars},
}

func buildGrayscaleSlow480x800CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow480x800CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow480x800CombinedGauge},
}

func buildGrayscaleSlow480x800CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleFast480x800Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800},
	p:  Params{BuildFn: buildGrayscaleFast480x800},
}

func buildGrayscaleFast480x800(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast480x800CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleFast480x800CoresBars},
}

func buildGrayscaleFast480x800CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleFast480x800CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleFast480x800CombinedGauge},
}

func buildGrayscaleFast480x800CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow480x800Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800},
	p:  Params{BuildFn: buildColorSlow480x800},
}

func buildColorSlow480x800(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow480x800CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow480x800CoresBars},
}

func buildColorSlow480x800CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow480x800CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow480x800CombinedGauge},
}

func buildColorSlow480x800CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorFast480x800Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800},
	p:  Params{BuildFn: buildColorFast480x800},
}

func buildColorFast480x800(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast480x800CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorFast480x800CoresBars},
}

func buildColorFast480x800CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorFast480x800CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorFast480x800CombinedGauge},
}

func buildColorFast480x800CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
