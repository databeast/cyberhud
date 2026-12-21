package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 320x240 panels (landscape).

var MonoSlow320x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildMonoSlow320x240},
}

func buildMonoSlow320x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow320x240CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoSlow320x240CoresBars},
}

func buildMonoSlow320x240CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoSlow320x240CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoSlow320x240CombinedGauge},
}

func buildMonoSlow320x240CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleSlow320x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildGrayscaleSlow320x240},
}

func buildGrayscaleSlow320x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow320x240CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow320x240CoresBars},
}

func buildGrayscaleSlow320x240CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow320x240CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow320x240CombinedGauge},
}

func buildGrayscaleSlow320x240CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleFast320x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast320x240},
}

func buildGrayscaleFast320x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast320x240CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleFast320x240CoresBars},
}

func buildGrayscaleFast320x240CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleFast320x240CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleFast320x240CombinedGauge},
}

func buildGrayscaleFast320x240CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow320x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildColorSlow320x240},
}

func buildColorSlow320x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow320x240CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow320x240CoresBars},
}

func buildColorSlow320x240CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow320x240CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow320x240CombinedGauge},
}

func buildColorSlow320x240CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorFast320x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240},
	p:  Params{BuildFn: buildColorFast320x240},
}

func buildColorFast320x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast320x240CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorFast320x240CoresBars},
}

func buildColorFast320x240CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorFast320x240CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorFast320x240CombinedGauge},
}

func buildColorFast320x240CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
