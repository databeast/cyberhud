package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 128x64 panels (landscape).

var MonoFast128x64Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64},
	p:  Params{BuildFn: buildMonoFast128x64},
}

func buildMonoFast128x64(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast128x64CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoFast128x64CoresBars},
}

func buildMonoFast128x64CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoFast128x64CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoFast128x64CombinedGauge},
}

func buildMonoFast128x64CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x64Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64},
	p:  Params{BuildFn: buildGrayscaleSlow128x64},
}

func buildGrayscaleSlow128x64(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x64CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow128x64CoresBars},
}

func buildGrayscaleSlow128x64CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x64CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow128x64CombinedGauge},
}

func buildGrayscaleSlow128x64CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleFast128x64Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64},
	p:  Params{BuildFn: buildGrayscaleFast128x64},
}

func buildGrayscaleFast128x64(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast128x64CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleFast128x64CoresBars},
}

func buildGrayscaleFast128x64CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleFast128x64CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleFast128x64CombinedGauge},
}

func buildGrayscaleFast128x64CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow128x64Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64},
	p:  Params{BuildFn: buildColorSlow128x64},
}

func buildColorSlow128x64(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow128x64CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow128x64CoresBars},
}

func buildColorSlow128x64CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow128x64CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow128x64CombinedGauge},
}

func buildColorSlow128x64CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
