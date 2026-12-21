package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 160x128 panels (landscape).

var MonoSlow160x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildMonoSlow160x128},
}

func buildMonoSlow160x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow160x128CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoSlow160x128CoresBars},
}

func buildMonoSlow160x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoSlow160x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoSlow160x128CombinedGauge},
}

func buildMonoSlow160x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleSlow160x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow160x128},
}

func buildGrayscaleSlow160x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow160x128CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow160x128CoresBars},
}

func buildGrayscaleSlow160x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow160x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow160x128CombinedGauge},
}

func buildGrayscaleSlow160x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleFast160x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast160x128},
}

func buildGrayscaleFast160x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast160x128CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleFast160x128CoresBars},
}

func buildGrayscaleFast160x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleFast160x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleFast160x128CombinedGauge},
}

func buildGrayscaleFast160x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow160x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildColorSlow160x128},
}

func buildColorSlow160x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow160x128CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow160x128CoresBars},
}

func buildColorSlow160x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow160x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow160x128CombinedGauge},
}

func buildColorSlow160x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorFast160x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128},
	p:  Params{BuildFn: buildColorFast160x128},
}

func buildColorFast160x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast160x128CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorFast160x128CoresBars},
}

func buildColorFast160x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorFast160x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorFast160x128CombinedGauge},
}

func buildColorFast160x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
