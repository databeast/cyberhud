package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 80x160 panels (portrait).

var MonoSlow80x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildMonoSlow80x160},
}

func buildMonoSlow80x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow80x160CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoSlow80x160CoresBars},
}

func buildMonoSlow80x160CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoSlow80x160CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoSlow80x160CombinedGauge},
}

func buildMonoSlow80x160CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleSlow80x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildGrayscaleSlow80x160},
}

func buildGrayscaleSlow80x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow80x160CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow80x160CoresBars},
}

func buildGrayscaleSlow80x160CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow80x160CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow80x160CombinedGauge},
}

func buildGrayscaleSlow80x160CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleFast80x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160},
	p:  Params{BuildFn: buildGrayscaleFast80x160},
}

func buildGrayscaleFast80x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast80x160CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleFast80x160CoresBars},
}

func buildGrayscaleFast80x160CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleFast80x160CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleFast80x160CombinedGauge},
}

func buildGrayscaleFast80x160CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow80x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildColorSlow80x160},
}

func buildColorSlow80x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow80x160CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow80x160CoresBars},
}

func buildColorSlow80x160CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow80x160CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow80x160CombinedGauge},
}

func buildColorSlow80x160CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorFast80x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160},
	p:  Params{BuildFn: buildColorFast80x160},
}

func buildColorFast80x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast80x160CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorFast80x160CoresBars},
}

func buildColorFast80x160CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorFast80x160CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorFast80x160CombinedGauge},
}

func buildColorFast80x160CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
