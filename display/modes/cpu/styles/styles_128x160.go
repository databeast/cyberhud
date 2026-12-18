package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 128x160 panels (portrait).

var MonoSlow128x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildMonoSlow128x160},
}

func buildMonoSlow128x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow128x160CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoSlow128x160CoresBars},
}

func buildMonoSlow128x160CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoSlow128x160CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoSlow128x160CombinedGauge},
}

func buildMonoSlow128x160CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildGrayscaleSlow128x160},
}

func buildGrayscaleSlow128x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x160CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow128x160CoresBars},
}

func buildGrayscaleSlow128x160CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x160CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow128x160CombinedGauge},
}

func buildGrayscaleSlow128x160CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleFast128x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160},
	p:  Params{BuildFn: buildGrayscaleFast128x160},
}

func buildGrayscaleFast128x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast128x160CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleFast128x160CoresBars},
}

func buildGrayscaleFast128x160CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleFast128x160CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleFast128x160CombinedGauge},
}

func buildGrayscaleFast128x160CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow128x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildColorSlow128x160},
}

func buildColorSlow128x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow128x160CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow128x160CoresBars},
}

func buildColorSlow128x160CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow128x160CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow128x160CombinedGauge},
}

func buildColorSlow128x160CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorFast128x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160},
	p:  Params{BuildFn: buildColorFast128x160},
}

func buildColorFast128x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast128x160CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorFast128x160CoresBars},
}

func buildColorFast128x160CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorFast128x160CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorFast128x160CombinedGauge},
}

func buildColorFast128x160CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
