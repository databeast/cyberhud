package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 128x32 panels (tiny).

var MonoSlow128x32Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32},
	p:  Params{BuildFn: buildMonoSlow128x32},
}

func buildMonoSlow128x32(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow128x32CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoSlow128x32CoresBars},
}

func buildMonoSlow128x32CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoSlow128x32CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoSlow128x32CombinedGauge},
}

func buildMonoSlow128x32CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var MonoFast128x32Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32},
	p:  Params{BuildFn: buildMonoFast128x32},
}

func buildMonoFast128x32(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast128x32CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoFast128x32CoresBars},
}

func buildMonoFast128x32CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoFast128x32CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoFast128x32CombinedGauge},
}

func buildMonoFast128x32CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x32Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32},
	p:  Params{BuildFn: buildGrayscaleSlow128x32},
}

func buildGrayscaleSlow128x32(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x32CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow128x32CoresBars},
}

func buildGrayscaleSlow128x32CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x32CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow128x32CombinedGauge},
}

func buildGrayscaleSlow128x32CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow128x32Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32},
	p:  Params{BuildFn: buildColorSlow128x32},
}

func buildColorSlow128x32(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow128x32CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow128x32CoresBars},
}

func buildColorSlow128x32CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow128x32CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow128x32CombinedGauge},
}

func buildColorSlow128x32CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
