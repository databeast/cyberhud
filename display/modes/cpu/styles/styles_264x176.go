package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 264x176 panels (landscape).

var GrayscaleSlow264x176Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildGrayscaleSlow264x176},
}

func buildGrayscaleSlow264x176(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow264x176CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow264x176CoresBars},
}

func buildGrayscaleSlow264x176CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow264x176CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow264x176CombinedGauge},
}

func buildGrayscaleSlow264x176CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow264x176Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildColorSlow264x176},
}

func buildColorSlow264x176(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow264x176CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow264x176CoresBars},
}

func buildColorSlow264x176CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow264x176CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow264x176CombinedGauge},
}

func buildColorSlow264x176CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
