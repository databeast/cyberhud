package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 135x240 panels (portrait).

var MonoSlow135x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildMonoSlow135x240},
}

func buildMonoSlow135x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow135x240CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoSlow135x240CoresBars},
}

func buildMonoSlow135x240CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoSlow135x240CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoSlow135x240CombinedGauge},
}

func buildMonoSlow135x240CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleSlow135x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildGrayscaleSlow135x240},
}

func buildGrayscaleSlow135x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow135x240CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow135x240CoresBars},
}

func buildGrayscaleSlow135x240CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow135x240CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow135x240CombinedGauge},
}

func buildGrayscaleSlow135x240CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleFast135x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast135x240},
}

func buildGrayscaleFast135x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast135x240CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleFast135x240CoresBars},
}

func buildGrayscaleFast135x240CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleFast135x240CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleFast135x240CombinedGauge},
}

func buildGrayscaleFast135x240CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow135x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildColorSlow135x240},
}

func buildColorSlow135x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow135x240CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow135x240CoresBars},
}

func buildColorSlow135x240CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow135x240CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow135x240CombinedGauge},
}

func buildColorSlow135x240CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorFast135x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240},
	p:  Params{BuildFn: buildColorFast135x240},
}

func buildColorFast135x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast135x240CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorFast135x240CoresBars},
}

func buildColorFast135x240CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorFast135x240CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorFast135x240CombinedGauge},
}

func buildColorFast135x240CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
