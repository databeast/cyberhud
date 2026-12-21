package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 200x200 panels (square).

var GrayscaleSlow200x200Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildGrayscaleSlow200x200},
}

func buildGrayscaleSlow200x200(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow200x200CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow200x200CoresBars},
}

func buildGrayscaleSlow200x200CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow200x200CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow200x200CombinedGauge},
}

func buildGrayscaleSlow200x200CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow200x200Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildColorSlow200x200},
}

func buildColorSlow200x200(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow200x200CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow200x200CoresBars},
}

func buildColorSlow200x200CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow200x200CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow200x200CombinedGauge},
}

func buildColorSlow200x200CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
