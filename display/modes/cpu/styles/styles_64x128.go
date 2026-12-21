package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 64x128 panels (portrait).

var MonoSlow64x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildMonoSlow64x128},
}

func buildMonoSlow64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow64x128CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoSlow64x128CoresBars},
}

func buildMonoSlow64x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoSlow64x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoSlow64x128CombinedGauge},
}

func buildMonoSlow64x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var MonoFast64x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128},
	p:  Params{BuildFn: buildMonoFast64x128},
}

func buildMonoFast64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast64x128CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoFast64x128CoresBars},
}

func buildMonoFast64x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoFast64x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoFast64x128CombinedGauge},
}

func buildMonoFast64x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleSlow64x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow64x128},
}

func buildGrayscaleSlow64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow64x128CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow64x128CoresBars},
}

func buildGrayscaleSlow64x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow64x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow64x128CombinedGauge},
}

func buildGrayscaleSlow64x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow64x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildColorSlow64x128},
}

func buildColorSlow64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow64x128CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow64x128CoresBars},
}

func buildColorSlow64x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow64x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow64x128CombinedGauge},
}

func buildColorSlow64x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
