package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 128x128 panels (square).

var MonoSlow128x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128},
	p:  Params{BuildFn: buildMonoSlow128x128},
}

func buildMonoSlow128x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow128x128CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoSlow128x128CoresBars},
}

func buildMonoSlow128x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoSlow128x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoSlow128x128CombinedGauge},
}

func buildMonoSlow128x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow128x128},
}

func buildGrayscaleSlow128x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x128CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow128x128CoresBars},
}

func buildGrayscaleSlow128x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow128x128CombinedGauge},
}

func buildGrayscaleSlow128x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleFast128x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast128x128},
}

func buildGrayscaleFast128x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast128x128CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleFast128x128CoresBars},
}

func buildGrayscaleFast128x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleFast128x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleFast128x128CombinedGauge},
}

func buildGrayscaleFast128x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow128x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128},
	p:  Params{BuildFn: buildColorSlow128x128},
}

func buildColorSlow128x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow128x128CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow128x128CoresBars},
}

func buildColorSlow128x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow128x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow128x128CombinedGauge},
}

func buildColorSlow128x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorFast128x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128},
	p:  Params{BuildFn: buildColorFast128x128},
}

func buildColorFast128x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast128x128CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorFast128x128CoresBars},
}

func buildColorFast128x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorFast128x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorFast128x128CombinedGauge},
}

func buildColorFast128x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
