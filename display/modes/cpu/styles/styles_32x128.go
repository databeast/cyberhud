package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 32x128 panels (tiny).

var MonoSlow32x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128},
	p:  Params{BuildFn: buildMonoSlow32x128},
}

func buildMonoSlow32x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow32x128CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoSlow32x128CoresBars},
}

func buildMonoSlow32x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoSlow32x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoSlow32x128CombinedGauge},
}

func buildMonoSlow32x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var MonoFast32x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128},
	p:  Params{BuildFn: buildMonoFast32x128},
}

func buildMonoFast32x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast32x128CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoFast32x128CoresBars},
}

func buildMonoFast32x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoFast32x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoFast32x128CombinedGauge},
}

func buildMonoFast32x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleSlow32x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow32x128},
}

func buildGrayscaleSlow32x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow32x128CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow32x128CoresBars},
}

func buildGrayscaleSlow32x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow32x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow32x128CombinedGauge},
}

func buildGrayscaleSlow32x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow32x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128},
	p:  Params{BuildFn: buildColorSlow32x128},
}

func buildColorSlow32x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow32x128CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow32x128CoresBars},
}

func buildColorSlow32x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow32x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow32x128CombinedGauge},
}

func buildColorSlow32x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
