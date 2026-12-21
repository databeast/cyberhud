package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 320x480 panels (portrait).

var MonoSlow320x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480},
	p:  Params{BuildFn: buildMonoSlow320x480},
}

func buildMonoSlow320x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow320x480CoresBarsStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "cores-bars"},
	p:  Params{BuildFn: buildMonoSlow320x480CoresBars},
}

func buildMonoSlow320x480CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var MonoSlow320x480CombinedGaugeStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildMonoSlow320x480CombinedGauge},
}

func buildMonoSlow320x480CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleSlow320x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480},
	p:  Params{BuildFn: buildGrayscaleSlow320x480},
}

func buildGrayscaleSlow320x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow320x480CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow320x480CoresBars},
}

func buildGrayscaleSlow320x480CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow320x480CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow320x480CombinedGauge},
}

func buildGrayscaleSlow320x480CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var GrayscaleFast320x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480},
	p:  Params{BuildFn: buildGrayscaleFast320x480},
}

func buildGrayscaleFast320x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast320x480CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleFast320x480CoresBars},
}

func buildGrayscaleFast320x480CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleFast320x480CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleFast320x480CombinedGauge},
}

func buildGrayscaleFast320x480CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow320x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480},
	p:  Params{BuildFn: buildColorSlow320x480},
}

func buildColorSlow320x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow320x480CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow320x480CoresBars},
}

func buildColorSlow320x480CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow320x480CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow320x480CombinedGauge},
}

func buildColorSlow320x480CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorFast320x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480},
	p:  Params{BuildFn: buildColorFast320x480},
}

func buildColorFast320x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast320x480CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorFast320x480CoresBars},
}

func buildColorFast320x480CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorFast320x480CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorFast320x480CombinedGauge},
}

func buildColorFast320x480CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
