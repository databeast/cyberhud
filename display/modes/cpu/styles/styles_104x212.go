package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 104x212 panels (portrait).

var GrayscaleSlow104x212Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212},
	p:  Params{BuildFn: buildGrayscaleSlow104x212},
}

func buildGrayscaleSlow104x212(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow104x212CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow104x212CoresBars},
}

func buildGrayscaleSlow104x212CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow104x212CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow104x212CombinedGauge},
}

func buildGrayscaleSlow104x212CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow104x212Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212},
	p:  Params{BuildFn: buildColorSlow104x212},
}

func buildColorSlow104x212(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow104x212CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow104x212CoresBars},
}

func buildColorSlow104x212CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow104x212CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow104x212CombinedGauge},
}

func buildColorSlow104x212CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
