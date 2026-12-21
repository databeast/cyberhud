package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 300x400 panels (portrait).

var GrayscaleSlow300x400Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400},
	p:  Params{BuildFn: buildGrayscaleSlow300x400},
}

func buildGrayscaleSlow300x400(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow300x400CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow300x400CoresBars},
}

func buildGrayscaleSlow300x400CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow300x400CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow300x400CombinedGauge},
}

func buildGrayscaleSlow300x400CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow300x400Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400},
	p:  Params{BuildFn: buildColorSlow300x400},
}

func buildColorSlow300x400(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow300x400CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow300x400CoresBars},
}

func buildColorSlow300x400CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow300x400CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow300x400CombinedGauge},
}

func buildColorSlow300x400CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
