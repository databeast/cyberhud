package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 128x296 panels (portrait).

var GrayscaleSlow128x296Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296},
	p:  Params{BuildFn: buildGrayscaleSlow128x296},
}

func buildGrayscaleSlow128x296(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x296CoresBarsStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "cores-bars"},
	p:  Params{BuildFn: buildGrayscaleSlow128x296CoresBars},
}

func buildGrayscaleSlow128x296CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x296CombinedGaugeStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildGrayscaleSlow128x296CombinedGauge},
}

func buildGrayscaleSlow128x296CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}

var ColorSlow128x296Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296},
	p:  Params{BuildFn: buildColorSlow128x296},
}

func buildColorSlow128x296(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow128x296CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow128x296CoresBars},
}

func buildColorSlow128x296CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow128x296CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow128x296CombinedGauge},
}

func buildColorSlow128x296CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
