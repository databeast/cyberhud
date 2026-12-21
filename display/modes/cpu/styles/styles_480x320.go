package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 480x320 panels (landscape).

var MonoSlow480x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildMonoSlow480x320},
}

func buildMonoSlow480x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow480x320CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoSlow480x320CoresBars},
}

func buildMonoSlow480x320CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoSlow480x320CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoSlow480x320CombinedGauge},
}

func buildMonoSlow480x320CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleSlow480x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildGrayscaleSlow480x320},
}

func buildGrayscaleSlow480x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow480x320CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow480x320CoresBars},
}

func buildGrayscaleSlow480x320CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow480x320CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow480x320CombinedGauge},
}

func buildGrayscaleSlow480x320CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleFast480x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320},
	p:  Params{BuildFn: buildGrayscaleFast480x320},
}

func buildGrayscaleFast480x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast480x320CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleFast480x320CoresBars},
}

func buildGrayscaleFast480x320CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleFast480x320CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleFast480x320CombinedGauge},
}

func buildGrayscaleFast480x320CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow480x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildColorSlow480x320},
}

func buildColorSlow480x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow480x320CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow480x320CoresBars},
}

func buildColorSlow480x320CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow480x320CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow480x320CombinedGauge},
}

func buildColorSlow480x320CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorFast480x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320},
	p:  Params{BuildFn: buildColorFast480x320},
}

func buildColorFast480x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast480x320CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorFast480x320CoresBars},
}

func buildColorFast480x320CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorFast480x320CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorFast480x320CombinedGauge},
}

func buildColorFast480x320CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
