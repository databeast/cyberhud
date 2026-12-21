package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 240x240 panels (square).

var MonoSlow240x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240},
	p:  Params{BuildFn: buildMonoSlow240x240},
}

func buildMonoSlow240x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow240x240CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoSlow240x240CoresBars},
}

func buildMonoSlow240x240CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoSlow240x240CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoSlow240x240CombinedGauge},
}

func buildMonoSlow240x240CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240},
	p:  Params{BuildFn: buildGrayscaleSlow240x240},
}

func buildGrayscaleSlow240x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x240CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow240x240CoresBars},
}

func buildGrayscaleSlow240x240CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x240CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow240x240CombinedGauge},
}

func buildGrayscaleSlow240x240CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleFast240x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast240x240},
}

func buildGrayscaleFast240x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast240x240CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleFast240x240CoresBars},
}

func buildGrayscaleFast240x240CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleFast240x240CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleFast240x240CombinedGauge},
}

func buildGrayscaleFast240x240CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow240x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240},
	p:  Params{BuildFn: buildColorSlow240x240},
}

func buildColorSlow240x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow240x240CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow240x240CoresBars},
}

func buildColorSlow240x240CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow240x240CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow240x240CombinedGauge},
}

func buildColorSlow240x240CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorFast240x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240},
	p:  Params{BuildFn: buildColorFast240x240},
}

func buildColorFast240x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast240x240CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorFast240x240CoresBars},
}

func buildColorFast240x240CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorFast240x240CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorFast240x240CombinedGauge},
}

func buildColorFast240x240CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
