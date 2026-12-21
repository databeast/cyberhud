package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 122x250 panels (portrait).

var GrayscaleSlow122x250Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildGrayscaleSlow122x250},
}

func buildGrayscaleSlow122x250(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow122x250CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow122x250CoresBars},
}

func buildGrayscaleSlow122x250CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow122x250CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow122x250CombinedGauge},
}

func buildGrayscaleSlow122x250CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow122x250Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildColorSlow122x250},
}

func buildColorSlow122x250(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow122x250CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow122x250CoresBars},
}

func buildColorSlow122x250CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow122x250CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow122x250CombinedGauge},
}

func buildColorSlow122x250CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
