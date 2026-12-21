package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 240x135 panels (landscape).

var MonoSlow240x135Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildMonoSlow240x135},
}

func buildMonoSlow240x135(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow240x135CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoSlow240x135CoresBars},
}

func buildMonoSlow240x135CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoSlow240x135CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoSlow240x135CombinedGauge},
}

func buildMonoSlow240x135CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x135Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildGrayscaleSlow240x135},
}

func buildGrayscaleSlow240x135(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x135CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow240x135CoresBars},
}

func buildGrayscaleSlow240x135CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x135CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow240x135CombinedGauge},
}

func buildGrayscaleSlow240x135CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleFast240x135Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135},
	p:  Params{BuildFn: buildGrayscaleFast240x135},
}

func buildGrayscaleFast240x135(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast240x135CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleFast240x135CoresBars},
}

func buildGrayscaleFast240x135CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleFast240x135CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleFast240x135CombinedGauge},
}

func buildGrayscaleFast240x135CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow240x135Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildColorSlow240x135},
}

func buildColorSlow240x135(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow240x135CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow240x135CoresBars},
}

func buildColorSlow240x135CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow240x135CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow240x135CombinedGauge},
}

func buildColorSlow240x135CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorFast240x135Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135},
	p:  Params{BuildFn: buildColorFast240x135},
}

func buildColorFast240x135(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast240x135CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorFast240x135CoresBars},
}

func buildColorFast240x135CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorFast240x135CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorFast240x135CombinedGauge},
}

func buildColorFast240x135CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
