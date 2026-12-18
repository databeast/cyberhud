package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 250x122 panels (landscape).

var GrayscaleSlow250x122Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildGrayscaleSlow250x122},
}

func buildGrayscaleSlow250x122(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow250x122CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow250x122CoresBars},
}

func buildGrayscaleSlow250x122CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow250x122CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow250x122CombinedGauge},
}

func buildGrayscaleSlow250x122CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow250x122Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildColorSlow250x122},
}

func buildColorSlow250x122(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow250x122CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow250x122CoresBars},
}

func buildColorSlow250x122CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow250x122CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow250x122CombinedGauge},
}

func buildColorSlow250x122CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
