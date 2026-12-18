package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 240x320 panels (portrait).

var MonoSlow240x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildMonoSlow240x320},
}

func buildMonoSlow240x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow240x320CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoSlow240x320CoresBars},
}

func buildMonoSlow240x320CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoSlow240x320CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoSlow240x320CombinedGauge},
}

func buildMonoSlow240x320CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildGrayscaleSlow240x320},
}

func buildGrayscaleSlow240x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x320CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow240x320CoresBars},
}

func buildGrayscaleSlow240x320CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x320CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow240x320CombinedGauge},
}

func buildGrayscaleSlow240x320CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleFast240x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320},
	p:  Params{BuildFn: buildGrayscaleFast240x320},
}

func buildGrayscaleFast240x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast240x320CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleFast240x320CoresBars},
}

func buildGrayscaleFast240x320CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleFast240x320CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleFast240x320CombinedGauge},
}

func buildGrayscaleFast240x320CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow240x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildColorSlow240x320},
}

func buildColorSlow240x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow240x320CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow240x320CoresBars},
}

func buildColorSlow240x320CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow240x320CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow240x320CombinedGauge},
}

func buildColorSlow240x320CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorFast240x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320},
	p:  Params{BuildFn: buildColorFast240x320},
}

func buildColorFast240x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast240x320CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorFast240x320CoresBars},
}

func buildColorFast240x320CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorFast240x320CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorFast240x320CombinedGauge},
}

func buildColorFast240x320CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
