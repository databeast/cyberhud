package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 176x264 panels (portrait).

var GrayscaleSlow176x264Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildGrayscaleSlow176x264},
}

func buildGrayscaleSlow176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow176x264CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow176x264CoresBars},
}

func buildGrayscaleSlow176x264CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow176x264CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow176x264CombinedGauge},
}

func buildGrayscaleSlow176x264CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow176x264Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildColorSlow176x264},
}

func buildColorSlow176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow176x264CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow176x264CoresBars},
}

func buildColorSlow176x264CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow176x264CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow176x264CombinedGauge},
}

func buildColorSlow176x264CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
