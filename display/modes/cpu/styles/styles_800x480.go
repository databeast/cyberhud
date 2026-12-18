package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 800x480 panels (landscape).

var MonoSlow800x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildMonoSlow800x480},
}

func buildMonoSlow800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow800x480CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoSlow800x480CoresBars},
}

func buildMonoSlow800x480CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoSlow800x480CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoSlow800x480CombinedGauge},
}

func buildMonoSlow800x480CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleSlow800x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildGrayscaleSlow800x480},
}

func buildGrayscaleSlow800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow800x480CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow800x480CoresBars},
}

func buildGrayscaleSlow800x480CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow800x480CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow800x480CombinedGauge},
}

func buildGrayscaleSlow800x480CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleFast800x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
	p:  Params{BuildFn: buildGrayscaleFast800x480},
}

func buildGrayscaleFast800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast800x480CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleFast800x480CoresBars},
}

func buildGrayscaleFast800x480CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleFast800x480CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleFast800x480CombinedGauge},
}

func buildGrayscaleFast800x480CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow800x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildColorSlow800x480},
}

func buildColorSlow800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow800x480CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow800x480CoresBars},
}

func buildColorSlow800x480CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow800x480CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow800x480CombinedGauge},
}

func buildColorSlow800x480CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorFast800x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480},
	p:  Params{BuildFn: buildColorFast800x480},
}

func buildColorFast800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast800x480CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorFast800x480CoresBars},
}

func buildColorFast800x480CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorFast800x480CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorFast800x480CombinedGauge},
}

func buildColorFast800x480CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
