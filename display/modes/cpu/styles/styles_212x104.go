package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 212x104 panels (landscape).

var GrayscaleSlow212x104Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildGrayscaleSlow212x104},
}

func buildGrayscaleSlow212x104(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow212x104CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow212x104CoresBars},
}

func buildGrayscaleSlow212x104CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow212x104CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow212x104CombinedGauge},
}

func buildGrayscaleSlow212x104CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow212x104Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildColorSlow212x104},
}

func buildColorSlow212x104(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow212x104CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow212x104CoresBars},
}

func buildColorSlow212x104CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow212x104CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow212x104CombinedGauge},
}

func buildColorSlow212x104CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
