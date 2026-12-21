package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 160x80 panels (landscape).

var MonoSlow160x80Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildMonoSlow160x80},
}

func buildMonoSlow160x80(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow160x80CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoSlow160x80CoresBars},
}

func buildMonoSlow160x80CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoSlow160x80CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoSlow160x80CombinedGauge},
}

func buildMonoSlow160x80CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleSlow160x80Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildGrayscaleSlow160x80},
}

func buildGrayscaleSlow160x80(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow160x80CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow160x80CoresBars},
}

func buildGrayscaleSlow160x80CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow160x80CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow160x80CombinedGauge},
}

func buildGrayscaleSlow160x80CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleFast160x80Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80},
	p:  Params{BuildFn: buildGrayscaleFast160x80},
}

func buildGrayscaleFast160x80(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast160x80CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleFast160x80CoresBars},
}

func buildGrayscaleFast160x80CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleFast160x80CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleFast160x80CombinedGauge},
}

func buildGrayscaleFast160x80CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow160x80Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildColorSlow160x80},
}

func buildColorSlow160x80(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow160x80CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow160x80CoresBars},
}

func buildColorSlow160x80CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow160x80CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow160x80CombinedGauge},
}

func buildColorSlow160x80CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorFast160x80Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80},
	p:  Params{BuildFn: buildColorFast160x80},
}

func buildColorFast160x80(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast160x80CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorFast160x80CoresBars},
}

func buildColorFast160x80CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorFast160x80CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorFast160x80CombinedGauge},
}

func buildColorFast160x80CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
