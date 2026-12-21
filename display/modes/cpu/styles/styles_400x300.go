package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 400x300 panels (landscape).

var GrayscaleSlow400x300Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300},
	p:  Params{BuildFn: buildGrayscaleSlow400x300},
}

func buildGrayscaleSlow400x300(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow400x300CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow400x300CoresBars},
}

func buildGrayscaleSlow400x300CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow400x300CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow400x300CombinedGauge},
}

func buildGrayscaleSlow400x300CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow400x300Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300},
	p:  Params{BuildFn: buildColorSlow400x300},
}

func buildColorSlow400x300(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow400x300CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow400x300CoresBars},
}

func buildColorSlow400x300CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow400x300CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow400x300CombinedGauge},
}

func buildColorSlow400x300CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
